// Command gundild is the Gundil desktop daemon. It needs root (Linux) or Administrator (Windows).
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"syscall"

	"github.com/monarsh/gundil-network/core"
	"github.com/monarsh/gundil-network/core/api"
	"github.com/monarsh/gundil-network/core/config"
	"github.com/monarsh/gundil-network/core/engine"
	"github.com/monarsh/gundil-network/core/osnet"
)

func defaultConfigPath() string {
	if runtime.GOOS == "windows" {
		pd := os.Getenv("ProgramData")
		if pd == "" {
			pd = `C:\ProgramData`
		}
		return filepath.Join(pd, "Gundil", "config.json")
	}
	return "/var/lib/gundil/config.json"
}

func main() {
	if len(os.Args) > 1 && cliCommands[os.Args[1]] {
		if os.Args[1] == "version" {
			fmt.Println(core.Version)
			return
		}
		os.Exit(runCLI(os.Args[1:]))
	}
	cfgPath := flag.String("config", defaultConfigPath(), "config file path")
	listen := flag.String("listen", api.DefaultAddr, "API listen address (keep it on loopback)")
	version := flag.Bool("version", false, "print the version and exit")
	flag.Parse()
	if *version {
		fmt.Println(core.Version)
		return
	}
	if isWindowsService() {
		runService(*cfgPath, *listen)
		return
	}
	svc := start(*cfgPath, *listen)
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
	<-sig
	log.Printf("gundild: shutting down")
	svc.Down(false)
}

func start(cfgPath, listen string) *api.Service {
	log.Printf("gundild %s, config %s, api %s", core.Version, cfgPath, listen)
	svc, err := api.NewService(config.NewStore(cfgPath), func() engine.Platform { return osnet.NewDesktop() })
	if err != nil {
		log.Fatalf("gundild: %v", err)
	}
	go func() {
		if err := svc.Serve(listen); err != nil {
			log.Fatalf("gundild: api: %v", err)
		}
	}()
	go svc.AutoStart()
	return svc
}
