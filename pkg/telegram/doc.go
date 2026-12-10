// @author Seok Kyun. Choi.
// @since 2026-12-10

// Package telegram은 텔레그램 API 클라이언트다. 두 갈래를 한 패키지에 둔다.
//
//   - Bot: 봇 API(HTTPS, 봇 토큰). 메시지 받기·보내기·편집, 파일, 채팅 정보, 웹훅.
//   - Account: 사용자 계정 API(MTProto, api id·api hash·세션 문자열). 대화 목록·메시지 읽기·
//     보내기·검색, 연락처. MTProto는 검증된 Go 구현 gotd/td를 쓴다 — 순수 Go라 cgo가 필요 없고
//     (애플 cgo 금지), FLOOD_WAIT·DC 이전·암호화·세션 직렬화를 직접 구현하지 않아도 된다.
//
// 보내기 속도 제한: 두 클라이언트 모두 보내기 계열 호출 사이에 최소 간격을 두고(SendInterval),
// 서버가 FLOOD_WAIT(봇 API는 429 retry_after)를 돌려주면 MaxFloodWait 안에서는 기다렸다
// 다시 보내고, 넘으면 *FloodWaitError로 돌려준다. 계정 API를 자동화에 쓰면 텔레그램이 계정을
// 제한할 수 있다 — 호출 빈도를 낮게 유지한다.
//
// 삭제·계정 로그아웃(세션 폐기) 같은 되돌릴 수 없는 동작은 이 클라이언트의 메서드로 만들지 않는다.
// 호출자(CLI)가 Bot.Call로 직접 부르고 허용 목록으로 막는다.
package telegram
