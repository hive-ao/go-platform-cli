// @author Seok Kyun. Choi.
// @since 2026-12-23
package google

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

// contactFields는 읽어 오는 People API 칸이다.
const contactFields = "names,emailAddresses,phoneNumbers,organizations,biographies,metadata"

// Contact는 연락처 하나(People API의 Person)다.
type Contact struct {
	ResourceName  string         `json:"resourceName,omitempty"` // people/c123
	Etag          string         `json:"etag,omitempty"`
	Names         []ContactName  `json:"names,omitempty"`
	Emails        []ContactValue `json:"emailAddresses,omitempty"`
	Phones        []ContactValue `json:"phoneNumbers,omitempty"`
	Organizations []ContactOrg   `json:"organizations,omitempty"`
	Biographies   []ContactValue `json:"biographies,omitempty"`
	Metadata      map[string]any `json:"metadata,omitempty"`
}

// ContactName은 이름이다.
type ContactName struct {
	DisplayName string `json:"displayName,omitempty"`
	GivenName   string `json:"givenName,omitempty"`
	FamilyName  string `json:"familyName,omitempty"`
}

// ContactValue는 값 하나(메일·전화·메모)다.
type ContactValue struct {
	Value string `json:"value"`
	Type  string `json:"type,omitempty"`
}

// ContactOrg는 소속이다.
type ContactOrg struct {
	Name  string `json:"name,omitempty"`
	Title string `json:"title,omitempty"`
}

// ContactPage는 연락처의 한 쪽이다.
type ContactPage struct {
	Contacts []Contact `json:"connections"`
	Total    int       `json:"totalPeople,omitempty"`
	Page
}

// ContactInput은 만들거나 고칠 칸이다. 비어 있는 칸은 건드리지 않고, 준 칸은 통째로 바꾼다.
type ContactInput struct {
	GivenName, FamilyName string
	Emails, Phones        []string
	Organization, Title   string
	Note                  string
}

func (in ContactInput) apply(c *Contact) []string {
	var fields []string
	if in.GivenName != "" || in.FamilyName != "" {
		var n ContactName
		if len(c.Names) > 0 {
			n = ContactName{GivenName: c.Names[0].GivenName, FamilyName: c.Names[0].FamilyName}
		}
		if in.GivenName != "" {
			n.GivenName = in.GivenName
		}
		if in.FamilyName != "" {
			n.FamilyName = in.FamilyName
		}
		c.Names, fields = []ContactName{n}, append(fields, "names")
	}
	values := func(in []string) []ContactValue {
		out := make([]ContactValue, len(in))
		for i, v := range in {
			out[i] = ContactValue{Value: v}
		}
		return out
	}
	if len(in.Emails) > 0 {
		c.Emails, fields = values(in.Emails), append(fields, "emailAddresses")
	}
	if len(in.Phones) > 0 {
		c.Phones, fields = values(in.Phones), append(fields, "phoneNumbers")
	}
	if in.Organization != "" || in.Title != "" {
		var o ContactOrg
		if len(c.Organizations) > 0 {
			o = c.Organizations[0]
		}
		if in.Organization != "" {
			o.Name = in.Organization
		}
		if in.Title != "" {
			o.Title = in.Title
		}
		c.Organizations, fields = []ContactOrg{o}, append(fields, "organizations")
	}
	if in.Note != "" {
		c.Biographies, fields = []ContactValue{{Value: in.Note}}, append(fields, "biographies")
	}
	return fields
}

// ContactResource는 "people/c123"이나 "c123"을 자원 이름으로 바꾼다.
func ContactResource(s string) (string, error) {
	id := strings.TrimPrefix(s, "people/")
	if id == "" || id == "." || id == ".." || strings.ContainsAny(id, "/:?#%") {
		return "", fmt.Errorf("연락처 ID는 people/<ID> 형식입니다: %q", s)
	}
	return "people/" + id, nil
}

// ListContacts는 내 연락처를 돌려준다.
func (c *Client) ListContacts(ctx context.Context, max int, page string) (*ContactPage, error) {
	p := &ContactPage{}
	err := c.call(ctx, Contacts, "GET", "people/me/connections", qs("personFields", contactFields, "pageSize", itoa(max), "pageToken", page), nil, p)
	if p.Contacts == nil {
		p.Contacts = []Contact{}
	}
	return p, err
}

// SearchContacts는 이름·메일·전화 앞부분으로 내 연락처를 찾는다(쪽 넘김 없음, 최대 30).
// 구글이 요구하는 대로 빈 검색을 먼저 보내 색인을 깨운다.
func (c *Client) SearchContacts(ctx context.Context, query string, max int) ([]Contact, error) {
	if err := c.call(ctx, Contacts, "GET", "people:searchContacts", map[string][]string{"query": {""}, "readMask": {"names"}}, nil, nil); err != nil {
		return nil, err
	}
	var r struct {
		Results []struct {
			Person Contact `json:"person"`
		} `json:"results"`
	}
	if err := c.call(ctx, Contacts, "GET", "people:searchContacts", qs("query", query, "readMask", contactFields, "pageSize", itoa(max)), nil, &r); err != nil {
		return nil, err
	}
	out := []Contact{}
	for _, x := range r.Results {
		out = append(out, x.Person)
	}
	return out, nil
}

// GetContact는 연락처 하나를 읽는다.
func (c *Client) GetContact(ctx context.Context, name string) (*Contact, error) {
	res, err := ContactResource(name)
	if err != nil {
		return nil, err
	}
	out := &Contact{}
	return out, c.call(ctx, Contacts, "GET", res, qs("personFields", contactFields), nil, out)
}

// CreateContact는 연락처를 만든다.
func (c *Client) CreateContact(ctx context.Context, in ContactInput) (*Contact, error) {
	body := &Contact{}
	if len(in.apply(body)) == 0 {
		return nil, errors.New("만들 칸이 하나도 없습니다")
	}
	out := &Contact{}
	return out, c.call(ctx, Contacts, "POST", "people:createContact", qs("personFields", contactFields), body, out)
}

// UpdateContact는 준 칸만 바꾼다. 지금 값과 etag를 먼저 읽어, 그 사이 남이 고쳤으면 구글이 거절한다.
func (c *Client) UpdateContact(ctx context.Context, name string, in ContactInput) (*Contact, error) {
	cur, err := c.GetContact(ctx, name)
	if err != nil {
		return nil, err
	}
	fields := in.apply(cur)
	if len(fields) == 0 {
		return nil, errors.New("고칠 칸이 하나도 없습니다")
	}
	res, err := ContactResource(name)
	if err != nil {
		return nil, err
	}
	out := &Contact{}
	return out, c.call(ctx, Contacts, "PATCH", res+":updateContact", qs("updatePersonFields", strings.Join(fields, ","), "personFields", contactFields), cur, out)
}
