// @author Seok Kyun. Choi.
// @since 2026-10-22
package mariadb

import "strings"

var blockedKeywords = map[string]bool{
	"DELETE":   true,
	"DROP":     true,
	"TRUNCATE": true,
}

// CheckStatement reports whether stmt may be sent to the server. It returns a
// *BlockedError when the statement contains the DELETE, DROP or TRUNCATE
// keyword as a token, a MariaDB executable comment (/*! */, /*M! */), more
// than one statement, or an unterminated string, identifier or comment.
//
// Matching is per token, so identifiers such as deleted_at pass. Contents of
// '…' and "…" literals, `…` identifiers, "-- " and "#" line comments and
// /* … */ block comments are skipped. A single trailing ";" is allowed.
func CheckStatement(stmt string) error {
	n := len(stmt)
	ended := false // a ';' terminator has been seen
	i := 0
	for i < n {
		c := stmt[i]
		switch {
		case c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\v' || c == '\f':
			i++
		case c == '\'' || c == '"' || c == '`':
			if ended {
				return blocked("", "여러 문장은 허용되지 않습니다")
			}
			end, ok := skipQuoted(stmt, i)
			if !ok {
				return blocked("", "닫히지 않은 문자열 또는 식별자입니다")
			}
			i = end
		case c == '#' || (c == '-' && i+1 < n && stmt[i+1] == '-' && (i+2 >= n || isSpaceOrCtl(stmt[i+2]))):
			for i < n && stmt[i] != '\n' {
				i++
			}
		case c == '/' && i+1 < n && stmt[i+1] == '*':
			if strings.HasPrefix(stmt[i+2:], "!") || strings.HasPrefix(stmt[i+2:], "M!") {
				return blocked("", "실행 주석(/*! */, /*M! */)은 허용되지 않습니다")
			}
			end := strings.Index(stmt[i+2:], "*/")
			if end < 0 {
				return blocked("", "닫히지 않은 주석입니다")
			}
			i += 2 + end + 2
		case c == ';':
			if ended {
				return blocked("", "여러 문장은 허용되지 않습니다")
			}
			ended = true
			i++
		case isWordByte(c):
			start := i
			for i < n && isWordByte(stmt[i]) {
				i++
			}
			if ended {
				return blocked("", "여러 문장은 허용되지 않습니다")
			}
			word := strings.ToUpper(stmt[start:i])
			if blockedKeywords[word] {
				return blocked(word, word+" 문장은 허용되지 않습니다")
			}
		default:
			if ended {
				return blocked("", "여러 문장은 허용되지 않습니다")
			}
			i++
		}
	}
	return nil
}

func blocked(keyword, reason string) error {
	return &BlockedError{Keyword: keyword, Reason: reason}
}

// skipQuoted returns the index after the closing quote of the literal that
// starts at s[start]. Backslash escapes (not in backtick identifiers) and
// doubled quotes are honored.
func skipQuoted(s string, start int) (int, bool) {
	q := s[start]
	i := start + 1
	for i < len(s) {
		switch {
		case s[i] == '\\' && q != '`':
			i += 2
		case s[i] == q:
			if i+1 < len(s) && s[i+1] == q {
				i += 2
				continue
			}
			return i + 1, true
		default:
			i++
		}
	}
	return 0, false
}

func isSpaceOrCtl(c byte) bool {
	return c <= ' '
}

func isWordByte(c byte) bool {
	return c == '_' || c == '$' || (c >= '0' && c <= '9') || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || c >= 0x80
}
