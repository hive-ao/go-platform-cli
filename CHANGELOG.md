# Changelog

## 2026-06-25

- `build.sh`: darwin arm64/amd64 동시 빌드, 현재 arch에 맞는 바이너리를 `/usr/local/bin/`에 설치 (sudo)
- `task.go`: 프로젝트 목록 API 엔드포인트 수정 (`/project/v1/projects?member=me`)
- `cmd/main.go`: `--id`에 Dooray post ID(15자 이상) 직접 지정 지원

## 2026-06-24

- 프로젝트 초기 구성
- `post` 커맨드: MD 파일로 두레이 업무 등록
- `put` 커맨드: MD 파일로 두레이 업무 수정
