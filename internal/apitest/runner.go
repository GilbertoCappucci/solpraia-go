package apitest

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/GilbertoCappucci/solpraia-go/internal/catalog"
	"github.com/GilbertoCappucci/solpraia-go/internal/envsubst"
)

// Config para um teste HTTP contra o solpraia-rust.
type Config struct {
	BaseURL     string
	BearerToken string
	Substitutor envsubst.Substitutor
	Timeout     time.Duration
	Verbose     bool
	// HTTPClient opcional (ex.: CookieJar compartilhado em test-group).
	HTTPClient *http.Client
}

// SetSubstVar define ${nome} para requests seguintes (simulate / -var).
func (cfg *Config) SetSubstVar(name, value string) {
	if name == "" {
		return
	}
	if cfg.Substitutor.Vars == nil {
		cfg.Substitutor.Vars = make(map[string]string)
	}
	cfg.Substitutor.Vars[name] = value
}

func (cfg Config) httpClient() *http.Client {
	if cfg.HTTPClient != nil {
		return cfg.HTTPClient
	}
	t := cfg.Timeout
	if t == 0 {
		t = 30 * time.Second
	}
	return &http.Client{Timeout: t}
}

// RunSequence executa operações na ordem, reutilizando HTTPClient (cookies entre passos).
func RunSequence(cfg Config, ops []catalog.Operation, usages []catalog.UsageOperation) ([]*Result, error) {
	if len(ops) != len(usages) {
		return nil, fmt.Errorf("RunSequence: %d ops e %d usages", len(ops), len(usages))
	}
	out := make([]*Result, 0, len(ops))
	for i := range ops {
		r, err := RunOne(cfg, ops[i], usages[i])
		if err != nil {
			return out, err
		}
		out = append(out, r)
		if !r.Passed {
			return out, nil
		}
	}
	return out, nil
}

// Result resumo de uma execução.
type Result struct {
	OperationID  string
	Method       string
	URL          string
	ExpectStatus int
	GotStatus    int
	BodySnippet  string
	ResponseBody []byte
	Passed       bool
	Note         string
}

// RunOne executa um operationId usando contrato (catalog.md) + uso (usage.json).
func RunOne(cfg Config, op catalog.Operation, usage catalog.UsageOperation) (*Result, error) {
	if usage.Skip {
		return &Result{
			OperationID: op.OperationID,
			Method:      op.Method,
			Passed:      true,
			Note:        "skip=true no catálogo de uso",
		}, nil
	}

	sub := cfg.Substitutor
	pathParams := sub.MapStrings(usage.Path)
	query := sub.MapStrings(usage.Query)
	headers := sub.MapStrings(usage.Headers)

	path, err := applyPathParams(op.Path, pathParams)
	if err != nil {
		return nil, err
	}

	base := strings.TrimRight(cfg.BaseURL, "/")
	fullURL, err := buildURL(base+path, query)
	if err != nil {
		return nil, err
	}

	var body io.Reader
	if len(usage.Body) > 0 {
		resolved, err := sub.JSON(usage.Body)
		if err != nil {
			return nil, fmt.Errorf("body JSON: %w", err)
		}
		if err := checkBodyPlaceholders(&sub, string(usage.Body), resolved); err != nil {
			return nil, err
		}
		body = bytes.NewReader(resolved)
	} else if op.RequiresJSONBody() {
		return nil, fmt.Errorf("operação %s exige corpo JSON — use -body '{…}' ou @arquivo, ou catalog/usage.json", op.OperationID)
	}

	req, err := http.NewRequest(op.Method, fullURL, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	bearer := usage.BearerToken
	if bearer == "" {
		bearer = cfg.BearerToken
	}
	bearer = sub.String(bearer)
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	} else if op.NeedsAuth() {
		if !(op.AllowsSessionCookie() && cfg.hasSessionCookies(fullURL)) {
			return nil, fmt.Errorf(
				"operação %s requer autenticação — use -bearer / SOLPRAIA_BEARER_TOKEN ou login anterior com cookie jar (api funnel -auto)",
				op.OperationID,
			)
		}
	}

	client := cfg.httpClient()
	if cfg.Verbose {
		fmt.Fprintf(os.Stderr, "→ %s %s\n", op.Method, fullURL)
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request: %w", err)
	}
	defer resp.Body.Close()

	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 64*1024))
	snippet := strings.TrimSpace(string(raw))
	if len(snippet) > 800 {
		snippet = snippet[:800] + "…"
	}

	expect := usage.ExpectStatus
	if expect == 0 {
		expect = defaultExpectStatus(op.Method)
	}

	passed := resp.StatusCode == expect
	return &Result{
		OperationID:  op.OperationID,
		Method:       op.Method,
		URL:          fullURL,
		ExpectStatus: expect,
		GotStatus:    resp.StatusCode,
		BodySnippet:  snippet,
		ResponseBody: raw,
		Passed:       passed,
		Note:         usage.Note,
	}, nil
}

func applyPathParams(tmpl string, params map[string]string) (string, error) {
	if !strings.Contains(tmpl, "{") && len(params) > 0 {
		return "", fmt.Errorf("path %q não tem placeholders, mas usage.path foi informado", tmpl)
	}
	out := tmpl
	for key, val := range params {
		placeholder := "{" + key + "}"
		if !strings.Contains(out, placeholder) {
			return "", fmt.Errorf("placeholder %s não existe em %s", placeholder, tmpl)
		}
		if strings.TrimSpace(val) == "" {
			return "", fmt.Errorf("usage.path.%s vazio — use -var %s=… ou ajuste catalog/usage.json", key, key)
		}
		out = strings.ReplaceAll(out, placeholder, url.PathEscape(val))
	}
	if strings.Contains(out, "{") {
		return "", fmt.Errorf("path %q ainda tem parâmetros não preenchidos — complete usage.path", tmpl)
	}
	return out, nil
}

func buildURL(base string, query map[string]string) (string, error) {
	u, err := url.Parse(base)
	if err != nil {
		return "", err
	}
	q := u.Query()
	for k, v := range query {
		if strings.TrimSpace(v) == "" {
			return "", fmt.Errorf("usage.query.%s vazio — use -email ou -var %s=…", k, strings.ToUpper(k))
		}
		q.Set(k, v)
	}
	u.RawQuery = q.Encode()
	return u.String(), nil
}

func (cfg Config) hasSessionCookies(target string) bool {
	client := cfg.httpClient()
	if client.Jar == nil {
		return false
	}
	u, err := url.Parse(target)
	if err != nil {
		return false
	}
	return len(client.Jar.Cookies(u)) > 0
}

func defaultExpectStatus(method string) int {
	if strings.ToUpper(method) == "POST" {
		return 200
	}
	return 200
}

func checkBodyPlaceholders(sub *envsubst.Substitutor, template string, resolved json.RawMessage) error {
	missing := sub.MissingVars(template)
	if len(missing) > 0 {
		return fmt.Errorf("parâmetros ausentes no body (${…}): %s — use -email/-password ou -var NOME=valor", strings.Join(missing, ", "))
	}
	var probe map[string]any
	if err := json.Unmarshal(resolved, &probe); err == nil {
		for k, v := range probe {
			if s, ok := v.(string); ok && strings.TrimSpace(s) == "" {
				return fmt.Errorf("campo body.%s vazio — passe -var ou flags de login no comando", k)
			}
		}
	}
	return nil
}

// PrintHuman escreve resultado em stdout.
func PrintHuman(r *Result) {
	status := "OK"
	if !r.Passed {
		status = "FALHA"
	}
	fmt.Printf("[%s] %s %s\n", status, r.Method, r.OperationID)
	fmt.Printf("  URL: %s\n", r.URL)
	fmt.Printf("  HTTP: esperado %d, obtido %d\n", r.ExpectStatus, r.GotStatus)
	if r.Note != "" {
		fmt.Printf("  nota: %s\n", r.Note)
	}
	if r.BodySnippet != "" {
		fmt.Printf("  corpo: %s\n", r.BodySnippet)
	}
}
