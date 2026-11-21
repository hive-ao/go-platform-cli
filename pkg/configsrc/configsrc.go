// @author Seok Kyun. Choi.
// @since 2026-11-22

// Package configsrc는 CLI 설정 파일의 내용을 환경변수(`<NAME>_CLI_CONFIG_DATA`)로
// 받을 수 있게 하는 공용 규칙이다.
//
// env 값이 비어 있지 않으면 설정 파일 대신 그 값(설정 파일과 같은 YAML)을 쓰고,
// 설정을 파일에 저장하는 길은 CheckWritable로 막는다. 값에는 토큰이 들어 있으므로
// 이 패키지의 오류 메시지는 값 내용을 담지 않는다.
package configsrc

import (
	"errors"
	"fmt"
	"os"
)

// ErrReadOnly는 env 설정이 있어 설정을 저장할 수 없을 때의 오류다. 호출자는
// errors.Is로 확인해 사용법 오류(종료 코드 2)로 낸다.
var ErrReadOnly = errors.New("설정이 환경변수로 주어져 파일에 저장할 수 없습니다")

// Read는 envName 값이 비어 있지 않으면 그 바이트를, 아니면 path 파일의 내용을
// 돌려준다. fromEnv는 env 값을 썼는지다. 파일이 없으면 (nil, false, nil)이다.
func Read(envName, path string) (data []byte, fromEnv bool, err error) {
	if v := os.Getenv(envName); v != "" {
		return []byte(v), true, nil
	}
	b, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, false, nil
		}
		return nil, false, fmt.Errorf("설정 파일을 읽을 수 없습니다 (%s): %w", path, err)
	}
	return b, false, nil
}

// Active는 envName 값이 비어 있지 않은지 돌려준다.
func Active(envName string) bool { return os.Getenv(envName) != "" }

// CheckWritable은 설정을 파일에 쓰기 전에 부른다. envName이 있으면 envName을
// 적은 ErrReadOnly 래핑 오류를, 없으면 nil을 돌려준다.
func CheckWritable(envName string) error {
	if Active(envName) {
		return fmt.Errorf("%w (%s)", ErrReadOnly, envName)
	}
	return nil
}
