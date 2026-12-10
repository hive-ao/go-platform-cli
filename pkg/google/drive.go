// @author Seok Kyun. Choi.
// @since 2026-12-10
package google

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime/multipart"
	"net/textproto"
	"net/url"
	"strings"
)

// 드라이브 MIME 형식.
const (
	MimeFolder = "application/vnd.google-apps.folder"
)

// DriveUser는 파일의 소유자·수정자다.
type DriveUser struct {
	DisplayName  string `json:"displayName,omitempty"`
	EmailAddress string `json:"emailAddress,omitempty"`
}

// File은 드라이브의 파일·폴더다.
type File struct {
	ID             string      `json:"id,omitempty"`
	Name           string      `json:"name,omitempty"`
	MimeType       string      `json:"mimeType,omitempty"`
	Description    string      `json:"description,omitempty"`
	Parents        []string    `json:"parents,omitempty"`
	Trashed        bool        `json:"trashed,omitempty"`
	Starred        bool        `json:"starred,omitempty"`
	Shared         bool        `json:"shared,omitempty"`
	Size           string      `json:"size,omitempty"` // 드라이브가 문자열로 준다
	WebViewLink    string      `json:"webViewLink,omitempty"`
	WebContentLink string      `json:"webContentLink,omitempty"`
	CreatedTime    string      `json:"createdTime,omitempty"`
	ModifiedTime   string      `json:"modifiedTime,omitempty"`
	Owners         []DriveUser `json:"owners,omitempty"`
}

// FileList는 파일 목록 한 쪽이다.
type FileList struct {
	Files         []File `json:"files"`
	NextPageToken string `json:"nextPageToken,omitempty"`
}

// DefaultFileFields는 목록·조회가 기본으로 요청하는 칸이다.
const DefaultFileFields = "id,name,mimeType,description,parents,trashed,starred,shared,size,webViewLink,createdTime,modifiedTime,owners(displayName,emailAddress)"

// FileListOpts는 파일 목록의 조건이다.
type FileListOpts struct {
	// Q는 드라이브 검색식이다(예: "name contains 'x' and trashed=false").
	Q         string
	PageSize  int
	PageToken string
	OrderBy   string
	Fields    string // 비면 파일 칸은 DefaultFileFields
	Spaces    string // drive | appDataFolder
	DriveID   string // 공유 드라이브 하나만 볼 때
	AllDrives bool   // 공유 드라이브까지 (corpora=allDrives)
}

func driveFileQuery(fields string) url.Values {
	if fields == "" {
		fields = DefaultFileFields
	}
	return qs("fields", fields, "supportsAllDrives", "true")
}

// ListFiles는 파일 목록을 가져온다.
func (c *Client) ListFiles(ctx context.Context, o FileListOpts) (*FileList, error) {
	f := o.Fields
	if f == "" {
		f = "nextPageToken,files(" + DefaultFileFields + ")"
	}
	q := qs("q", o.Q, "pageSize", itoa(o.PageSize), "pageToken", o.PageToken, "orderBy", o.OrderBy,
		"fields", f, "spaces", o.Spaces, "supportsAllDrives", "true", "includeItemsFromAllDrives", "true")
	switch {
	case o.DriveID != "":
		q.Set("corpora", "drive")
		q.Set("driveId", o.DriveID)
	case o.AllDrives:
		q.Set("corpora", "allDrives")
	}
	var out FileList
	return &out, c.call(ctx, Drive, "GET", "files", q, nil, &out)
}

// GetFile은 파일 메타데이터를 가져온다.
func (c *Client) GetFile(ctx context.Context, id, fields string) (*File, error) {
	var out File
	return &out, c.call(ctx, Drive, "GET", "files/"+esc(id), driveFileQuery(fields), nil, &out)
}

// CreateFolder는 폴더를 만든다. parent가 비면 내 드라이브 루트다.
func (c *Client) CreateFolder(ctx context.Context, name, parent string) (*File, error) {
	f := File{Name: name, MimeType: MimeFolder}
	if parent != "" {
		f.Parents = []string{parent}
	}
	var out File
	return &out, c.call(ctx, Drive, "POST", "files", driveFileQuery(""), f, &out)
}

// UploadFile은 파일을 올린다(메타데이터와 내용을 한 번에 보내는 multipart — 내용을 메모리에 올린다).
// mimeType이 비면 application/octet-stream이다.
func (c *Client) UploadFile(ctx context.Context, name, mimeType string, parents []string, content io.Reader) (*File, error) {
	if name == "" {
		return nil, errors.New("파일 이름이 비었습니다")
	}
	meta := File{Name: name, Parents: parents}
	body, ctype, err := multipartRelated(meta, mimeType, content)
	if err != nil {
		return nil, err
	}
	q := driveFileQuery("")
	q.Set("uploadType", "multipart")
	return c.upload(ctx, "POST", "files", q, body, ctype)
}

// UpdateFileContent는 기존 파일의 내용을 바꾼다.
func (c *Client) UpdateFileContent(ctx context.Context, id, mimeType string, content io.Reader) (*File, error) {
	body, ctype, err := multipartRelated(File{}, mimeType, content)
	if err != nil {
		return nil, err
	}
	q := driveFileQuery("")
	q.Set("uploadType", "multipart")
	return c.upload(ctx, "PATCH", "files/"+esc(id), q, body, ctype)
}

func (c *Client) upload(ctx context.Context, method, path string, q url.Values, body []byte, ctype string) (*File, error) {
	resp, err := c.do(ctx, request{api: DriveUpload, method: method, path: path, query: q, contentType: ctype, body: body})
	if err != nil {
		return nil, err
	}
	var out File
	if err := json.Unmarshal(resp.Body, &out); err != nil {
		return nil, errors.New("업로드 응답을 해석할 수 없습니다")
	}
	return &out, nil
}

func multipartRelated(meta File, mimeType string, content io.Reader) ([]byte, string, error) {
	if mimeType == "" {
		mimeType = "application/octet-stream"
	}
	if strings.ContainsAny(mimeType, "\r\n") {
		return nil, "", errors.New("MIME 형식에 줄바꿈을 쓸 수 없습니다")
	}
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	mh := textproto.MIMEHeader{}
	mh.Set("Content-Type", "application/json; charset=UTF-8")
	pw, err := w.CreatePart(mh)
	if err != nil {
		return nil, "", err
	}
	if err := json.NewEncoder(pw).Encode(meta); err != nil {
		return nil, "", err
	}
	ch := textproto.MIMEHeader{}
	ch.Set("Content-Type", mimeType)
	pw, err = w.CreatePart(ch)
	if err != nil {
		return nil, "", err
	}
	if _, err := io.Copy(pw, content); err != nil {
		return nil, "", err
	}
	if err := w.Close(); err != nil {
		return nil, "", err
	}
	return buf.Bytes(), "multipart/related; boundary=" + w.Boundary(), nil
}

// FileUpdate는 파일 메타데이터의 고칠 칸이다. nil·빈 값은 건드리지 않는다.
type FileUpdate struct {
	Name        string `json:"name,omitempty"`
	Description string `json:"description,omitempty"`
	Starred     *bool  `json:"starred,omitempty"`
	Trashed     *bool  `json:"trashed,omitempty"`
}

// UpdateFile은 메타데이터를 고친다. addParents·removeParents로 폴더를 옮긴다.
func (c *Client) UpdateFile(ctx context.Context, id string, u FileUpdate, addParents, removeParents []string) (*File, error) {
	q := driveFileQuery("")
	if len(addParents) > 0 {
		q.Set("addParents", strings.Join(addParents, ","))
	}
	if len(removeParents) > 0 {
		q.Set("removeParents", strings.Join(removeParents, ","))
	}
	var out File
	return &out, c.call(ctx, Drive, "PATCH", "files/"+esc(id), q, u, &out)
}

// TrashFile은 파일을 휴지통에 넣는다(되살릴 수 있다).
func (c *Client) TrashFile(ctx context.Context, id string) (*File, error) {
	t := true
	return c.UpdateFile(ctx, id, FileUpdate{Trashed: &t}, nil, nil)
}

// UntrashFile은 휴지통의 파일을 되살린다.
func (c *Client) UntrashFile(ctx context.Context, id string) (*File, error) {
	t := false
	return c.UpdateFile(ctx, id, FileUpdate{Trashed: &t}, nil, nil)
}

// CopyFile은 파일을 복사한다.
func (c *Client) CopyFile(ctx context.Context, id, name, parent string) (*File, error) {
	body := File{Name: name}
	if parent != "" {
		body.Parents = []string{parent}
	}
	var out File
	return &out, c.call(ctx, Drive, "POST", "files/"+esc(id)+"/copy", driveFileQuery(""), body, &out)
}

// Download는 파일 내용을 흘려 받는다(구글 문서류는 안 된다 — Export). 호출자가 닫는다.
func (c *Client) Download(ctx context.Context, id string) (io.ReadCloser, error) {
	return c.stream(ctx, request{api: Drive, method: "GET", path: "files/" + esc(id), query: qs("alt", "media", "supportsAllDrives", "true")})
}

// Export는 구글 문서·시트·슬라이드를 mimeType(예: application/pdf)으로 내려 받는다. 호출자가 닫는다.
func (c *Client) Export(ctx context.Context, id, mimeType string) (io.ReadCloser, error) {
	return c.stream(ctx, request{api: Drive, method: "GET", path: "files/" + esc(id) + "/export", query: qs("mimeType", mimeType)})
}

// Permission은 파일의 공유 항목이다.
type Permission struct {
	ID           string `json:"id,omitempty"`
	Type         string `json:"type,omitempty"` // user | group | domain | anyone
	Role         string `json:"role,omitempty"` // reader | commenter | writer | fileOrganizer | organizer | owner
	EmailAddress string `json:"emailAddress,omitempty"`
	Domain       string `json:"domain,omitempty"`
	DisplayName  string `json:"displayName,omitempty"`
}

// ListPermissions는 파일의 공유 목록을 가져온다.
func (c *Client) ListPermissions(ctx context.Context, fileID string) ([]Permission, error) {
	var out struct {
		Permissions []Permission `json:"permissions"`
	}
	q := qs("fields", "permissions(id,type,role,emailAddress,domain,displayName)", "supportsAllDrives", "true")
	err := c.call(ctx, Drive, "GET", "files/"+esc(fileID)+"/permissions", q, nil, &out)
	return out.Permissions, err
}

// ShareOpts는 공유를 만들 때의 옵션이다.
type ShareOpts struct {
	// Notify는 공유 받는 사람에게 메일을 보낸다.
	Notify  bool
	Message string
}

// CreatePermission은 파일을 공유한다(사용자·그룹·도메인·링크가 있는 모든 사용자).
func (c *Client) CreatePermission(ctx context.Context, fileID string, p Permission, o ShareOpts) (*Permission, error) {
	if p.Type == "" || p.Role == "" {
		return nil, errors.New("공유에는 type과 role이 필요합니다")
	}
	p.ID = ""
	q := qs("supportsAllDrives", "true", "emailMessage", o.Message)
	if o.Notify {
		q.Set("sendNotificationEmail", "true")
	} else {
		q.Set("sendNotificationEmail", "false")
		q.Del("emailMessage")
	}
	var out Permission
	return &out, c.call(ctx, Drive, "POST", "files/"+esc(fileID)+"/permissions", q, p, &out)
}

// UpdatePermission은 공유 항목의 역할을 바꾼다.
func (c *Client) UpdatePermission(ctx context.Context, fileID, permissionID, role string) (*Permission, error) {
	var out Permission
	return &out, c.call(ctx, Drive, "PATCH", "files/"+esc(fileID)+"/permissions/"+esc(permissionID),
		qs("supportsAllDrives", "true"), map[string]string{"role": role}, &out)
}

// About은 내 계정과 저장 공간 요약이다.
type About struct {
	User         DriveUser `json:"user"`
	StorageQuota struct {
		Limit             string `json:"limit,omitempty"`
		Usage             string `json:"usage,omitempty"`
		UsageInDrive      string `json:"usageInDrive,omitempty"`
		UsageInDriveTrash string `json:"usageInDriveTrash,omitempty"`
	} `json:"storageQuota"`
}

// About은 드라이브 계정 요약을 가져온다.
func (c *Client) About(ctx context.Context) (*About, error) {
	var out About
	return &out, c.call(ctx, Drive, "GET", "about", qs("fields", "user(displayName,emailAddress),storageQuota"), nil, &out)
}

// SharedDrive는 공유 드라이브다.
type SharedDrive struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// ListSharedDrives는 내가 볼 수 있는 공유 드라이브를 가져온다.
func (c *Client) ListSharedDrives(ctx context.Context) ([]SharedDrive, error) {
	var out struct {
		Drives []SharedDrive `json:"drives"`
	}
	err := c.call(ctx, Drive, "GET", "drives", qs("pageSize", "100"), nil, &out)
	return out.Drives, err
}
