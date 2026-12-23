// @author Seok Kyun. Choi.
// @since 2026-12-10
package cliutil

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/hive-ao/go-platform-cli/cli/google/internal/config"
	"github.com/hive-ao/go-platform-cli/cli/google/internal/tokenstore"
	"github.com/hive-ao/go-platform-cli/pkg/configsrc"
	"github.com/hive-ao/go-platform-cli/pkg/google"
	"github.com/hive-ao/go-platform-cli/pkg/guard"
	"github.com/hive-ao/go-platform-cli/pkg/oauthlogin"
)

// Credential은 지금 쓸 리프레시 토큰과 그 클라이언트다.
type Credential struct {
	RefreshToken string
	// Source는 토큰의 출처다: config | file | none.
	Source    string
	Client    config.Client
	TokenPath string
	// Expiry는 토큰 파일에 적힌 액세스 토큰 만료다.
	Expiry time.Time
	// Granted·Requested는 토큰 파일에 적힌 허락된 범위와 로그인 때 요청한 범위다.
	Granted, Requested []string
	// BuiltinClient는 이 토큰을 하이브 클라우드로 받았는지다.
	BuiltinClient bool
	// Rotated는 다시 로그인한 파일 토큰이 설정의 refresh_token을 대신하는지다.
	Rotated bool
	// TokenErr는 토큰 파일을 읽지 못한 오류다.
	TokenErr error
}

// Resolve는 설정의 refresh_token(그 토큰 위에서 다시 로그인했으면 토큰 파일), 없으면 토큰 파일을 고르고 그 토큰에 맞는 클라이언트를 정한다.
func Resolve(cfg *config.Config) (Credential, error) {
	path, err := cfg.TokenPath()
	if err != nil {
		return Credential{}, Args("%v", err)
	}
	cred := Credential{Source: "none", TokenPath: path}
	var stored *tokenstore.Stored
	if seed := cfg.Default.RefreshToken; seed != "" {
		cred.Source, cred.RefreshToken = "config", seed
		// 파일이 없거나 못 읽으면 설정의 토큰을 쓴다.
		tok, err := (tokenstore.File{Path: path}).Load()
		if err == nil && tok.RefreshToken != "" && tok.Seed == tokenstore.Fingerprint(seed) {
			stored = tok
			cred.Source, cred.RefreshToken, cred.Expiry = "file", tok.RefreshToken, tok.Expiry
			cred.Rotated = tok.RefreshToken != seed
		}
	} else {
		tok, err := (tokenstore.File{Path: path}).Load()
		switch {
		case err == nil && tok.RefreshToken != "":
			stored = tok
			cred.Source, cred.RefreshToken, cred.Expiry = "file", tok.RefreshToken, tok.Expiry
		case err != nil && !errors.Is(err, google.ErrNoToken):
			cred.TokenErr = err
		}
	}
	switch {
	case stored != nil:
		cred.BuiltinClient = stored.BuiltinClient
		cred.Granted, cred.Requested = stored.Scopes, stored.Requested
		cred.Client, err = cfg.TokenClient(stored.BuiltinClient)
	case cred.Source == "config":
		cred.BuiltinClient = cfg.Default.BuiltinClient
		cred.Client, err = cfg.TokenClient(cfg.Default.BuiltinClient)
	default:
		cred.Client, err = cfg.OAuthClient()
		cred.BuiltinClient = cred.Client.Source == config.SourceBuiltin
	}
	if err != nil {
		return Credential{}, err
	}
	return cred, nil
}

// CloudSource는 하이브 클라우드로 받은 토큰의 TokenSource다.
type CloudSource struct {
	oauthlogin.Source
	// Scopes는 마지막 갱신이 알려 준 허락된 범위다.
	Scopes []string
}

// Token implements google.TokenSource.
func (s *CloudSource) Token(ctx context.Context) (*google.Token, error) {
	t, err := s.Source.Token(ctx)
	if err != nil {
		return nil, err
	}
	return &google.Token{AccessToken: t.AccessToken, RefreshToken: t.RefreshToken, Expiry: t.ExpiresAt, TokenType: "Bearer"}, nil
}

// newCloudSource는 갱신을 클라우드로만 하는 TokenSource다. 토큰 파일이 정본인 로그인은
// 파일을 잠그고 액세스 토큰을 나눠 쓴다. 설정의 토큰은 갱신 토큰이 바뀐 때만 파일에
// 남기고, 설정 내용 환경 변수로 돌 때는 파일을 쓰지 않는다.
func newCloudSource(cfg *config.Config, cred Credential) *CloudSource {
	s := &CloudSource{}
	s.RefreshToken = cred.RefreshToken
	cloud := oauthlogin.Cloud{}
	s.Refresh = func(ctx context.Context, rt string) (oauthlogin.CloudToken, error) {
		t, err := cloud.Refresh(ctx, rt)
		if err == nil {
			s.Scopes = t.Scopes
		}
		return t, err
	}
	if configsrc.Active(config.ConfigDataEnv) {
		return s
	}
	file := tokenstore.File{Path: cred.TokenPath}
	seed := ""
	if cfg.Default.RefreshToken != "" {
		seed = tokenstore.Fingerprint(cfg.Default.RefreshToken)
	}
	load := func() (*tokenstore.Stored, error) {
		st, err := file.Load()
		if err != nil {
			return nil, err
		}
		if !st.BuiltinClient || (seed != "" && st.Seed != seed) {
			return nil, google.ErrNoToken
		}
		return st, nil
	}
	s.Path = cred.TokenPath
	s.Load = func() (oauthlogin.Token, error) {
		st, err := load()
		if err != nil {
			return oauthlogin.Token{}, err
		}
		s.Scopes = st.Scopes
		return oauthlogin.Token{AccessToken: st.AccessToken, RefreshToken: st.RefreshToken, ExpiresAt: st.Expiry}, nil
	}
	s.Save = func(t oauthlogin.CloudToken) error {
		st, err := load()
		if err != nil {
			if t.RefreshToken == cred.RefreshToken {
				return nil // 설정의 토큰 그대로다 — 새로 남길 것이 없다.
			}
			st = &tokenstore.Stored{BuiltinClient: true, Seed: seed}
		}
		st.AccessToken, st.RefreshToken, st.Expiry, st.TokenType = t.AccessToken, t.RefreshToken, t.ExpiresAt, "Bearer"
		if len(t.Scopes) > 0 {
			st.Scopes = t.Scopes
		}
		if err := file.Save(st); err != nil {
			return fmt.Errorf("갱신한 토큰을 저장할 수 없습니다: %w", err)
		}
		return nil
	}
	return s
}

// TokenURL이 비지 않으면 토큰 엔드포인트를 바꾼다(테스트용).
var TokenURL = ""

// TokenSource는 이 설정으로 액세스 토큰을 받는 길이다. 클라이언트·토큰이 없으면 오류다.
func TokenSource(cfg *config.Config) (google.TokenSource, error) {
	if err := cfg.CheckProfile(); err != nil {
		return nil, Args("%v", err)
	}
	cred, err := Resolve(cfg)
	if err != nil {
		return nil, err
	}
	if cred.Client.Source == "" {
		return nil, &AuthError{Err: errors.New("OAuth 클라이언트가 설정되지 않았습니다 — client_id·client_secret(또는 client_secret_file)을 넣으세요. 하이브 로그인으로 받은 refresh_token이면 builtin_client: true를 함께 넣습니다"), NoHint: true}
	}
	if cred.TokenErr != nil {
		return nil, cred.TokenErr
	}
	if cred.RefreshToken == "" {
		profile, _ := cfg.ResolveProfile()
		return nil, &AuthError{Err: fmt.Errorf("로그인되어 있지 않습니다 (프로필 %s)", profile)}
	}
	if cred.Client.Source == config.SourceBuiltin {
		return newCloudSource(cfg, cred), nil
	}
	return &google.RefreshSource{
		Config:       google.OAuthConfig{ClientID: cred.Client.ID, ClientSecret: cred.Client.Secret, TokenURL: TokenURL},
		RefreshToken: cred.RefreshToken,
		HTTP:         &http.Client{Timeout: 30 * time.Second},
	}, nil
}

// NewClient는 cfg로 구글 클라이언트를 만든다. 테스트가 가짜 서버로 바꿔 끼운다.
var NewClient = func(ctx context.Context, cfg *config.Config) (*google.Client, error) {
	src, err := TokenSource(cfg)
	if err != nil {
		return nil, err
	}
	return google.NewClient(google.Options{Tokens: src, UserAgent: "google-cli"})
}

// Run은 API 명령 공통 몸통이다: 설정을 읽고, 클라이언트를 만들고, 설정된 시간 안에 fn을 돌려 결과를 쓴다.
func Run(cmd *cobra.Command, fn func(ctx context.Context, c *google.Client) (any, *Meta, error)) error {
	return run(cmd, true, fn)
}

// RunLong은 시간 상한이 없는 Run이다(큰 업로드·내려받기). 사용자가 Ctrl-C로 끝낸다.
func RunLong(cmd *cobra.Command, fn func(ctx context.Context, c *google.Client) (any, *Meta, error)) error {
	return run(cmd, false, fn)
}

func run(cmd *cobra.Command, bounded bool, fn func(ctx context.Context, c *google.Client) (any, *Meta, error)) error {
	cfg, err := config.Load(cmd.Flags())
	if err != nil {
		return err
	}
	ctx := cmd.Context()
	if ctx == nil {
		ctx = context.Background()
	}
	if bounded {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, time.Duration(cfg.Default.Timeout)*time.Second)
		defer cancel()
	}
	client, err := NewClient(ctx, cfg)
	if err != nil {
		return err
	}
	data, meta, err := fn(ctx, client)
	if err != nil {
		return WrapAPI(err)
	}
	if data == nil {
		return nil // fn이 출력을 직접 썼다(표준 출력으로 내려받기)
	}
	return WriteResult(cmd.OutOrStdout(), cfg, data, meta)
}

// WrapAPI는 챗·킵의 계정 종류 거절 가능성이 있는 오류에 AccountError를 씌운다.
func WrapAPI(err error) error {
	workspace := google.WorkspaceOnly(err)
	if svc, ok := google.MissingService(err); ok {
		err = &ScopeError{Service: svc, Err: err}
	} else {
		err = wrapAds(err)
	}
	if workspace {
		return &AccountError{Err: err}
	}
	return err
}

// Guard는 되돌릴 수 없는 명령을 허용 목록이 열기 전까지 막는다. RunE 맨 앞(프롬프트·API 호출보다 먼저)에서
// 부른다. flag는 명령 안의 위험한 갈래 하나다("drive share --public").
func Guard(cmd *cobra.Command, reason string, flag ...string) error {
	if err := guard.Check(BinName, guard.Op(cmd.CommandPath(), flag...), reason); err != nil {
		if guard.IsNotAllowed(err) {
			return err
		}
		return &NotAllowedError{Err: err}
	}
	return nil
}

// ConfirmDelete는 열린 삭제 명령의 확인 프롬프트다. --yes나 --agent면 묻지 않는다.
func ConfirmDelete(cmd *cobra.Command, prompt string) error {
	yes, _ := cmd.Flags().GetBool("yes")
	cfg, err := config.Load(cmd.Flags())
	if err != nil {
		return err
	}
	if yes || cfg.Agent.Enabled {
		return nil
	}
	ok, err := Confirm(cmd.InOrStdin(), cmd.ErrOrStderr(), prompt)
	if err != nil {
		return err
	}
	if !ok {
		return Args("취소했습니다")
	}
	return nil
}

// Confirm은 y/N를 묻는다.
func Confirm(in io.Reader, out io.Writer, prompt string) (bool, error) {
	if _, err := fmt.Fprintf(out, "%s [y/N] ", prompt); err != nil {
		return false, err
	}
	line, err := bufio.NewReader(in).ReadString('\n')
	if err != nil && err != io.EOF {
		return false, fmt.Errorf("입력을 읽을 수 없습니다: %w", err)
	}
	a := strings.ToLower(strings.TrimSpace(line))
	return a == "y" || a == "yes", nil
}

// ResolveAgentMode는 --agent가 켜졌는지 cobra가 하위 명령으로 가르기 전에 정한다
// (우선순위는 config.Load와 같다).
func ResolveAgentMode(args []string) bool {
	fs := pflag.NewFlagSet("google-cli-agent-detect", pflag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.ParseErrorsAllowlist.UnknownFlags = true
	fs.String("config", "", "")
	fs.String("client-secret-file", "", "")
	fs.String("profile", "", "")
	fs.Bool("agent", false, "")
	if err := fs.Parse(args); err != nil {
		return false
	}
	cfg, err := config.Load(fs)
	if err != nil {
		agent, _ := fs.GetBool("agent")
		return agent
	}
	return cfg.Agent.Enabled
}

// Split은 쉼표로 가른 플래그 값을 다듬어 돌려준다.
func Split(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// ReadText는 값(text)이나 파일(file, -면 표준 입력) 중 하나에서 글을 읽는다. 둘 다 주면 오류다.
func ReadText(cmd *cobra.Command, text, file, textFlag, fileFlag string) (string, error) {
	if text != "" && file != "" {
		return "", Args("--%s와 --%s는 함께 쓸 수 없습니다", textFlag, fileFlag)
	}
	if file == "" {
		return text, nil
	}
	var b []byte
	var err error
	if file == "-" {
		b, err = io.ReadAll(cmd.InOrStdin())
	} else {
		b, err = os.ReadFile(file)
	}
	if err != nil {
		return "", Args("--%s를 읽지 못했습니다: %v", fileFlag, err)
	}
	return string(b), nil
}

// ParseTime은 RFC 3339 플래그 값을 읽는다.
func ParseTime(flag, v string) (time.Time, error) {
	t, err := time.Parse(time.RFC3339, v)
	if err != nil {
		return time.Time{}, Args("--%s는 RFC 3339 형식이어야 합니다 (예: 2026-12-11T09:00:00+09:00): %q", flag, v)
	}
	return t, nil
}
