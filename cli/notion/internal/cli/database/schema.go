// @author Seok Kyun. Choi.
// @since 2026-12-10

package database

import (
	"encoding/json"
	"errors"
	"net/url"
	"sort"
	"strings"
)

// optionTypes는 options 배열을 가진 속성 형이다. 이 형의 options는 "남길 선택지 전체"라서
// 지금 선택지 중 빠진 것은 Notion이 지운다.
var optionTypes = []string{"select", "multi_select", "status"}

// notTypeKeys는 속성 변경 항목에서 형 키가 아닌 키다.
var notTypeKeys = map[string]bool{"id": true, "name": true, "description": true, "type": true}

// typeChange는 속성의 형이 바뀌는 항목이다.
type typeChange struct {
	Property string
	From, To string
}

// optionRemoval은 속성에서 빠지는 선택지다.
type optionRemoval struct {
	Property string
	Options  []string
}

// schemaChanges는 --properties가 지금 스키마에서 형을 바꾸거나 선택지를 빼는 곳이다.
type schemaChanges struct {
	Types   []typeChange
	Options []optionRemoval
}

type option struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type optionList struct {
	Options []option `json:"options"`
}

// current는 GET /databases 응답의 속성 하나다.
type current struct {
	ID          string      `json:"id"`
	Name        string      `json:"name"`
	Type        string      `json:"type"`
	Select      *optionList `json:"select"`
	MultiSelect *optionList `json:"multi_select"`
	Status      *optionList `json:"status"`
}

// options는 지금 속성의 선택지다. 선택지가 없는 형이면 nil이다.
func (c current) options() []option {
	var l *optionList
	switch c.Type {
	case "select":
		l = c.Select
	case "multi_select":
		l = c.MultiSelect
	case "status":
		l = c.Status
	}
	if l == nil {
		return nil
	}
	return l.Options
}

// diffSchema는 지금 스키마(GET 응답)와 --properties 본문을 견줘 형 바꾸기·선택지 빼기를 찾는다.
// 값이 null인 항목(속성 지우기)은 따로 막으므로 보지 않는다. 지금 스키마에 없는 키는 새 속성이다.
// 응답에 properties가 없으면 견줄 수 없으므로 오류다 — 확인 없이 보내지 않는다.
func diffSchema(raw json.RawMessage, props map[string]any) (schemaChanges, error) {
	var db struct {
		Properties map[string]current `json:"properties"`
	}
	if err := json.Unmarshal(raw, &db); err != nil {
		return schemaChanges{}, errors.New("지금 스키마를 읽지 못해 형·선택지 변경을 확인할 수 없습니다: " + err.Error())
	}
	if db.Properties == nil {
		return schemaChanges{}, errors.New("데이터베이스 응답에 properties가 없어 형·선택지 변경을 확인할 수 없습니다 (Notion-Version을 확인하세요)")
	}
	var out schemaChanges
	for _, key := range sortedKeys(props) {
		entry, ok := props[key].(map[string]any)
		if !ok {
			continue
		}
		name, cur, found := findProperty(key, db.Properties)
		if !found {
			continue
		}
		if to := newType(entry, cur.Type); to != "" {
			out.Types = append(out.Types, typeChange{Property: name, From: cur.Type, To: to})
		}
		if removed := removedOptions(cur.options(), entry); len(removed) > 0 {
			out.Options = append(out.Options, optionRemoval{Property: name, Options: removed})
		}
	}
	return out, nil
}

// findProperty는 변경 항목의 키(속성 이름 또는 ID)로 지금 속성을 찾는다. name은 지금 스키마의 속성 이름이다.
func findProperty(key string, props map[string]current) (name string, p current, found bool) {
	if p, ok := props[key]; ok {
		return key, p, true
	}
	unesc := func(s string) string {
		if u, err := url.PathUnescape(s); err == nil {
			return u
		}
		return s
	}
	for _, n := range sortedKeys(props) {
		p := props[n]
		if p.Name == key || (p.ID != "" && unesc(p.ID) == unesc(key)) {
			return n, p, true
		}
	}
	return "", current{}, false
}

// newType은 변경 항목이 지금과 다른 형이면 그 형(키가 여럿이면 쉼표로 이은 이름)을, 아니면 ""를 돌려준다.
// type 값이 있으면 그 값이, 없으면 id·name·description 밖의 키가 형이다.
func newType(entry map[string]any, cur string) string {
	if t, ok := entry["type"].(string); ok && t != "" {
		if t != cur {
			return t
		}
		return ""
	}
	var other []string
	for k := range entry {
		if !notTypeKeys[k] && k != cur {
			other = append(other, k)
		}
	}
	sort.Strings(other)
	return strings.Join(other, ",")
}

// removedOptions는 지금 선택지 중 항목의 options 배열에 없는 것이다(id나 name이 하나라도 같으면 남은 것).
// options 배열이 없으면 지금 목록을 그대로 두는 것이라 빈 목록이다.
func removedOptions(cur []option, entry map[string]any) []string {
	var keep []option
	has := false
	for _, t := range optionTypes {
		m, ok := entry[t].(map[string]any)
		if !ok {
			continue
		}
		arr, ok := m["options"].([]any)
		if !ok {
			continue
		}
		has = true
		for _, o := range arr {
			om, _ := o.(map[string]any)
			id, _ := om["id"].(string)
			nm, _ := om["name"].(string)
			keep = append(keep, option{ID: id, Name: nm})
		}
	}
	if !has {
		return nil
	}
	var removed []string
	for _, c := range cur {
		kept := false
		for _, k := range keep {
			if (c.ID != "" && k.ID == c.ID) || (c.Name != "" && k.Name == c.Name) {
				kept = true
				break
			}
		}
		if !kept {
			label := c.Name
			if label == "" {
				label = c.ID
			}
			removed = append(removed, label)
		}
	}
	return removed
}

// sortedKeys는 맵 키를 정렬해 돌려준다(출력·검사 순서가 늘 같게).
func sortedKeys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
