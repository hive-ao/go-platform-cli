// @author Seok Kyun. Choi.
// @since 2026-07-02
package api

import (
	"fmt"

	"github.com/xanzy/go-gitlab"
)

// FileContent is the result of fetching a single repository file.
type FileContent struct {
	Path    string `json:"path"`
	Ref     string `json:"ref"`
	Content string `json:"content"`
}

// GetFileContent fetches the raw content of a file at the given ref
// (branch name, tag, or commit SHA). ref defaults to the project's default
// branch when empty.
func GetFileContent(client *gitlab.Client, projectPath, filePath, ref string) (*FileContent, error) {
	opt := &gitlab.GetRawFileOptions{}
	if ref != "" {
		opt.Ref = gitlab.Ptr(ref)
	}

	raw, _, err := client.RepositoryFiles.GetRawFile(projectPath, filePath, opt)
	if err != nil {
		return nil, fmt.Errorf("파일을 조회할 수 없습니다 (%s %s@%s): %w", projectPath, filePath, ref, err)
	}

	return &FileContent{
		Path:    filePath,
		Ref:     ref,
		Content: string(raw),
	}, nil
}
