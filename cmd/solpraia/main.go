package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"net/http/cookiejar"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/GilbertoCappucci/solpraia-go/internal/apitest"
	"github.com/GilbertoCappucci/solpraia-go/internal/catalog"
	"github.com/GilbertoCappucci/solpraia-go/internal/config"
	"github.com/GilbertoCappucci/solpraia-go/internal/envsubst"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	_ = config.LoadDotEnv(".env")

	switch os.Args[1] {
	case "simulate":
		cmdSimulate(os.Args[2:])
	case "api":
		if len(os.Args) < 3 {
			apiUsage()
			os.Exit(2)
		}
		switch os.Args[2] {
		case "list":
			cmdAPIList(os.Args[3:])
		case "test":
			cmdAPITest(os.Args[3:])
		case "test-group":
			cmdAPITestGroup(os.Args[3:])
		case "test-all":
			cmdAPITestAll(os.Args[3:])
		case "funnel":
			cmdAPIFunnel(os.Args[3:])
		case "help", "-h", "--help":
			apiUsage()
		default:
			fmt.Fprintf(os.Stderr, "subcomando api desconhecido: %s\n", os.Args[2])
			apiUsage()
			os.Exit(2)
		}
	case "help", "-h", "--help":
		usage()
	default:
		fmt.Fprintf(os.Stderr, "comando desconhecido: %s\n", os.Args[1])
		usage()
		os.Exit(2)
	}
}

func usage() {
	fmt.Fprintf(os.Stderr, `solpraia-go — testes de API e simulador de humanos contra solpraia-rust

Uso:
  solpraia simulate run -n 30
  solpraia api list
  solpraia api test <operationId>
  solpraia api test-group <groupId> [mesmas flags de test]
  solpraia api test-all [mesmas flags de test]
  solpraia api funnel [-auto] [flags]   diagnóstico + simulação (orchestrator)

`)
}

func apiUsage() {
	fmt.Fprintf(os.Stderr, `Uso da API:
  solpraia api list [-catalog path] [-usage path]
      (colunas path/query/body = exemplos de catalog/usage.json ou placeholders do path)
  solpraia api test <operationId> [flags]

Flags (test):
  -base-url string
  -email string       → ${EMAIL} no usage.json
  -password string   → ${PASSWORD}
  -bearer string      → Authorization (sobrescreve SOLPRAIA_BEARER_TOKEN)
  -var chave=valor    → ${chave} (repetível: token, plan_payment_id, …)
  -body JSON|@file   → corpo da requisição (substitui usage.json)
  -request JSON|@file → path, query, body, expect_status (mescla/sobrescreve usage)
  -catalog -usage -verbose

O operationId pode vir antes ou depois das flags:
  api test issueAuthToken -email a@b.com -password secret
  api test -email a@b.com -password secret issueAuthToken

Arquivos padrão:
  docs/api/catalog.md   (sincronizado do solpraia-rust)
  catalog/usage.json    (parâmetros de teste deste repo)
  catalog/groups.json   (grupos para test-group / test-all)
  catalog/funnel.json   (next_action → operationIds; simulação -auto)

Subcomando funnel:
  api funnel              GET resolveAuthBootstrap + sugestão de commands (sem mutar)
  api funnel -auto        loop bootstrap → auto_run; OTP dev via resend+debug_code
  Flags: -email -password -bearer -var -verbose -max-steps -funnel

`)
}

func defaultPaths() (catalogMD, usageJSON, groupsJSON string) {
	root := "."
	if _, err := os.Stat(filepath.Join(root, "docs/api/catalog.md")); err != nil {
		// permite rodar de subpastas se necessário
		root = findModuleRoot()
	}
	return filepath.Join(root, "docs/api/catalog.md"),
		filepath.Join(root, "catalog/usage.json"),
		filepath.Join(root, "catalog/groups.json")
}

func findModuleRoot() string {
	wd, _ := os.Getwd()
	dir := wd
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return wd
		}
		dir = parent
	}
}

func cmdAPIList(args []string) {
	fs := flag.NewFlagSet("list", flag.ExitOnError)
	catalogPath := fs.String("catalog", "", "caminho para docs/api/catalog.md")
	usagePath := fs.String("usage", "", "caminho para catalog/usage.json")
	_ = fs.Parse(args)

	defCat, defUsage, _ := defaultPaths()
	if *catalogPath == "" {
		*catalogPath = defCat
	}
	if *usagePath == "" {
		*usagePath = defUsage
	}

	contract, err := catalog.LoadContract(*catalogPath)
	if err != nil {
		exitErr(err)
	}
	usageCat, err := catalog.LoadUsage(*usagePath)
	if err != nil {
		exitErr(err)
	}

	ids := make([]string, 0, len(contract))
	for id := range contract {
		ids = append(ids, id)
	}
	sort.Strings(ids)

	const header = "operationId\tmétodo\tpath\tpath_exemplo\tquery_exemplo\tbody_exemplo\tusage.json"
	fmt.Println(header)
	for _, id := range ids {
		op := contract[id]
		usage, hasUsage := usageCat.Get(id)
		row := catalog.BuildListRow(op, usage, hasUsage)
		mark := "—"
		if row.HasUsage {
			mark = "sim"
		}
		fmt.Printf("%s\t%s\t%s\t%s\t%s\t%s\t%s\n",
			row.OperationID,
			row.Method,
			row.Path,
			row.PathExample,
			row.QueryExample,
			row.BodyExample,
			mark,
		)
	}
}

func cmdAPITest(args []string) {
	fs := flag.NewFlagSet("test", flag.ExitOnError)
	catalogPath := fs.String("catalog", "", "")
	usagePath := fs.String("usage", "", "")
	baseURL := fs.String("base-url", config.BaseURL(), "")
	email := fs.String("email", "", "e-mail de login (${EMAIL})")
	password := fs.String("password", "", "senha (${PASSWORD})")
	bearer := fs.String("bearer", "", "token Bearer")
	var extra cliVars
	fs.Var(&extra, "var", "parâmetro ${nome}=valor (repetível)")
	bodyInput := fs.String("body", "", `corpo JSON inline ou @arquivo (ainda aplica ${VAR} e -var)`)
	requestInput := fs.String("request", "", `objeto JSON inline ou @arquivo: path, query, body, expect_status, headers`)
	verbose := fs.Bool("verbose", false, "")
	operationID, flagArgs := parseTestArgs(args)
	if operationID == "" {
		fmt.Fprintln(os.Stderr, "informe exatamente um operationId")
		apiUsage()
		os.Exit(2)
	}
	_ = fs.Parse(flagArgs)
	if fs.NArg() > 0 {
		fmt.Fprintln(os.Stderr, "argumentos sobrando após flags — use: api test <operationId> [flags]")
		os.Exit(2)
	}

	defCat, defUsage, _ := defaultPaths()
	if *catalogPath == "" {
		*catalogPath = defCat
	}
	if *usagePath == "" {
		*usagePath = defUsage
	}

	contract, err := catalog.LoadContract(*catalogPath)
	if err != nil {
		exitErr(err)
	}
	op, ok := contract[operationID]
	if !ok {
		exitErr(fmt.Errorf("operationId %q não está em %s — rode `solpraia api list`", operationID, *catalogPath))
	}

	usageCat, err := catalog.LoadUsage(*usagePath)
	if err != nil {
		exitErr(err)
	}
	usage, hasUsage := usageCat.Get(operationID)
	if !hasUsage {
		usage = catalog.UsageOperation{}
	}

	if strings.TrimSpace(*requestInput) != "" {
		raw, err := loadJSONInput(*requestInput)
		if err != nil {
			exitErr(err)
		}
		var overlay catalog.UsageOperation
		if err := json.Unmarshal(raw, &overlay); err != nil {
			exitErr(fmt.Errorf("-request: %w", err))
		}
		usage = mergeUsage(usage, overlay)
	}
	if strings.TrimSpace(*bodyInput) != "" {
		raw, err := loadJSONInput(*bodyInput)
		if err != nil {
			exitErr(err)
		}
		usage.Body = raw
	}

	token := config.BearerToken()
	if strings.TrimSpace(*bearer) != "" {
		token = *bearer
	}

	cfg := apitest.Config{
		BaseURL:     strings.TrimRight(*baseURL, "/"),
		BearerToken: token,
		Substitutor: envsubst.Substitutor{Vars: buildSubstVars(*email, *password, extra)},
		Timeout:     30 * time.Second,
		Verbose:     *verbose,
	}

	result, err := apitest.RunOne(cfg, op, usage)
	if err != nil {
		exitErr(err)
	}
	apitest.PrintHuman(result)
	if !result.Passed {
		os.Exit(1)
	}
}

func cmdAPITestGroup(args []string) {
	groupID, flagArgs, ok := parseGroupArgs(args)
	if !ok {
		fmt.Fprintln(os.Stderr, "informe um groupId (ex.: auth-funnel, orchestrators)")
		os.Exit(2)
	}
	cfgBase, contract, usageCat, groupsPath, err := loadAPITestContext(flagArgs)
	if err != nil {
		exitErr(err)
	}
	groups, err := catalog.LoadGroups(groupsPath)
	if err != nil {
		exitErr(err)
	}
	var group *catalog.GroupEntry
	for i := range groups.Groups {
		if groups.Groups[i].ID == groupID {
			group = &groups.Groups[i]
			break
		}
	}
	if group == nil {
		exitErr(fmt.Errorf("grupo %q não encontrado em %s — ids: meta, orchestrators, auth-funnel", groupID, groupsPath))
	}
	passed, err := executeGroup(*group, contract, usageCat, cfgBase)
	if err != nil {
		exitErr(err)
	}
	if !passed {
		os.Exit(1)
	}
}

func cmdAPITestAll(args []string) {
	cfgBase, contract, usageCat, groupsPath, err := loadAPITestContext(args)
	if err != nil {
		exitErr(err)
	}
	groups, err := catalog.LoadGroups(groupsPath)
	if err != nil {
		exitErr(err)
	}
	allPassed := true
	for _, g := range groups.Groups {
		fmt.Printf("=== grupo %q (%s) ===\n", g.ID, g.Name)
		passed, err := executeGroup(g, contract, usageCat, cfgBase)
		if err != nil {
			exitErr(err)
		}
		if !passed {
			allPassed = false
			break
		}
		fmt.Println()
	}
	if !allPassed {
		os.Exit(1)
	}
}

// parseGroupArgs igual a parseTestArgs: groupId antes ou depois das flags.
func parseGroupArgs(args []string) (groupID string, flagArgs []string, ok bool) {
	id, rest := parseTestArgs(args)
	if id == "" {
		return "", nil, false
	}
	return id, rest, true
}

func loadAPITestContext(flagArgs []string) (apitest.Config, map[string]catalog.Operation, *catalog.UsageCatalog, string, error) {
	fs := flag.NewFlagSet("api-batch", flag.ExitOnError)
	catalogPath := fs.String("catalog", "", "")
	usagePath := fs.String("usage", "", "")
	baseURL := fs.String("base-url", config.BaseURL(), "")
	email := fs.String("email", "", "e-mail de login (${EMAIL})")
	password := fs.String("password", "", "senha (${PASSWORD})")
	bearer := fs.String("bearer", "", "token Bearer")
	var extra cliVars
	fs.Var(&extra, "var", "parâmetro ${nome}=valor (repetível)")
	verbose := fs.Bool("verbose", false, "")
	if err := fs.Parse(flagArgs); err != nil {
		return apitest.Config{}, nil, nil, "", err
	}

	defCat, defUsage, groupsPath := defaultPaths()
	if *catalogPath == "" {
		*catalogPath = defCat
	}
	if *usagePath == "" {
		*usagePath = defUsage
	}

	contract, err := catalog.LoadContract(*catalogPath)
	if err != nil {
		return apitest.Config{}, nil, nil, "", err
	}
	usageCat, err := catalog.LoadUsage(*usagePath)
	if err != nil {
		return apitest.Config{}, nil, nil, "", err
	}

	token := config.BearerToken()
	if strings.TrimSpace(*bearer) != "" {
		token = *bearer
	}

	jar, err := cookiejar.New(nil)
	if err != nil {
		return apitest.Config{}, nil, nil, "", err
	}
	timeout := 30 * time.Second
	cfg := apitest.Config{
		BaseURL:     strings.TrimRight(*baseURL, "/"),
		BearerToken: token,
		Substitutor: envsubst.Substitutor{Vars: buildSubstVars(*email, *password, extra)},
		Timeout:     timeout,
		Verbose:     *verbose,
		HTTPClient: &http.Client{
			Timeout: timeout,
			Jar:     jar,
		},
	}
	return cfg, contract, usageCat, groupsPath, nil
}

func executeGroup(
	group catalog.GroupEntry,
	contract map[string]catalog.Operation,
	usageCat *catalog.UsageCatalog,
	cfg apitest.Config,
) (bool, error) {
	ops := make([]catalog.Operation, 0, len(group.Operations))
	usages := make([]catalog.UsageOperation, 0, len(group.Operations))
	for _, id := range group.Operations {
		op, ok := contract[id]
		if !ok {
			return false, fmt.Errorf("operationId %q do grupo %q não está no contrato", id, group.ID)
		}
		usage, has := usageCat.Get(id)
		if !has {
			usage = catalog.UsageOperation{}
		}
		ops = append(ops, op)
		usages = append(usages, usage)
	}

	results, err := apitest.RunSequence(cfg, ops, usages)
	if err != nil {
		return false, err
	}
	allPassed := true
	for _, r := range results {
		apitest.PrintHuman(r)
		if !r.Passed {
			allPassed = false
		}
	}
	return allPassed, nil
}

func exitErr(err error) {
	fmt.Fprintf(os.Stderr, "erro: %v\n", err)
	os.Exit(1)
}
