package db

import (
	"time"
)

type Project struct {
	Id          int32      `gorm:"column:id;primary_key;NOT NULL" json:"id,omitempty"`
	Name        string     `gorm:"column:name;NOT NULL" json:"name,omitempty"`
	Url         string     `gorm:"column:url" json:"url,omitempty"`
	CoverUrl    string     `gorm:"column:coverUrl" json:"coverUrl,omitempty"`
	Description string     `gorm:"column:description" json:"description,omitempty"`
	SortOrder   int32      `gorm:"column:sortOrder;default:0" json:"sortOrder,omitempty"`
	CreatedAt   *time.Time `gorm:"column:createdAt;default:CURRENT_TIMESTAMP;NOT NULL" json:"createdAt,omitempty"`
	UpdatedAt   *time.Time `gorm:"column:updatedAt;NOT NULL" json:"updatedAt,omitempty"`
}

func (n *Project) TableName() string {
	return "Project"
}
