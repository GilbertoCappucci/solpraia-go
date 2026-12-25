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
	Timeout     time.Duration
	Verbose     bool
}

// Result resumo de uma execução.
type Result struct {
	OperationID  string
	Method       string
	URL          string
	ExpectStatus int
	GotStatus    int
	BodySnippet  string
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

	pathParams := envsubst.MapStrings(usage.Path)
	query := envsubst.MapStrings(usage.Query)
	headers := envsubst.MapStrings(usage.Headers)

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
		resolved, err := envsubst.JSON(usage.Body)
		if err != nil {
			return nil, fmt.Errorf("body JSON: %w", err)
		}
		if err := checkBodyPlaceholders(string(usage.Body), resolved); err != nil {
			return nil, err
		}
		body = bytes.NewReader(resolved)
	} else if needsBodyByMethod(op.Method) {
		return nil, fmt.Errorf("operação %s exige corpo JSON — adicione em catalog/usage.json", op.OperationID)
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
	bearer = envsubst.String(bearer)
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	} else if op.NeedsBearer() {
		return nil, fmt.Errorf("operação %s requer autenticação — defina SOLPRAIA_BEARER_TOKEN, usage.bearer_token ou rode antes issueAuthToken", op.OperationID)
	}

	client := &http.Client{Timeout: cfg.Timeout}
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
		if strings.TrimSpace(val) == "" || strings.Contains(val, "cole-") {
			return "", fmt.Errorf("usage.path.%s vazio ou placeholder — preencha em catalog/usage.json", key)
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
			return "", fmt.Errorf("usage.query.%s vazio", k)
		}
		q.Set(k, v)
	}
	u.RawQuery = q.Encode()
	return u.String(), nil
}

func needsBodyByMethod(method string) bool {
	switch strings.ToUpper(method) {
	case "POST", "PUT", "PATCH":
		return true
	default:
		return false
	}
}

func defaultExpectStatus(method string) int {
	if strings.ToUpper(method) == "POST" {
		return 200
	}
	return 200
}

func checkBodyPlaceholders(template string, resolved json.RawMessage) error {
	missing := envsubst.MissingEnvVars(template)
	if len(missing) > 0 {
		return fmt.Errorf("variáveis de ambiente ausentes no body: %s", strings.Join(missing, ", "))
	}
	var probe map[string]any
	if err := json.Unmarshal(resolved, &probe); err == nil {
		for k, v := range probe {
			if s, ok := v.(string); ok && strings.TrimSpace(s) == "" {
				return fmt.Errorf("campo body.%s vazio após substituição — ajuste catalog/usage.json ou .env", k)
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
