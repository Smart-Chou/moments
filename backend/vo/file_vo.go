package vo

type FileInfoVO struct {
	Url    string `json:"url"`
	Name   string `json:"name"`
	IsUsed bool   `json:"isUsed"`
	IsS3   bool   `json:"isS3"`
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
