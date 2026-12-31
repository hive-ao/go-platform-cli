# 작업 계획

- [ ] [20261231-login-return-to](20261231-login-return-to.md) — google·youtube·ga4: `auth login --return-to`로 구글 로그인을 다른 기기 브라우저에서 끝내기(정본은 하이브 저장소) #f48f842d
- [ ] [20261228-dooray-post-url](20261228-dooray-post-url.md) — dooray-cli: `post list`·`post get` 답에 업무 id와 웹 주소, 회사 주소를 묻지 않고 얻기 #95ee3aa1
- [ ] [20261224-gitlab-protected-variables](20261224-gitlab-protected-variables.md) — gitlab-cli: 그룹·인스턴스 CI 변수 목록, Protected만 바꾸기, 보호 태그, `--debug` 비밀 가리기 #0f31acc6
- [ ] [20261222-login-builtin-client](20261222-login-builtin-client.md) — CLI 로그인: 내장 OAuth 클라이언트 자리·PKCE·`auth export`(youtube·google·msgraph), GitHub 기기 코드·GitLab PKCE 로그인 #a2286936
- [ ] [20261022-monorepo-init](20261022-monorepo-init.md) — 모노레포 뼈대 + mariadb-cli·pkg/mariadb 옮기기 #92687deb
- [ ] [20261022-mariadb-guard-allowlist](20261022-mariadb-guard-allowlist.md) — mariadb 가드를 선두 키워드 허용 목록으로 #8d0c0870
- [ ] [20261104-cli-consolidation](20261104-cli-consolidation.md) — 기존 go-*-cli 13개를 모노레포로 옮기기
- [ ] [20261105-release-single-job](20261105-release-single-job.md) — release.yml을 잡 하나로(구현은 다른 AI) #6315e9cc
- [x] [20261106-merge-ff-unguard](20261106-merge-ff-unguard.md) — PR/MR 병합을 가드에서 빼고 기본 ff로 #ecda2ded
- [x] [20261112-bypass](20261112-bypass.md) — SDK 범용 경로·공식 aws CLI 바이패스, 위험한 것만 CLI가 거름 #4336f99e #c37ef6b0
- [x] [20261119-git-credential-helper](20261119-git-credential-helper.md) — github-cli·gitlab-cli git credential helper 하위 명령 #1ace04d6 #3d5e691d
- [ ] [20261122-config-data-env](20261122-config-data-env.md) — 설정 파일 내용을 env `<NAME>_CLI_CONFIG_DATA`로(하이브 실행기 메모리 전용 설정) #995c3bfe
- [x] [20261210-release-packaging](20261210-release-packaging.md) — 릴리스에 tar.gz·deb·rpm·brew formula와 CLI별 빌드 대상(맥 전용) — 배포 #f3ea4988의 선행 #1c3cf1b5(f76c258)
