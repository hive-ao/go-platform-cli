// @author Seok Kyun. Choi.
// @since 2026-06-24
package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/syaku/go-dooray-cli/internal/config"
	"github.com/syaku/go-dooray-cli/internal/dooray"
	"github.com/syaku/go-dooray-cli/internal/mdparse"
)

func main() {
	configPath := flag.String("c", "", "config file path (default: ./config.yaml)")
	flag.Usage = printUsage
	flag.Parse()

	args := flag.Args()
	if len(args) == 0 {
		printUsage()
		os.Exit(1)
	}

	cfg, err := config.Load(*configPath)
	if err != nil {
		log.Fatal(err)
	}

	d := dooray.New(cfg.Dooray.Host, cfg.Dooray.Token)

	switch args[0] {
	case "post":
		runPost(args[1:], d)
	case "put":
		runPut(args[1:], d)
	default:
		fmt.Fprintf(os.Stderr, "알 수 없는 커맨드: %s\n\n", args[0])
		printUsage()
		os.Exit(1)
	}
}

func runPost(args []string, d *dooray.Client) {
	fs := flag.NewFlagSet("post", flag.ExitOnError)
	project := fs.String("project", "", "프로젝트 코드 (필수)")
	fs.Parse(args)

	if *project == "" {
		fmt.Fprintln(os.Stderr, "--project 플래그는 필수입니다")
		os.Exit(1)
	}
	mdFile := fs.Arg(0)
	if mdFile == "" {
		fmt.Fprintln(os.Stderr, "md 파일 경로를 지정하세요")
		os.Exit(1)
	}

	subject, body, err := mdparse.Parse(mdFile)
	if err != nil {
		log.Fatal(err)
	}

	projectID, err := d.FetchProjectIDByCode(*project)
	if err != nil {
		log.Fatalf("error: %v", err)
	}

	taskNumber, err := d.CreatePost(projectID, subject, body)
	if err != nil {
		log.Fatalf("error: %v", err)
	}

	fmt.Println(taskNumber)
}

func runPut(args []string, d *dooray.Client) {
	fs := flag.NewFlagSet("put", flag.ExitOnError)
	project := fs.String("project", "", "프로젝트 코드 (필수)")
	id := fs.String("id", "", "업무 번호 (필수)")
	fs.Parse(args)

	if *project == "" {
		fmt.Fprintln(os.Stderr, "--project 플래그는 필수입니다")
		os.Exit(1)
	}
	if *id == "" {
		fmt.Fprintln(os.Stderr, "--id 플래그는 필수입니다")
		os.Exit(1)
	}
	mdFile := fs.Arg(0)
	if mdFile == "" {
		fmt.Fprintln(os.Stderr, "md 파일 경로를 지정하세요")
		os.Exit(1)
	}

	subject, body, err := mdparse.Parse(mdFile)
	if err != nil {
		log.Fatal(err)
	}

	projectID, err := d.FetchProjectIDByCode(*project)
	if err != nil {
		log.Fatalf("error: %v", err)
	}

	var postID, taskNumber string
	if len(*id) >= 15 {
		postID = *id
		taskNumber = *project + "/" + *id
	} else {
		post, err := d.FetchPostByNumber(projectID, *id)
		if err != nil {
			log.Fatalf("error: %v", err)
		}
		postID = post.ID
		taskNumber = post.TaskNumber
	}

	if err := d.UpdatePost(projectID, postID, subject, body); err != nil {
		log.Fatalf("error: %v", err)
	}

	fmt.Println(taskNumber)
}

func printUsage() {
	fmt.Println("사용법: go-dooray-cli [-c config.yaml] <command> [flags] <md-file>")
	fmt.Println()
	fmt.Println("commands:")
	fmt.Println("  post --project <코드> <md-file>          두레이 업무 등록")
	fmt.Println("  put  --project <코드> --id <번호> <md-file>  두레이 업무 수정")
	fmt.Println()
	fmt.Println("예시:")
	fmt.Println("  go-dooray-cli post --project DEV docs/feat-login.md")
	fmt.Println("  go-dooray-cli put  --project DEV --id 42 docs/feat-login.md")
	fmt.Println("  go-dooray-cli -c /path/to/config.yaml post --project DEV docs/feat-login.md")
}
