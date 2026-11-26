// @author Seok Kyun. Choi.
// @since 2026-10-22
package mariadb

import "strings"

// allowedLeads are the leading keywords a statement may start with.
var allowedLeads = map[string]bool{
	"SELECT":   true,
	"SHOW":     true,
	"DESC":     true,
	"DESCRIBE": true,
	"EXPLAIN":  true,
	"WITH":     true,
	"VALUES":   true,
	"HELP":     true,
	"INSERT":   true,
	"UPDATE":   true,
}

// blockedKeywords are refused wherever they appear as a token: destructive
// statements, dynamic SQL and procedures (which hide what they run), and
// writing files on the server.
var blockedKeywords = map[string]bool{
	"DELETE":   true,
	"DROP":     true,
	"TRUNCATE": true,
	"EXECUTE":  true,
	"PREPARE":  true,
	"CALL":     true,
	"OUTFILE":  true,
	"DUMPFILE": true,
}

type tokenKind int

const (
	tokWord   tokenKind = iota // unquoted word, text upper-cased
	tokIdent                   // `…` identifier
	tokString                  // '…' or "…" literal
	tokPunct                   // any other single byte
)

// token is one lexical unit outside comments. depth is the parenthesis depth
// the token sits at; "(" and ")" carry the depth outside the pair.
type token struct {
	kind  tokenKind
	text  string
	depth int
}

// CheckStatement reports whether stmt may be sent to the server. It returns a
// *BlockedError when
//   - the first word, after whitespace, comments and opening parentheses, is
//     not one of SELECT, SHOW, DESC, DESCRIBE, EXPLAIN, WITH, VALUES, HELP,
//     INSERT or UPDATE, or there is no such word;
//   - a WITH statement's main statement (the first word at the WITH's depth
//     after the CTE list) is not SELECT;
//   - DELETE, DROP, TRUNCATE, EXECUTE, PREPARE, CALL, OUTFILE or DUMPFILE
//     appears as a token anywhere;
//   - it contains a MariaDB executable comment (/*! */, /*M! */), more than
//     one statement, or an unterminated string, identifier or comment.
//
// Matching is per token, so identifiers such as deleted_at pass. Contents of
// '…' and "…" literals, `…` identifiers, "-- " and "#" line comments and
// /* … */ block comments are skipped. A single trailing ";" is allowed.
// Keyword in the returned error is the offending word when there is one.
func CheckStatement(stmt string) error { return CheckStatementOpen(stmt) }

// Openable lists the keywords a caller may open with CheckStatementOpen —
// the deleting statements and ALTER (schema changes). ALTER opens only the
// leading keyword: an ALTER … DROP … still needs DROP opened too. EXECUTE,
// PREPARE, CALL, OUTFILE and DUMPFILE are never openable (they bypass this
// guard), nor are multiple statements.
var Openable = []string{"DELETE", "DROP", "TRUNCATE", "ALTER"}

// CheckStatementOpen is CheckStatement with some Openable keywords opened —
// mariadb-cli passes the ones a person allowed in its allow list (pkg/guard).
// Keywords outside Openable are ignored.
func CheckStatementOpen(stmt string, open ...string) error {
	opened := map[string]bool{}
	for _, w := range open {
		w = strings.ToUpper(strings.TrimSpace(w))
		for _, o := range Openable {
			if w == o {
				opened[w] = true
			}
		}
	}
	toks, err := tokenize(stmt, opened)
	if err != nil {
		return err
	}
	lead := 0
	for lead < len(toks) && toks[lead].kind == tokPunct && toks[lead].text == "(" {
		lead++
	}
	if lead == len(toks) || toks[lead].kind != tokWord {
		return blocked("", "문장이 키워드로 시작하지 않습니다")
	}
	word := toks[lead].text
	if !allowedLeads[word] && !opened[word] {
		return blocked(word, word+" 문장은 허용되지 않습니다")
	}
	if word == "WITH" {
		return checkWith(toks[lead+1:], toks[lead].depth)
	}
	return nil
}

// checkWith walks the CTE list that follows WITH — [RECURSIVE] name [(cols)]
// AS (body) [, …] — using only tokens at the WITH's depth, and requires the
// word after it to be SELECT. CTE bodies are covered by the token checks in
// tokenize.
func checkWith(toks []token, depth int) error {
	i := 0
	// skipGroup moves i past a "(" … ")" group starting at toks[i].
	skipGroup := func() bool {
		if i >= len(toks) || toks[i].kind != tokPunct || toks[i].text != "(" {
			return false
		}
		for i++; i < len(toks); i++ {
			if toks[i].depth == depth && toks[i].kind == tokPunct && toks[i].text == ")" {
				i++
				return true
			}
		}
		return false
	}
	malformed := blocked("WITH", "WITH 문장의 형식을 해석할 수 없습니다")
	if i < len(toks) && toks[i].kind == tokWord && toks[i].text == "RECURSIVE" {
		i++
	}
	for {
		if i >= len(toks) || (toks[i].kind != tokWord && toks[i].kind != tokIdent) {
			return malformed
		}
		i++
		if i < len(toks) && toks[i].kind == tokPunct && toks[i].text == "(" && !skipGroup() {
			return malformed
		}
		if i >= len(toks) || toks[i].kind != tokWord || toks[i].text != "AS" {
			return malformed
		}
		i++
		if !skipGroup() {
			return malformed
		}
		if i < len(toks) && toks[i].kind == tokPunct && toks[i].text == "," {
			i++
			continue
		}
		break
	}
	if i >= len(toks) || toks[i].kind != tokWord {
		return malformed
	}
	if w := toks[i].text; w != "SELECT" {
		return blocked(w, "WITH 뒤의 "+w+" 문장은 허용되지 않습니다")
	}
	return nil
}

// tokenize splits stmt into tokens, refusing blocked keywords and structural
// problems (executable comments, multiple statements, unterminated input) in
// the order they appear.
func tokenize(stmt string, opened map[string]bool) ([]token, error) {
	var toks []token
	depth := 0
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
				return nil, blocked("", "여러 문장은 허용되지 않습니다")
			}
			end, ok := skipQuoted(stmt, i)
			if !ok {
				return nil, blocked("", "닫히지 않은 문자열 또는 식별자입니다")
			}
			kind := tokString
			if c == '`' {
				kind = tokIdent
			}
			toks = append(toks, token{kind: kind, text: stmt[i:end], depth: depth})
			i = end
		case c == '#' || (c == '-' && i+1 < n && stmt[i+1] == '-' && (i+2 >= n || isSpaceOrCtl(stmt[i+2]))):
			for i < n && stmt[i] != '\n' {
				i++
			}
		case c == '/' && i+1 < n && stmt[i+1] == '*':
			if strings.HasPrefix(stmt[i+2:], "!") || strings.HasPrefix(stmt[i+2:], "M!") {
				return nil, blocked("", "실행 주석(/*! */, /*M! */)은 허용되지 않습니다")
			}
			end := strings.Index(stmt[i+2:], "*/")
			if end < 0 {
				return nil, blocked("", "닫히지 않은 주석입니다")
			}
			i += 2 + end + 2
		case c == ';':
			if ended {
				return nil, blocked("", "여러 문장은 허용되지 않습니다")
			}
			ended = true
			i++
		case isWordByte(c):
			start := i
			for i < n && isWordByte(stmt[i]) {
				i++
			}
			if ended {
				return nil, blocked("", "여러 문장은 허용되지 않습니다")
			}
			word := strings.ToUpper(stmt[start:i])
			if blockedKeywords[word] && !opened[word] {
				return nil, blocked(word, word+" 문장은 허용되지 않습니다")
			}
			toks = append(toks, token{kind: tokWord, text: word, depth: depth})
		default:
			if ended {
				return nil, blocked("", "여러 문장은 허용되지 않습니다")
			}
			if c == ')' {
				depth--
			}
			toks = append(toks, token{kind: tokPunct, text: string(c), depth: depth})
			if c == '(' {
				depth++
			}
			i++
		}
	}
	return toks, nil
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
