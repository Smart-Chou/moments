package fs_util

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

func Exists(path string) bool {
	_, err := os.Stat(path)
	if err != nil {
		return os.IsExist(err)
	}

	return true
}

func Sha256(reader io.Reader) (string, error) {
	hash := sha256.New()
	if _, err := io.Copy(hash, reader); err != nil {
		return "", err
	}

	return hex.EncodeToString(hash.Sum(nil)), nil
}

func Sha256Bytes(data []byte) string {
	hash := sha256.Sum256(data)
	return hex.EncodeToString(hash[:])
}

func GetFileList(dir string) ([]string, error) {
	var fileList []string

	// 递归遍历目录，返回相对 dir 的文件路径（统一使用 / 分隔）。
	// 跳过 removed（待清理文件）、gravatar（头像缓存）等系统子目录
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if path != dir {
				switch d.Name() {
				case "removed", "gravatar":
					return filepath.SkipDir
				}
			}
			return nil
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		fileList = append(fileList, filepath.ToSlash(rel))
		return nil
	})
	if err != nil {
		return nil, err
	}

	return fileList, nil
}
