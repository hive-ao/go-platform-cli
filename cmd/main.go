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
	groupName := flag.String("g", "", "group name (run only this group)")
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

	groups, err := config.Load(cfgPath)
	if err != nil {
		log.Fatal(err)
	}

	if *groupName != "" {
		groups, err = config.Filter(groups, *groupName)
		if err != nil {
			log.Fatal(err)
		}
	}

	r := runner.New(groups)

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
	fmt.Println("사용법: mgit [-c config] [-g group] <git-command> [args...]")
	fmt.Println("       mgit [-c config] [-g group] clone")
	fmt.Println()
	fmt.Println("예시:")
	fmt.Println("  mgit pull")
	fmt.Println("  mgit status")
	fmt.Println("  mgit log --oneline -5")
	fmt.Println("  mgit clone")
	fmt.Println("  mgit remote set-url --push origin no_push")
	fmt.Println("  mgit -g fe pull")
}
