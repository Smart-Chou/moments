package util

import (
	"crypto/md5"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

const defaultGravatarSource = "https://gravatar.loli.net/avatar/"

// GetGravatarURL 根据邮箱生成 Gravatar 头像地址
// email: 邮箱地址
// size: 头像尺寸（像素）
// source: 自定义头像源，为空则使用默认源
func GetGravatarURL(email string, size int, source string) string {
	if email == "" {
		return ""
	}
	if size <= 0 {
		size = 64
	}
	if source == "" {
		source = defaultGravatarSource
	}
	// 确保 source 以 / 结尾
	if !strings.HasSuffix(source, "/") {
		source += "/"
	}
	email = strings.ToLower(strings.TrimSpace(email))
	hash := fmt.Sprintf("%x", md5.Sum([]byte(email)))
	return fmt.Sprintf("%s%s?s=%d&d=identicon&r=g", source, hash, size)
}

// CacheGravatar 下载并缓存 Gravatar 头像到本地
// 返回本地路径（如 /upload/gravatar/xxx.png），失败则返回空字符串
func CacheGravatar(email string, size int, source string, uploadDir string) string {
	if email == "" || uploadDir == "" {
		return ""
	}
	if size <= 0 {
		size = 64
	}
	if source == "" {
		source = defaultGravatarSource
	}
	if !strings.HasSuffix(source, "/") {
		source += "/"
	}

	email = strings.ToLower(strings.TrimSpace(email))
	hash := fmt.Sprintf("%x", md5.Sum([]byte(email)))
	filename := hash + ".png"
	cacheDir := filepath.Join(uploadDir, "gravatar")
	localPath := filepath.Join(cacheDir, filename)
	webPath := "/upload/gravatar/" + filename

	// 已缓存则直接返回
	if _, err := os.Stat(localPath); err == nil {
		return webPath
	}

	// 下载头像
	url := fmt.Sprintf("%s%s?s=%d&d=identicon&r=g", source, hash, size)
	resp, err := http.Get(url)
	if err != nil {
		return ""
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return ""
	}

	// 创建缓存目录
	if err := os.MkdirAll(cacheDir, 0755); err != nil {
		return ""
	}

	// 保存文件
	file, err := os.Create(localPath)
	if err != nil {
		return ""
	}
	defer file.Close()

	if _, err := io.Copy(file, resp.Body); err != nil {
		return ""
	}

	return webPath
}
