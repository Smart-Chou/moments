package handler

import (
	_ "embed"
	"os/exec"
	"strings"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/samber/do/v2"
)

//go:embed commits_raw.txt
var commitsRawData string


type CommitHandler struct {
	BaseHandler
}

type CommitVO struct {
	Hash      string `json:"hash"`
	ShortHash string `json:"shortHash"`
	Author    string `json:"author"`
	Email     string `json:"email"`
	Date      string `json:"date"`
	Message   string `json:"message"`
}

type CommitListVO struct {
	Commits     []CommitVO `json:"commits"`
	LatestHash  string     `json:"latestHash"`
	BehindCount int        `json:"behindCount"`
}

func NewCommitHandler(injector do.Injector) (*CommitHandler, error) {
	base, err := NewBaseHandler(injector)
	if err != nil {
		return nil, err
	}
	return &CommitHandler{BaseHandler: base}, nil
}

// parseCommits 解析管道分隔的 commit 文本行
func parseCommits(data string) []CommitVO {
	lines := strings.Split(strings.TrimSpace(data), "\n")
	commits := make([]CommitVO, 0, len(lines))
	for _, line := range lines {
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, "|||", 5)
		if len(parts) != 5 {
			continue
		}
		shortHash := parts[0]
		if len(shortHash) > 7 {
			shortHash = shortHash[:7]
		}
		formattedDate := parts[3]
		if t, err := time.Parse("2006-01-02 15:04:05 -0700", parts[3]); err == nil {
			formattedDate = t.In(time.Local).Format("2006-01-02 15:04")
		}
		commits = append(commits, CommitVO{
			Hash:      parts[0],
			ShortHash: shortHash,
			Author:    parts[1],
			Email:     parts[2],
			Date:      formattedDate,
			Message:   parts[4],
		})
	}
	return commits
}

func (h *CommitHandler) ListCommits(c echo.Context) error {
	var commits []CommitVO

	// 优先使用编译时嵌入的 commit 数据（Docker 生产环境）
	if trimmed := strings.TrimSpace(commitsRawData); len(trimmed) > 0 {
		commits = parseCommits(commitsRawData)
		h.log.Debug().Int("count", len(commits)).Msg("从嵌入数据加载 commit 记录")
	}

	// 嵌入数据为空则回退到 git log（开发环境）
	if len(commits) == 0 {
		cmd := exec.Command("git", "log", "--format=%H|||%an|||%ae|||%ad|||%s", "--date=iso", "-n", "50")
		output, err := cmd.Output()
		if err != nil {
			h.log.Warn().Err(err).Msg("执行 git log 失败且无嵌入数据")
			return FailRespWithMsg(c, InternalErr, "获取提交记录失败，请确保项目目录是 git 仓库")
		}
		commits = parseCommits(string(output))
		h.log.Debug().Int("count", len(commits)).Msg("从 git log 加载 commit 记录")
	}

	latestHash := ""
	if len(commits) > 0 {
		latestHash = commits[0].ShortHash
	}

	behindCount := 0
	currentCommit := h.cfg.CommitId
	if currentCommit != "" && currentCommit != "unknown" && latestHash != "" && !strings.HasPrefix(currentCommit, latestHash) {
		for i, c := range commits {
			if strings.HasPrefix(c.Hash, currentCommit) {
				behindCount = i
				break
			}
		}
	}

	return SuccessResp(c, CommitListVO{
		Commits:     commits,
		LatestHash:  latestHash,
		BehindCount: behindCount,
	})
}
