package db

import (
	"time"
)

type Log struct {
	Id          int32      `gorm:"column:id;primary_key;NOT NULL" json:"id,omitempty"`
	UserId      int32      `gorm:"column:userId" json:"userId,omitempty"`
	Username    string     `gorm:"column:username;NOT NULL" json:"username,omitempty"`
	Ip          string     `gorm:"column:ip" json:"ip,omitempty"`
	UserAgent   string     `gorm:"column:userAgent" json:"userAgent,omitempty"`
	Status      string     `gorm:"column:status;NOT NULL;default:'success'" json:"status,omitempty"`
	Action      string     `gorm:"column:action" json:"action,omitempty"`
	Module      string     `gorm:"column:module" json:"module,omitempty"`
	Description string     `gorm:"column:description" json:"description,omitempty"`
	CreatedAt   *time.Time `gorm:"column:createdAt;default:CURRENT_TIMESTAMP;NOT NULL" json:"createdAt,omitempty"`
	AvatarUrl   string     `gorm:"column:avatarUrl" json:"avatarUrl,omitempty"`
}

func (l *Log) TableName() string {
	return "Log"
}
