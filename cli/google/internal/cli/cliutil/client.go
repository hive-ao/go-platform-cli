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
	"github.com/hive-ao/go-platform-cli/pkg/google"
	"github.com/hive-ao/go-platform-cli/pkg/guard"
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
	// BuiltinClient는 이 토큰이 내장 클라이언트의 것인지다.
	BuiltinClient bool
	// Rotated는 다시 로그인한 파일 토큰이 설정의 refresh_token을 대신하는지다.
	Rotated bool
	// TokenErr는 토큰 파일을 읽지 못한 오류, ClientErr는 요구한 내장 클라이언트가 없는 오류다.
	TokenErr, ClientErr error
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
	if stored != nil {
		cred.Client, err = cfg.TokenClient(stored.BuiltinClient)
		cred.BuiltinClient = stored.BuiltinClient
	} else {
		cred.Client, err = cfg.OAuthClient()
		cred.BuiltinClient = cfg.Default.BuiltinClient || cred.Client.Source == config.SourceBuiltin
	}
	if errors.Is(err, config.ErrNoBuiltin) {
		cred.ClientErr = &ArgError{Err: err}
	} else if err != nil {
		return Credential{}, err
	}
	return cred, nil
}

// TokenURL이 비지 않으면 토큰 엔드포인트를 바꾼다(테스트용).
var TokenURL = ""

// TokenSource는 이 설정으로 액세스 토큰을 받는 길이다. 클라이언트·토큰이 없으면 오류다.
func TokenSource(cfg *config.Config) (*google.RefreshSource, error) {
	if err := cfg.CheckProfile(); err != nil {
		return nil, Args("%v", err)
	}
	cred, err := Resolve(cfg)
	if err != nil {
		return nil, err
	}
	if cred.ClientErr != nil {
		return nil, cred.ClientErr
	}
	if cred.Client.Source == "" {
		return nil, &AuthError{Err: errors.New("OAuth 클라이언트가 설정되지 않았습니다 — client_id·client_secret(또는 client_secret_file)을 넣으세요"), NoHint: true}
	}
	if cred.TokenErr != nil {
		return nil, cred.TokenErr
	}
	if cred.RefreshToken == "" {
		profile, _ := cfg.ResolveProfile()
		return nil, &AuthError{Err: fmt.Errorf("로그인되어 있지 않습니다 (프로필 %s)", profile)}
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
	if google.WorkspaceOnly(err) {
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
