package vo

import "time"

type FileInfoVO struct {
	Url        string     `json:"url"`
	Name       string     `json:"name"`
	IsUsed     bool       `json:"isUsed"`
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
