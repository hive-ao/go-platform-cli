// @author Seok Kyun. Choi.
// @since 2026-06-07
package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/syaku/go-git-cli/internal/config"
	"github.com/syaku/go-git-cli/internal/runner"
)

func main() {
	configPath := flag.String("c", "", "config file path")
	flag.Parse()

	args := flag.Args()
	if len(args) == 0 {
		printUsage()
		os.Exit(1)
	}

	cfgPath := *configPath
	if cfgPath == "" {
		var err error
		cfgPath, err = config.Find()
		if err != nil {
			log.Fatal(err)
		}
	}

	cfg, err := config.Load(cfgPath)
	if err != nil {
		log.Fatal(err)
	}

	r := runner.New(cfg)

	var ok bool
	switch args[0] {
	case "clone":
		ok = r.Clone()
	default:
		ok = r.RunAll(args)
	}

	if !ok {
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println("사용법: gg [-c config] <git-command> [args...]")
	fmt.Println("       gg [-c config] clone")
	fmt.Println()
	fmt.Println("예시:")
	fmt.Println("  gg pull")
	fmt.Println("  gg status")
	fmt.Println("  gg log --oneline -5")
	fmt.Println("  gg clone")
	fmt.Println("  gg remote set-url --push origin no_push")
}
