package db

import (
	"time"
)

type Comment struct {
	Id         int32  `gorm:"column:id;primary_key;NOT NULL" json:"id,omitempty"`
	Content    string `gorm:"column:content" json:"content,omitempty"`
	ReplyTo    string `gorm:"column:replyTo" json:"replyTo,omitempty"`
	ReplyEmail string `gorm:"column:replyEmail" json:"replyEmail,omitempty"`
	Username   string `gorm:"column:username" json:"username,omitempty"`
	Email      string `gorm:"column:email" json:"email,omitempty"`
	Website    string `gorm:"column:website" json:"website,omitempty"`

	CreatedAt *time.Time `gorm:"column:createdAt;default:CURRENT_TIMESTAMP;NOT NULL" json:"createdAt,omitempty"`
	UpdatedAt *time.Time `gorm:"column:updatedAt;NOT NULL" json:"updatedAt,omitempty"`
	MemoId    int32      `gorm:"column:memoId;default:0;NOT NULL" json:"memoId,omitempty"`
	PageId    int32      `gorm:"column:pageId;default:0;NOT NULL" json:"pageId,omitempty"`
	GuestID   string     `gorm:"column:guestId" json:"guestId,omitempty"`
	Author    string     `gorm:"column:author" json:"author,omitempty"`
	Featured  bool       `gorm:"column:featured;default:false;NOT NULL" json:"featured,omitempty"`
	Memo      *Memo      `json:"memo,omitempty"`
	
	// 非数据库字段，用于返回评论者头像
	AvatarUrl string `gorm:"-" json:"avatarUrl,omitempty"`
}

func (c *Comment) TableName() string {
	return "Comment"
}
