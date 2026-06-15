package handler

import (
	"os/exec"
	"strings"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/samber/do/v2"
)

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

func (h *CommitHandler) ListCommits(c echo.Context) error {
	// 获取最近 50 条 commit
	cmd := exec.Command("git", "log", "--format=%H|||%an|||%ae|||%ad|||%s", "--date=iso", "-n", "50")
	output, err := cmd.Output()
	if err != nil {
		h.log.Warn().Err(err).Msg("执行 git log 失败")
		return FailRespWithMsg(c, InternalErr, "获取提交记录失败，请确保项目目录是 git 仓库")
	}

	lines := strings.Split(strings.TrimSpace(string(output)), "\n")
	commits := make([]CommitVO, 0, len(lines))
	var latestHash string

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
		if latestHash == "" {
			latestHash = shortHash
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

	// 计算当前版本落后多少条 commit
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
