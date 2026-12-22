// @author Seok Kyun. Choi.
// @since 2026-12-22

package config

// BuiltinClientID는 CLI에 내장한 공용 OAuth 앱(기기 코드 흐름을 켠 GitHub OAuth
// 앱)의 client_id다. 빈 값이면 내장 클라이언트가 없는 것이다. github.com에만 쓴다.
// -ldflags "-X <모듈>/internal/config.BuiltinClientID=<id>"로 덮을 수 있다.
var BuiltinClientID = ""
