PKGS    := pkg/agent pkg/brave pkg/configsrc pkg/guard pkg/mariadb pkg/notion pkg/msgraph pkg/output pkg/rawapi pkg/sqlite pkg/telegram
CLIS    := cli/apple cli/aws cli/brave cli/client cli/cloudflare cli/docker cli/dooray cli/ga4 cli/git cli/github cli/gitlab cli/grafana cli/kafka cli/mariadb cli/notion cli/msgraph cli/quality cli/slack cli/sonar cli/sqlite cli/telegram cli/terraform cli/youtube
CLIS    := cli/aws cli/brave cli/client cli/cloudflare cli/docker cli/dooray cli/ga4 cli/git cli/github cli/gitlab cli/grafana cli/kafka cli/mariadb cli/notion cli/msgraph cli/quality cli/slack cli/sonar cli/sqlite cli/telegram cli/terraform cli/youtube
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

# 릴리스 패키지(.deb·.rpm)를 만드는 nfpm — 버전은 scripts/release/package.sh의 NFPM_VERSION 한 줄이 소유한다.
# release.yml과 로컬이 같은 진입점을 쓴다. GOBIN(기본 $(go env GOPATH)/bin)에 설치된다.
NFPM_VERSION := $(shell sed -n 's/^NFPM_VERSION="\(.*\)"/\1/p' scripts/release/package.sh)

.PHONY: nfpm-install
nfpm-install:
	GOWORK=off go install github.com/goreleaser/nfpm/v2/cmd/nfpm@$(NFPM_VERSION)
