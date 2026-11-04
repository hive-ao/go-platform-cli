// @author Seok Kyun. Choi.
// @since 2026-11-04
package sqlite

import "strings"

// allowedLeads are the leading keywords a statement may start with when no
// keyword is opened.
var allowedLeads = map[string]bool{
	"SELECT":  true,
	"VALUES":  true,
	"WITH":    true,
	"EXPLAIN": true,
	"PRAGMA":  true,
	"INSERT":  true,
	"UPDATE":  true,
	"CREATE":  true,
	"ALTER":   true,
}

// Openable lists the keywords a caller may open with CheckStatementOpen — the
// statements that delete rows, tables or free pages, or write another file:
// DELETE, DROP, REPLACE (REPLACE INTO, INSERT/UPDATE OR REPLACE and ON
// CONFLICT REPLACE delete the conflicting rows) and VACUUM (VACUUM INTO writes
// a new file; plain VACUUM wipes the free pages deleted data could be
// recovered from). Everything in neverKeywords, CREATE TRIGGER/VIRTUAL TABLE,
// PRAGMA assignments and multiple statements are never openable.
var Openable = []string{"DELETE", "DROP", "REPLACE", "VACUUM"}

// withMains are the statements a WITH's CTE list may lead into (plus opened
// DELETE/REPLACE).
var withMains = map[string]bool{
	"SELECT": true,
	"VALUES": true,
	"INSERT": true,
	"UPDATE": true,
}

// neverKeywords are refused wherever they appear as a word, whatever is
// opened: ATTACH/DETACH open or create other database files, load_extension
// loads native code and fts3_tokenizer takes a raw function pointer.
var neverKeywords = map[string]string{
	"ATTACH":         "ATTACH는 다른 DB 파일을 열거나 만들어 허용되지 않습니다",
	"DETACH":         "DETACH는 허용되지 않습니다",
	"LOAD_EXTENSION": "load_extension은 네이티브 코드를 불러와 허용되지 않습니다",
	"FTS3_TOKENIZER": "fts3_tokenizer는 허용되지 않습니다",
}

// readPragmas are the pragmas that may run bare ("PRAGMA name") — each only
// reports a value or runs a read-only check. Pragmas with side effects even
// when bare (optimize, shrink_memory, wal_checkpoint, incremental_vacuum …)
// are left out.
var readPragmas = map[string]bool{
	"APPLICATION_ID":    true,
	"AUTO_VACUUM":       true,
	"AUTOMATIC_INDEX":   true,
	"BUSY_TIMEOUT":      true,
	"CACHE_SIZE":        true,
	"COLLATION_LIST":    true,
	"COMPILE_OPTIONS":   true,
	"DATA_VERSION":      true,
	"DATABASE_LIST":     true,
	"ENCODING":          true,
	"FOREIGN_KEY_CHECK": true,
	"FOREIGN_KEYS":      true,
	"FREELIST_COUNT":    true,
	"FUNCTION_LIST":     true,
	"INTEGRITY_CHECK":   true,
	"JOURNAL_MODE":      true,
	"LOCKING_MODE":      true,
	"MAX_PAGE_COUNT":    true,
	"MODULE_LIST":       true,
	"PAGE_COUNT":        true,
	"PAGE_SIZE":         true,
	"PRAGMA_LIST":       true,
	"QUERY_ONLY":        true,
	"QUICK_CHECK":       true,
	"SCHEMA_VERSION":    true,
	"SYNCHRONOUS":       true,
	"TABLE_LIST":        true,
	"TEMP_STORE":        true,
	"USER_VERSION":      true,
}

// readPragmaCalls are the pragmas that may take one argument in parentheses
// ("PRAGMA name(arg)"). For most other pragmas "name(value)" is the same as
// "name = value" — an assignment — so only these read forms are listed.
var readPragmaCalls = map[string]bool{
	"FOREIGN_KEY_CHECK": true,
	"FOREIGN_KEY_LIST":  true,
	"INDEX_INFO":        true,
	"INDEX_LIST":        true,
	"INDEX_XINFO":       true,
	"INTEGRITY_CHECK":   true,
	"QUICK_CHECK":       true,
	"TABLE_INFO":        true,
	"TABLE_LIST":        true,
	"TABLE_XINFO":       true,
}

type tokenKind int

const (
	tokWord   tokenKind = iota // unquoted word, text upper-cased
	tokIdent                   // "…", `…` or […] identifier
	tokString                  // '…' literal
	tokPunct                   // any other single byte
)

// token is one lexical unit outside comments. depth is the parenthesis depth
// the token sits at; "(" and ")" carry the depth outside the pair.
type token struct {
	kind  tokenKind
	text  string
	depth int
}

// Statement describes a statement the guard let through.
type Statement struct {
	// Lead is the first keyword (SELECT, WITH, EXPLAIN, PRAGMA, INSERT …).
	Lead string
	// Main is the statement keyword after a WITH's CTE list or after
	// EXPLAIN [QUERY PLAN]; for other statements it equals Lead.
	Main string
	// ReadOnly is true for statements that cannot change the database —
	// SELECT, VALUES, WITH … SELECT/VALUES, EXPLAIN and the read-only PRAGMAs.
	// Callers open the file read-only (mode=ro) for them.
	ReadOnly bool
	// ReturnsRows is true when the statement yields a result set: ReadOnly
	// statements and writes with a RETURNING clause.
	ReturnsRows bool
}

// CheckStatement reports whether stmt may be sent to SQLite with nothing
// opened. See Inspect for the rules.
func CheckStatement(stmt string) error {
	_, err := Inspect(stmt)
	return err
}

// CheckStatementOpen is CheckStatement with some Openable keywords opened —
// sqlite-cli passes the ones a person allowed in its allow list (pkg/guard).
// Keywords outside Openable are ignored.
func CheckStatementOpen(stmt string, open ...string) error {
	_, err := Inspect(stmt, open...)
	return err
}

// Inspect checks stmt and, when it passes, describes it. It returns a
// *BlockedError when
//   - the input is empty, holds more than one statement (a single trailing ";"
//     is allowed), or has an unterminated string, identifier or comment;
//   - ATTACH, DETACH, LOAD_EXTENSION or FTS3_TOKENIZER appears as a word
//     anywhere;
//   - DELETE, DROP or VACUUM appears as a word, or REPLACE appears as a word
//     not followed by "(" (the replace() function passes), and that keyword is
//     not in open;
//   - the first word, after opening parentheses, is not SELECT, VALUES, WITH,
//     EXPLAIN, PRAGMA, INSERT, UPDATE, CREATE, ALTER or an opened keyword;
//   - a WITH's main statement is not SELECT, VALUES, INSERT, UPDATE or an
//     opened DELETE/REPLACE; an EXPLAIN [QUERY PLAN]'s inner statement fails
//     these same rules;
//   - a PRAGMA assigns (=), or is not a read-only pragma (see readPragmas,
//     readPragmaCalls);
//   - CREATE makes anything but a [TEMP] TABLE, [UNIQUE] INDEX or [TEMP] VIEW
//     (CREATE TRIGGER hides statements that run later, CREATE VIRTUAL TABLE
//     runs a module), or ALTER is not ALTER TABLE.
//
// Matching is per token, so identifiers such as deleted_at pass. Contents of
// '…' literals, "…"/`…`/[…] identifiers, "--" line comments and /* … */ block
// comments are skipped. SQLite has no backslash escapes: 'it\'s' ends at the
// second quote. Keyword in the returned error is the offending word when
// there is one.
func Inspect(stmt string, open ...string) (*Statement, error) {
	opened := map[string]bool{}
	for _, w := range open {
		w = strings.ToUpper(strings.TrimSpace(w))
		for _, o := range Openable {
			if w == o {
				opened[w] = true
			}
		}
	}
	toks, err := tokenize(stmt)
	if err != nil {
		return nil, err
	}
	if err := checkWords(toks, opened); err != nil {
		return nil, err
	}
	st, err := inspectAt(toks, 0, opened, true)
	if err != nil {
		return nil, err
	}
	st.ReturnsRows = st.ReadOnly || hasWord(toks, "RETURNING")
	return st, nil
}

// inspectAt checks the statement starting at toks[i] (opening parentheses
// skipped). explain is false inside EXPLAIN so it does not nest.
func inspectAt(toks []token, i int, opened map[string]bool, explain bool) (*Statement, error) {
	for i < len(toks) && isPunct(toks[i], "(") {
		i++
	}
	if i == len(toks) || toks[i].kind != tokWord {
		return nil, blocked("", "문장이 키워드로 시작하지 않습니다")
	}
	word := toks[i].text
	if !allowedLeads[word] && !opened[word] {
		return nil, blocked(word, word+" 문장은 허용되지 않습니다")
	}
	st := &Statement{Lead: word, Main: word}
	rest := toks[i+1:]
	switch word {
	case "SELECT", "VALUES":
		st.ReadOnly = true
	case "WITH":
		main, err := withMain(rest, toks[i].depth)
		if err != nil {
			return nil, err
		}
		if !withMains[main] && !(opened[main] && (main == "DELETE" || main == "REPLACE")) {
			return nil, blocked(main, "WITH 뒤의 "+main+" 문장은 허용되지 않습니다")
		}
		st.Main = main
		st.ReadOnly = main == "SELECT" || main == "VALUES"
	case "EXPLAIN":
		if !explain {
			return nil, blocked("EXPLAIN", "EXPLAIN을 겹쳐 쓸 수 없습니다")
		}
		j := i + 1
		if j+1 < len(toks) && isWord(toks[j], "QUERY") && isWord(toks[j+1], "PLAN") {
			j += 2
		}
		inner, err := inspectAt(toks, j, opened, false)
		if err != nil {
			return nil, err
		}
		// EXPLAIN only compiles the inner statement; it never runs it.
		st.Main = inner.Main
		st.ReadOnly = true
	case "PRAGMA":
		if err := checkPragma(rest); err != nil {
			return nil, err
		}
		st.ReadOnly = true
	case "CREATE":
		if err := checkCreate(rest); err != nil {
			return nil, err
		}
	case "ALTER":
		if len(rest) == 0 || !isWord(rest[0], "TABLE") {
			return nil, blocked("ALTER", "ALTER는 ALTER TABLE만 허용됩니다")
		}
	}
	return st, nil
}

// checkWords refuses never-allowed and unopened deleting keywords in the
// order they appear.
func checkWords(toks []token, opened map[string]bool) error {
	for i, t := range toks {
		if t.kind != tokWord {
			continue
		}
		if reason, ok := neverKeywords[t.text]; ok {
			return blocked(t.text, reason)
		}
		switch t.text {
		case "DELETE", "DROP", "VACUUM":
			if !opened[t.text] {
				return blocked(t.text, t.text+" 문장은 허용되지 않습니다")
			}
		case "REPLACE":
			// replace(x, y, z) is a string function; everywhere else REPLACE is
			// the conflict resolution that deletes the conflicting rows.
			if i+1 < len(toks) && isPunct(toks[i+1], "(") {
				continue
			}
			if !opened[t.text] {
				return blocked(t.text, "REPLACE(충돌하는 행을 지우고 넣는다)는 허용되지 않습니다")
			}
		}
	}
	return nil
}

// withMain walks the CTE list that follows WITH — [RECURSIVE] name [(cols)]
// AS [[NOT] MATERIALIZED] (body) [, …] — using only tokens at the WITH's depth
// and returns the word after it. CTE bodies are covered by checkWords.
func withMain(toks []token, depth int) (string, error) {
	i := 0
	// skipGroup moves i past a "(" … ")" group starting at toks[i].
	skipGroup := func() bool {
		if i >= len(toks) || !isPunct(toks[i], "(") {
			return false
		}
		for i++; i < len(toks); i++ {
			if toks[i].depth == depth && isPunct(toks[i], ")") {
				i++
				return true
			}
		}
		return false
	}
	malformed := blocked("WITH", "WITH 문장의 형식을 해석할 수 없습니다")
	if i < len(toks) && isWord(toks[i], "RECURSIVE") {
		i++
	}
	for {
		if i >= len(toks) || (toks[i].kind != tokWord && toks[i].kind != tokIdent) {
			return "", malformed
		}
		i++
		if i < len(toks) && isPunct(toks[i], "(") && !skipGroup() {
			return "", malformed
		}
		if i >= len(toks) || !isWord(toks[i], "AS") {
			return "", malformed
		}
		i++
		if i < len(toks) && isWord(toks[i], "NOT") {
			i++
		}
		if i < len(toks) && isWord(toks[i], "MATERIALIZED") {
			i++
		}
		if !skipGroup() {
			return "", malformed
		}
		if i < len(toks) && isPunct(toks[i], ",") {
			i++
			continue
		}
		break
	}
	if i >= len(toks) || toks[i].kind != tokWord {
		return "", malformed
	}
	return toks[i].text, nil
}

// checkPragma allows "PRAGMA [schema.]name" for readPragmas and
// "PRAGMA [schema.]name(arg)" for readPragmaCalls.
func checkPragma(toks []token) error {
	malformed := blocked("PRAGMA", "PRAGMA 문장의 형식을 해석할 수 없습니다")
	i := 0
	if i+1 < len(toks) && (toks[i].kind == tokWord || toks[i].kind == tokIdent) && isPunct(toks[i+1], ".") {
		i += 2
	}
	if i >= len(toks) || toks[i].kind != tokWord {
		return malformed
	}
	name := toks[i].text
	i++
	switch {
	case i == len(toks):
		if !readPragmas[name] {
			return blocked("PRAGMA", "PRAGMA "+strings.ToLower(name)+"는 읽기 전용 목록에 없어 허용되지 않습니다")
		}
		return nil
	case isPunct(toks[i], "="):
		return blocked("PRAGMA", "PRAGMA 값 설정(=)은 허용되지 않습니다")
	case isPunct(toks[i], "("):
		if !readPragmaCalls[name] {
			return blocked("PRAGMA", "PRAGMA "+strings.ToLower(name)+"(…)는 값 설정이거나 읽기 전용 목록에 없어 허용되지 않습니다")
		}
		// One argument, then the closing parenthesis, then nothing.
		if i+2 >= len(toks) || !isPunct(toks[i+2], ")") || i+3 != len(toks) || toks[i+1].kind == tokPunct {
			return malformed
		}
		return nil
	}
	return malformed
}

// checkCreate allows CREATE [TEMP|TEMPORARY] TABLE, CREATE [UNIQUE] INDEX and
// CREATE [TEMP|TEMPORARY] VIEW.
func checkCreate(toks []token) error {
	i := 0
	for i < len(toks) && (isWord(toks[i], "TEMP") || isWord(toks[i], "TEMPORARY") || isWord(toks[i], "UNIQUE")) {
		i++
	}
	if i >= len(toks) || toks[i].kind != tokWord {
		return blocked("CREATE", "CREATE 문장의 형식을 해석할 수 없습니다")
	}
	switch obj := toks[i].text; obj {
	case "TABLE", "INDEX", "VIEW":
		return nil
	case "TRIGGER":
		return blocked(obj, "CREATE TRIGGER는 나중에 실행될 문장을 숨겨 허용되지 않습니다")
	case "VIRTUAL":
		return blocked(obj, "CREATE VIRTUAL TABLE은 허용되지 않습니다")
	default:
		return blocked(obj, "CREATE "+obj+"는 허용되지 않습니다")
	}
}

// tokenize splits stmt into tokens, refusing structural problems (multiple
// statements, unterminated input) in the order they appear.
func tokenize(stmt string) ([]token, error) {
	var toks []token
	depth := 0
	n := len(stmt)
	ended := false // a ';' terminator has been seen
	multi := blocked("", "여러 문장은 허용되지 않습니다")
	i := 0
	for i < n {
		c := stmt[i]
		switch {
		case c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\v' || c == '\f':
			i++
		case c == '-' && i+1 < n && stmt[i+1] == '-':
			// SQLite needs no space after "--".
			for i < n && stmt[i] != '\n' {
				i++
			}
		case c == '/' && i+1 < n && stmt[i+1] == '*':
			end := strings.Index(stmt[i+2:], "*/")
			if end < 0 {
				return nil, blocked("", "닫히지 않은 주석입니다")
			}
			i += 2 + end + 2
		case c == ';':
			if ended {
				return nil, multi
			}
			ended = true
			i++
		case ended:
			return nil, multi
		case c == '\'' || c == '"' || c == '`' || c == '[':
			end, ok := skipQuoted(stmt, i)
			if !ok {
				return nil, blocked("", "닫히지 않은 문자열 또는 식별자입니다")
			}
			kind := tokIdent
			if c == '\'' {
				kind = tokString
			}
			toks = append(toks, token{kind: kind, text: stmt[i:end], depth: depth})
			i = end
		case isWordByte(c):
			start := i
			for i < n && isWordByte(stmt[i]) {
				i++
			}
			toks = append(toks, token{kind: tokWord, text: strings.ToUpper(stmt[start:i]), depth: depth})
		default:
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
	if len(toks) == 0 {
		return nil, blocked("", "빈 문장입니다")
	}
	return toks, nil
}

func blocked(keyword, reason string) error {
	return &BlockedError{Keyword: keyword, Reason: reason}
}

// skipQuoted returns the index after the closing quote of the literal or
// identifier that starts at s[start]. A doubled quote is an escaped quote;
// […] has no escape.
func skipQuoted(s string, start int) (int, bool) {
	q := s[start]
	if q == '[' {
		end := strings.IndexByte(s[start+1:], ']')
		if end < 0 {
			return 0, false
		}
		return start + 1 + end + 1, true
	}
	for i := start + 1; i < len(s); i++ {
		if s[i] == q {
			if i+1 < len(s) && s[i+1] == q {
				i++
				continue
			}
			return i + 1, true
		}
	}
	return 0, false
}

func hasWord(toks []token, w string) bool {
	for _, t := range toks {
		if isWord(t, w) {
			return true
		}
	}
	return false
}

func isWord(t token, w string) bool {
	return t.kind == tokWord && t.text == w
}

func isPunct(t token, p string) bool {
	return t.kind == tokPunct && t.text == p
}

func isWordByte(c byte) bool {
	return c == '_' || c == '$' || (c >= '0' && c <= '9') || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || c >= 0x80
}
