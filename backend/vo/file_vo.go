package vo

import "time"

type FileInfoVO struct {
	Url          string     `json:"url"`
	Name         string     `json:"name"`
	OriginalName string     `json:"originalName,omitempty"`
	IsUsed       bool       `json:"isUsed"`
	IsS3       bool       `json:"isS3"`
	Uploader   string     `json:"uploader,omitempty"`
	RefType    string     `json:"refType,omitempty"`    // memo | page | project
	RefId      int32      `json:"refId,omitempty"`
	RefTitle   string     `json:"refTitle,omitempty"`
	RefContent string     `json:"refContent,omitempty"`
	RefSlug    string     `json:"refSlug,omitempty"`
	RefUrl     string     `json:"refUrl,omitempty"`
	CreatedAt  *time.Time `json:"createdAt,omitempty"`
}

type FileListResp struct {
	Files       []FileInfoVO `json:"files"`
	TotalFiles  int          `json:"totalFiles"`
	UsedFiles   int          `json:"usedFiles"`
	UnusedFiles int          `json:"unusedFiles"`
}

type DeleteFileReq struct {
	Url string `json:"url"`
}

type RecycleFileVO struct {
	Path       string     `json:"path"`                // removed 目录下的相对路径
	Name       string     `json:"name"`                // 文件名
	Size       int64      `json:"size"`                // 字节数
	ModTime    *time.Time `json:"modTime,omitempty"`   // 移入回收站的时间（文件修改时间）
	IsUsed     bool       `json:"isUsed"`              // 是否仍被数据库引用（ true 时建议优先恢复 ）
	RefType    string     `json:"refType,omitempty"`   // memo | page | project | friend
	RefId      int32      `json:"refId,omitempty"`
	RefTitle   string     `json:"refTitle,omitempty"`
	RefContent string     `json:"refContent,omitempty"`
	RefSlug    string     `json:"refSlug,omitempty"`
	RefUrl     string     `json:"refUrl,omitempty"`
	Uploader   string     `json:"uploader,omitempty"`
}

type RecycleListResp struct {
	Files []RecycleFileVO `json:"files"`
	Total int             `json:"total"`
}

type RecycleOperateReq struct {
	Paths []string `json:"paths"` // 要操作的文件相对路径；清空回收站时传空表示全部清空
}
