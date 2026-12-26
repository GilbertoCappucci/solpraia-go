package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/GilbertoCappucci/solpraia-go/internal/catalog"
	"github.com/GilbertoCappucci/solpraia-go/internal/config"
	"github.com/GilbertoCappucci/solpraia-go/internal/funnel"
	"github.com/GilbertoCappucci/solpraia-go/internal/simulator"
)

func cmdSimulate(args []string) {
	if len(args) < 1 {
		simulateUsage()
		os.Exit(2)
	}
	switch args[0] {
	case "run":
		cmdSimulateRun(args[1:])
	case "human":
		cmdSimulateHuman(args[1:])
	case "help", "-h", "--help":
		simulateUsage()
	default:
		if len(args) > 0 && (args[0] == "-n" || args[0] == "-seed" || args[0] == "-batch" || args[0] == "-dry-run") {
			cmdSimulateRun(args)
			return
		}
		fmt.Fprintf(os.Stderr, "subcomando simulate desconhecido: %s\n", args[0])
		simulateUsage()
		os.Exit(2)
	}
}

func simulateUsage() {
	fmt.Fprintf(os.Stderr, `simulate — humanos sintéticos (gerados na hora + HTTP)

  solpraia simulate run -n 30 [-verbose] [-dry-run]
      Opcional: -seed N (repetir jitter de personalidade), -batch id, -base-url

  solpraia simulate human show-template

Sem -seed: cada execução sorteia personalidade/ cenário; modo indexed = admin1..adminN.
Senha indexed: SOLPRAIA_SIM_PASSWORD no .env (paridade seed Rust).

`)
}

func simulatorPaths() (template, pools string) {
	root := findModuleRoot()
	return filepath.Join(root, "catalog/simulator/human-template.json"),
		filepath.Join(root, "catalog/simulator/pools.json")
}

func cmdSimulateRun(args []string) {
	fs := flag.NewFlagSet("simulate run", flag.ExitOnError)
	count := fs.Int("n", 1, "quantidade de agentes")
	seed := fs.Int64("seed", 0, "opcional: repetir jitter de personalidade (não é lote pré-gerado)")
	batch := fs.String("batch", "", "id do lote (default automático)")
	dryRun := fs.Bool("dry-run", false, "só spawn, sem HTTP")
	maxSteps := fs.Int("max-steps", 12, "passos máx. do funnel por agente")
	baseURL := fs.String("base-url", config.BaseURL(), "URL solpraia-rust")
	verbose := fs.Bool("verbose", false, "HTTP e bootstrap detalhados")
	if err := fs.Parse(args); err != nil {
		exitErr(err)
	}

	root := findModuleRoot()
	simCat, err := simulator.LoadCatalog(simulatorPaths())
	if err != nil {
		exitErr(err)
	}
	contract, err := catalog.LoadContract(filepath.Join(root, "docs/api/catalog.md"))
	if err != nil {
		exitErr(err)
	}
	usageCat, err := catalog.LoadUsage(filepath.Join(root, "catalog/usage.json"))
	if err != nil {
		exitErr(err)
	}
	funnelCat, err := funnel.LoadCatalog(filepath.Join(root, "catalog", "funnel.json"))
	if err != nil {
		exitErr(err)
	}

	opts := simulator.RunOpts{
		BaseURL:  *baseURL,
		MaxSteps: *maxSteps,
		Verbose:  *verbose,
		DryRun:   *dryRun,
		BatchID:  *batch,
		Seed:     *seed,
		Password: config.SimPassword(),
		Count:    *count,
	}
	ok, fail, err := simulator.RunBatch(simCat, contract, usageCat, funnelCat, opts)
	if err != nil {
		exitErr(err)
	}
	fmt.Printf("lote: %d ok, %d falha (n=%d)\n", ok, fail, *count)
	if fail > 0 {
		os.Exit(1)
	}
}

func cmdSimulateHuman(args []string) {
	if len(args) < 1 {
		fmt.Fprintln(os.Stderr, "uso: simulate human show-template")
		os.Exit(2)
	}
	switch args[0] {
	case "show-template":
		cmdSimulateHumanShowTemplate()
	case "gen":
		fmt.Fprintln(os.Stderr, "use: solpraia simulate run -dry-run …")
		cmdSimulateRun(append([]string{"-dry-run"}, args[1:]...))
	default:
		fmt.Fprintf(os.Stderr, "subcomando human desconhecido: %s\n", args[0])
		os.Exit(2)
	}
}

func cmdSimulateHumanShowTemplate() {
	tpl, pools := simulatorPaths()
	fmt.Printf("Template: %s\nPools: %s\nLegado: catalog/simulator/legacy.md\n\n", tpl, pools)
	fmt.Println("Comando:")
	fmt.Println("  solpraia simulate run -n 30 -verbose")
	fmt.Println()
	sections := []string{
		"meta — agent_id, index, identity_mode, personality_rng_seed",
		"personality — role, pace, start_delay_ms, auth/funnel/post-auth think",
		"identity — display_name (indexed: AdminN ou random pools)",
		"credentials + contact — API register/login",
		"client, locale, auth_path, security, billing, behavior, scenario",
	}
	for _, s := range sections {
		fmt.Printf("  • %s\n", s)
	}
}