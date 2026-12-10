// @author Seok Kyun. Choi.
// @since 2026-12-10
package msgraph

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// A drive item is addressed by ref: a path starting with "/" ("/Documents/a.txt",
// "/" is the root) or an item id.
func itemPath(ref string) string {
	if ref == "" || ref == "/" {
		return "me/drive/root"
	}
	if strings.HasPrefix(ref, "/") {
		return "me/drive/root:" + escPath(ref)
	}
	return "me/drive/items/" + esc(ref)
}

// childrenPath is the collection path of a folder ref. A path ref needs the
// closing colon before the next segment.
func childrenPath(ref string) string {
	p := itemPath(ref)
	if strings.Contains(p, ":/") {
		p += ":"
	}
	return p + "/children"
}

func itemSub(ref, sub string) string {
	p := itemPath(ref)
	if strings.Contains(p, ":/") {
		p += ":"
	}
	return p + "/" + sub
}

func escPath(p string) string {
	segs := strings.Split(strings.Trim(p, "/"), "/")
	for i, s := range segs {
		segs[i] = esc(s)
	}
	return "/" + strings.Join(segs, "/")
}

// GetDrive reads the user's OneDrive (quota, owner).
func (c *Client) GetDrive(ctx context.Context) (Object, error) {
	return c.get(ctx, "me/drive", nil)
}

// ListChildren lists a folder's items.
func (c *Client) ListChildren(ctx context.Context, ref string, limit int) ([]Object, error) {
	return c.List(ctx, childrenPath(ref), nil, limit)
}

// GetItem reads one file or folder.
func (c *Client) GetItem(ctx context.Context, ref string) (Object, error) {
	return c.get(ctx, itemPath(ref), nil)
}

// SearchDrive searches the drive by name and content.
func (c *Client) SearchDrive(ctx context.Context, query string, limit int) ([]Object, error) {
	return c.List(ctx, "me/drive/root/search(q="+odataStr(query)+")", nil, limit)
}

// CreateFolder makes a folder named name under the folder ref. An existing
// name is an error (conflictBehavior=fail), never a rename or a replace.
func (c *Client) CreateFolder(ctx context.Context, parent, name string) (Object, error) {
	return c.post(ctx, childrenPath(parent), Object{
		"name":                              name,
		"folder":                            Object{},
		"@microsoft.graph.conflictBehavior": "fail",
	})
}

// UpdateItem renames or moves an item: name and/or parent (a folder ref).
func (c *Client) UpdateItem(ctx context.Context, ref, name, parent string) (Object, error) {
	patch := Object{}
	if name != "" {
		patch["name"] = name
	}
	if parent != "" {
		p := Object{}
		if strings.HasPrefix(parent, "/") || parent == "" {
			p["path"] = "/drive/root:" + strings.TrimRight(parent, "/")
		} else {
			p["id"] = parent
		}
		patch["parentReference"] = p
	}
	if len(patch) == 0 {
		return nil, errors.New("바꿀 항목이 없습니다 — 이름이나 위치")
	}
	return c.patch(ctx, itemPath(ref), patch)
}

// SmallUploadMax is the largest body sent in one request; bigger files use an
// upload session.
const SmallUploadMax = 4 << 20

// uploadChunk is the session chunk size, a multiple of 320 KiB as Graph needs.
const uploadChunk = 320 * 1024 * 32 // 10 MiB

// Upload puts data at the path (a "/folder/name.ext" ref). Without overwrite
// an existing file is an error, so nothing is replaced by accident.
func (c *Client) Upload(ctx context.Context, path string, data []byte, overwrite bool) (Object, error) {
	if !strings.HasPrefix(path, "/") || strings.HasSuffix(path, "/") {
		return nil, errors.New("올릴 경로는 /폴더/파일이름 형식이어야 합니다")
	}
	behavior := "fail"
	if overwrite {
		behavior = "replace"
	}
	if len(data) <= SmallUploadMax {
		q := url.Values{"@microsoft.graph.conflictBehavior": {behavior}}
		return c.JSON(ctx, Call{Method: http.MethodPut, Path: itemSub(path, "content"), Query: q,
			Body: data, ContentType: "application/octet-stream"})
	}
	sess, err := c.post(ctx, itemSub(path, "createUploadSession"),
		Object{"item": Object{"@microsoft.graph.conflictBehavior": behavior}})
	if err != nil {
		return nil, err
	}
	upURL := Str(sess, "uploadUrl")
	if upURL == "" {
		return nil, errors.New("업로드 세션 주소를 받지 못했습니다")
	}
	total := len(data)
	for off := 0; off < total; off += uploadChunk {
		end := off + uploadChunk
		if end > total {
			end = total
		}
		hdr := http.Header{"Content-Range": {fmt.Sprintf("bytes %d-%d/%d", off, end-1, total)}}
		// The session URL is pre-authenticated: no bearer token goes to it.
		resp, err := c.send(ctx, Call{Method: http.MethodPut, Body: data[off:end], ContentType: "application/octet-stream", Header: hdr}, upURL, false)
		if err != nil {
			return nil, err
		}
		if end == total {
			var o Object
			if err := json.Unmarshal(resp.Body, &o); err != nil {
				return nil, fmt.Errorf("업로드 결과를 해석할 수 없습니다: %w", err)
			}
			return o, nil
		}
	}
	return nil, errors.New("빈 파일은 큰 파일 경로로 올릴 수 없습니다")
}

// Download copies a file's content to w and returns the byte count.
func (c *Client) Download(ctx context.Context, ref string, w io.Writer) (int64, error) {
	resp, err := c.Do(ctx, Call{Path: itemSub(ref, "content")})
	if err != nil {
		return 0, err
	}
	n, err := io.Copy(w, bytes.NewReader(resp.Body))
	return n, err
}

// ListPermissions lists who an item is shared with and by which links.
func (c *Client) ListPermissions(ctx context.Context, ref string, limit int) ([]Object, error) {
	return c.List(ctx, itemSub(ref, "permissions"), nil, limit)
}

// Share link types and scopes for CreateShareLink.
const (
	LinkView = "view"
	LinkEdit = "edit"

	ScopeAnonymous    = "anonymous"
	ScopeOrganization = "organization"
)

// CreateShareLink creates a sharing link. Anyone who holds an anonymous link
// can open the item, which is why the CLI guards this call.
func (c *Client) CreateShareLink(ctx context.Context, ref, linkType, scope string) (Object, error) {
	if linkType != LinkView && linkType != LinkEdit {
		return nil, fmt.Errorf("링크 종류는 view 또는 edit: %q", linkType)
	}
	if scope != ScopeAnonymous && scope != ScopeOrganization {
		return nil, fmt.Errorf("링크 범위는 anonymous 또는 organization: %q", scope)
	}
	return c.post(ctx, itemSub(ref, "createLink"), Object{"type": linkType, "scope": scope})
}
