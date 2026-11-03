package db

import "time"

// UploadFile 记录上传文件名与用户上传时的原始文件名的映射，
// 用于文件管理页面展示真实的文件名称（本地上传按 sha256 重命名，S3 按 uuid 命名）
type UploadFile struct {
	Name         string     `gorm:"column:name;primary_key;NOT NULL" json:"name,omitempty"` // 存储名：本地为文件名，S3 为 object key
	OriginalName string     `gorm:"column:originalName" json:"originalName,omitempty"`      // 上传时的原始文件名
	Size         int64      `gorm:"column:size;default:0" json:"size,omitempty"`            // 文件大小（字节）
	CreatedAt    *time.Time `gorm:"column:createdAt;default:CURRENT_TIMESTAMP;NOT NULL" json:"createdAt,omitempty"`
}

func (u *UploadFile) TableName() string {
	return "UploadFile"
}
