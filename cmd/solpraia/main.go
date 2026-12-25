package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/GilbertoCappucci/solpraia-go/internal/apitest"
	"github.com/GilbertoCappucci/solpraia-go/internal/catalog"
	"github.com/GilbertoCappucci/solpraia-go/internal/config"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	_ = config.LoadDotEnv(".env")

	switch os.Args[1] {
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
	fmt.Fprintf(os.Stderr, `solpraia-go — testes de API e (futuro) agentes contra solpraia-rust

Uso:
  solpraia api list
  solpraia api test <operationId>
  solpraia api test-group <groupId>   (em breve)
  solpraia api test-all               (em breve)

`)
}

func apiUsage() {
	fmt.Fprintf(os.Stderr, `Uso da API:
  solpraia api list [-catalog path] [-usage path]
  solpraia api test <operationId> [-catalog path] [-usage path] [-base-url url] [-verbose]

Arquivos padrão:
  docs/api/catalog.md   (sincronizado do solpraia-rust)
  catalog/usage.json    (parâmetros de teste deste repo)
  catalog/groups.json   (grupos para test-group / test-all)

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

	fmt.Printf("operationId\tmétodo\tuso.json\n")
	for _, id := range ids {
		op := contract[id]
		mark := "—"
		if _, ok := usageCat.Operations[id]; ok {
			mark = "sim"
		}
		fmt.Printf("%s\t%s\t%s\n", id, op.Method, mark)
	}
}

func cmdAPITest(args []string) {
	fs := flag.NewFlagSet("test", flag.ExitOnError)
	catalogPath := fs.String("catalog", "", "")
	usagePath := fs.String("usage", "", "")
	baseURL := fs.String("base-url", config.BaseURL(), "")
	verbose := fs.Bool("verbose", false, "")
	_ = fs.Parse(args)

	if fs.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "informe exatamente um operationId")
		apiUsage()
		os.Exit(2)
	}
	operationID := fs.Arg(0)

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

	cfg := apitest.Config{
		BaseURL:     strings.TrimRight(*baseURL, "/"),
		BearerToken: config.BearerToken(),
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
	fs := flag.NewFlagSet("test-group", flag.ExitOnError)
	_ = fs.Parse(args)
	if fs.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "uso: solpraia api test-group <groupId>")
		os.Exit(2)
	}
	_, _, groupsPath := defaultPaths()
	groups, err := catalog.LoadGroups(groupsPath)
	if err != nil {
		exitErr(err)
	}
	for _, g := range groups.Groups {
		if g.ID == fs.Arg(0) {
			fmt.Printf("Grupo %q (%s): %d operações — implementação em sequência.\n", g.ID, g.Name, len(g.Operations))
			os.Exit(0)
		}
	}
	exitErr(fmt.Errorf("grupo %q não encontrado em %s", fs.Arg(0), groupsPath))
}

func cmdAPITestAll(args []string) {
	fs := flag.NewFlagSet("test-all", flag.ExitOnError)
	_ = fs.Parse(args)
	_, _, groupsPath := defaultPaths()
	groups, err := catalog.LoadGroups(groupsPath)
	if err != nil {
		exitErr(err)
	}
	fmt.Printf("test-all executaria %d grupos — implementação em sequência.\n", len(groups.Groups))
	os.Exit(0)
}

func exitErr(err error) {
	fmt.Fprintf(os.Stderr, "erro: %v\n", err)
	os.Exit(1)
}
