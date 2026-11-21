PKGS    := pkg/agent pkg/configsrc pkg/guard pkg/mariadb pkg/output pkg/rawapi pkg/sqlite
CLIS    := cli/aws cli/client cli/cloudflare cli/docker cli/dooray cli/ga4 cli/git cli/github cli/gitlab cli/grafana cli/kafka cli/mariadb cli/quality cli/slack cli/sonar cli/sqlite cli/terraform cli/youtube
MODULES := $(PKGS) $(CLIS)

build:
	@for m in $(MODULES); do echo "▶ build $$m" && (cd $$m && go build ./...) || exit 1; done

test:
	@for m in $(MODULES); do echo "▶ test $$m" && (cd $$m && go test ./...) || exit 1; done

tidy:
	go work sync
	@for m in $(MODULES); do echo "▶ tidy $$m" && (cd $$m && go mod tidy); done

vet:
	@for m in $(MODULES); do echo "▶ vet $$m" && (cd $$m && go vet ./...) || exit 1; done
