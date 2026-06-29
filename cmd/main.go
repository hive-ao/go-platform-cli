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
	"github.com/syaku/go-dooray-cli/internal/registry"
)

func main() {
	configPath := flag.String("c", "", "config file path (default: ./config.yaml)")
	registryPath := flag.String("r", "", "registry file path (default: ~/.config/dooray-cli/registry.json)")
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

	regPath, err := resolveRegistryPath(*registryPath, cfg.Dooray.Registry)
	if err != nil {
		log.Fatalf("registry path: %v", err)
	}

	d := dooray.New(cfg.Dooray.Host, cfg.Dooray.Token)

	switch args[0] {
	case "post":
		runPost(args[1:], d, cfg.Dooray.Web, regPath)
	case "put":
		runPut(args[1:], d, cfg.Dooray.Web, regPath)
	case "wiki-post":
		runWikiPost(args[1:], d, cfg.Dooray.Web, regPath)
	case "wiki-put":
		runWikiPut(args[1:], d, cfg.Dooray.Web, regPath)
	default:
		fmt.Fprintf(os.Stderr, "알 수 없는 커맨드: %s\n\n", args[0])
		printUsage()
		os.Exit(1)
	}
}

// resolveRegistryPath returns the effective registry path.
// Priority: -r flag > config.yaml dooray.registry > default (~/.config/dooray-cli/registry.json).
func resolveRegistryPath(flagVal, cfgVal string) (string, error) {
	if flagVal != "" {
		return flagVal, nil
	}
	if cfgVal != "" {
		return cfgVal, nil
	}
	return registry.DefaultPath()
}

func runPost(args []string, d *dooray.Client, webURL, regPath string) {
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

	postID, err := d.CreatePost(projectID, subject, body)
	if err != nil {
		log.Fatalf("error: %v", err)
	}

	reg, err := registry.Load(regPath)
	if err != nil {
		log.Fatalf("registry: %v", err)
	}
	reg.SetTask(*project, mdFile, postID)
	if err := reg.Save(regPath); err != nil {
		log.Fatalf("registry: %v", err)
	}

	fmt.Println(postID)
	if webURL != "" {
		fmt.Println(taskLink(webURL, postID))
	}
}

func runPut(args []string, d *dooray.Client, webURL, regPath string) {
	fs := flag.NewFlagSet("put", flag.ExitOnError)
	project := fs.String("project", "", "프로젝트 코드 (필수)")
	id := fs.String("id", "", "업무 번호 또는 post ID (생략 시 .dooray.json 참조)")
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

	if *id == "" {
		reg, err := registry.Load(regPath)
		if err != nil {
			log.Fatalf("registry: %v", err)
		}
		entry := reg.FindTask(*project, mdFile)
		if entry == nil {
			fmt.Fprintf(os.Stderr, "--id 플래그가 없고 %s 에 등록 정보가 없습니다\n", regPath)
			os.Exit(1)
		}
		*id = entry.PostID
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
	if webURL != "" {
		fmt.Println(taskLink(webURL, postID))
	}
}

func runWikiPost(args []string, d *dooray.Client, webURL, regPath string) {
	fs := flag.NewFlagSet("wiki-post", flag.ExitOnError)
	project := fs.String("project", "", "프로젝트 코드 (필수)")
	parent := fs.String("parent", "", "상위 페이지 ID (생략 시 루트에 생성)")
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

	wikiID, err := d.FetchWikiIDByProjectCode(*project)
	if err != nil {
		log.Fatalf("error: %v", err)
	}

	pageID, err := d.CreateWikiPage(wikiID, *parent, subject, body)
	if err != nil {
		log.Fatalf("error: %v", err)
	}

	reg, err := registry.Load(regPath)
	if err != nil {
		log.Fatalf("registry: %v", err)
	}
	reg.SetWiki(*project, mdFile, wikiID, pageID)
	if err := reg.Save(regPath); err != nil {
		log.Fatalf("registry: %v", err)
	}

	fmt.Println(pageID)
	if webURL != "" {
		fmt.Println(wikiLink(webURL, wikiID, pageID))
	}
}

func runWikiPut(args []string, d *dooray.Client, webURL, regPath string) {
	fs := flag.NewFlagSet("wiki-put", flag.ExitOnError)
	project := fs.String("project", "", "프로젝트 코드 (필수)")
	id := fs.String("id", "", "위키 페이지 ID (생략 시 .dooray.json 참조)")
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

	if *id == "" {
		reg, err := registry.Load(regPath)
		if err != nil {
			log.Fatalf("registry: %v", err)
		}
		entry := reg.FindWiki(*project, mdFile)
		if entry == nil {
			fmt.Fprintf(os.Stderr, "--id 플래그가 없고 %s 에 등록 정보가 없습니다\n", regPath)
			os.Exit(1)
		}
		*id = entry.PageID
	}

	subject, body, err := mdparse.Parse(mdFile)
	if err != nil {
		log.Fatal(err)
	}

	wikiID, err := d.FetchWikiIDByProjectCode(*project)
	if err != nil {
		log.Fatalf("error: %v", err)
	}

	if err := d.UpdateWikiPage(wikiID, *id, subject, body); err != nil {
		log.Fatalf("error: %v", err)
	}

	fmt.Println(*id)
	if webURL != "" {
		fmt.Println(wikiLink(webURL, wikiID, *id))
	}
}

func taskLink(webURL, postID string) string {
	return webURL + "/task/" + postID
}

func wikiLink(webURL, wikiID, pageID string) string {
	return webURL + "/wiki/" + wikiID + "/" + pageID
}

func printUsage() {
	fmt.Println("사용법: dooray-cli [-c config.yaml] [-r registry.json] <command> [flags] <md-file>")
	fmt.Println()
	fmt.Println("commands:")
	fmt.Println("  post      --project <코드> <md-file>                      두레이 업무 등록")
	fmt.Println("  put       --project <코드> [--id <번호|ID>] <md-file>      두레이 업무 수정")
	fmt.Println("  wiki-post --project <코드> [--parent <pageId>] <md-file>  두레이 위키 페이지 등록")
	fmt.Println("  wiki-put  --project <코드> [--id <pageId>] <md-file>       두레이 위키 페이지 수정")
	fmt.Println()
	fmt.Println("예시:")
	fmt.Println("  dooray-cli post      --project DEV docs/feat-login.md")
	fmt.Println("  dooray-cli put       --project DEV --id 42 docs/feat-login.md")
	fmt.Println("  dooray-cli wiki-post --project DEV docs/feat-login.md")
	fmt.Println("  dooray-cli wiki-post --project DEV --parent 3521165468947041024 docs/feat-login.md")
	fmt.Println("  dooray-cli wiki-put  --project DEV --id 3521165468947041024 docs/feat-login.md")
	fmt.Println()
	fmt.Println("링크 출력: config.yaml 에 dooray.web 설정 시 등록·수정 후 URL 출력")
	fmt.Println("레지스트리: 등록 정보를 저장해 put/wiki-put 에서 --id 생략 가능")
	fmt.Println("  기본 위치: ~/.config/dooray-cli/registry.json")
	fmt.Println("  변경: -r 플래그 또는 config.yaml dooray.registry 필드")
}
