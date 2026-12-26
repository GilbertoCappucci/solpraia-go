package main

import (
	"flag"
	"os"
	"path/filepath"
	"strings"

	"github.com/GilbertoCappucci/solpraia-go/internal/apitest"
	"github.com/GilbertoCappucci/solpraia-go/internal/catalog"
	"github.com/GilbertoCappucci/solpraia-go/internal/funnel"
)

func cmdAPIFunnel(args []string) {
	fs := flag.NewFlagSet("funnel", flag.ExitOnError)
	auto := fs.Bool("auto", false, "simular uso: bootstrap → auto_run (funnel.json) até /app ou pausa")
	maxSteps := fs.Int("max-steps", 12, "limite de iterações com -auto")
	funnelPath := fs.String("funnel", "", "catalog/funnel.json")
	catalogPath := fs.String("catalog", "", "")
	usagePath := fs.String("usage", "", "")
	baseURL := fs.String("base-url", "", "")
	email := fs.String("email", "", "")
	password := fs.String("password", "", "")
	bearer := fs.String("bearer", "", "")
	var extra cliVars
	fs.Var(&extra, "var", "parâmetro ${nome}=valor (repetível)")
	verbose := fs.Bool("verbose", false, "HTTP stderr + campos extras do bootstrap")
	if err := fs.Parse(args); err != nil {
		exitErr(err)
	}

	cfg, contract, usageCat, err := loadAPITestContextFromFlags(
		*catalogPath, *usagePath, *baseURL, *email, *password, *bearer, extra, *verbose,
	)
	if err != nil {
		exitErr(err)
	}

	fPath := *funnelPath
	if fPath == "" {
		fPath = filepath.Join(findModuleRoot(), "catalog", "funnel.json")
	}

	funnelCat, err := funnel.LoadCatalog(fPath)
	if err != nil {
		exitErr(err)
	}

	if *auto {
		err := funnel.RunAuto(&cfg, contract, usageCat, funnelCat, *maxSteps, *verbose, "", nil)
		if err != nil {
			if strings.HasPrefix(err.Error(), "simulate bloqueado") {
				os.Exit(2)
			}
			exitErr(err)
		}
		return
	}

	snap, res, err := funnel.FetchBootstrap(cfg, contract, usageCat, funnelCat.BootstrapOperation)
	if err != nil {
		exitErr(err)
	}
	if *verbose {
		apitest.PrintHuman(res)
	} else if !res.Passed {
		apitest.PrintHuman(res)
		os.Exit(1)
	}
	if !res.Passed {
		os.Exit(1)
	}
	funnel.Enrich(snap, funnelCat)
	funnel.PrintState(1, snap, *verbose)
}

// loadAPITestContextFromFlags extrai config compartilhada (funnel / test-group).
func loadAPITestContextFromFlags(
	catalogPath, usagePath, baseURL, email, password, bearer string,
	extra cliVars,
	verbose bool,
) (apitest.Config, map[string]catalog.Operation, *catalog.UsageCatalog, error) {
	flagArgs := []string{}
	if catalogPath != "" {
		flagArgs = append(flagArgs, "-catalog", catalogPath)
	}
	if usagePath != "" {
		flagArgs = append(flagArgs, "-usage", usagePath)
	}
	if baseURL != "" {
		flagArgs = append(flagArgs, "-base-url", baseURL)
	}
	if email != "" {
		flagArgs = append(flagArgs, "-email", email)
	}
	if password != "" {
		flagArgs = append(flagArgs, "-password", password)
	}
	if bearer != "" {
		flagArgs = append(flagArgs, "-bearer", bearer)
	}
	for k, v := range extra {
		flagArgs = append(flagArgs, "-var", k+"="+v)
	}
	if verbose {
		flagArgs = append(flagArgs, "-verbose")
	}
	cfg, contract, usageCat, _, err := loadAPITestContext(flagArgs)
	return cfg, contract, usageCat, err
}