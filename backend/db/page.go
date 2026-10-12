package db

import (
	"time"
)

type Page struct {
	Id            int32      `gorm:"column:id;primary_key;NOT NULL" json:"id,omitempty"`
	Slug          string     `gorm:"column:slug;NOT NULL;unique" json:"slug,omitempty"`
	Title         string     `gorm:"column:title;NOT NULL" json:"title,omitempty"`
	Content       string     `gorm:"column:content;type:text" json:"content,omitempty"`
	CoverUrl      string     `gorm:"column:coverUrl" json:"coverUrl,omitempty"`
	Description   string     `gorm:"column:description" json:"description,omitempty"`
	Status        int32      `gorm:"column:status;default:1;NOT NULL" json:"status,omitempty"`
	SortOrder     int32      `gorm:"column:sortOrder;default:0;NOT NULL" json:"sortOrder,omitempty"`
	EnableComment bool       `gorm:"column:enableComment;default:false;NOT NULL" json:"enableComment,omitempty"`
	Template      string     `gorm:"column:template;default:'';NOT NULL" json:"template,omitempty"`
	Ext           string     `gorm:"column:ext;type:text" json:"ext,omitempty"`
	CreatedAt     *time.Time `gorm:"column:createdAt;default:CURRENT_TIMESTAMP;NOT NULL" json:"createdAt,omitempty"`
	UpdatedAt     *time.Time `gorm:"column:updatedAt;NOT NULL" json:"updatedAt,omitempty"`
}

func (p *Page) TableName() string {
	return "Page"
}
