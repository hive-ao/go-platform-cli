// @author Seok Kyun. Choi.
// @since 2026-12-22
package config

import "github.com/hive-ao/go-platform-cli/pkg/google"

// BuiltinClientID는 CLI에 내장된 공용 OAuth 클라이언트(데스크톱 앱) id다. 앱이 등록되기
// 전에는 비어 있다. 빌드 때 -ldflags -X로 덮을 수도 있다. client_secret은 두지 않는다(PKCE).
var BuiltinClientID = ""

// BuiltinServices는 내장 클라이언트로 동의를 받을 수 있는 서비스다.
var BuiltinServices = []google.Service{google.SvcCalendar, google.SvcGmail, google.SvcChat}
