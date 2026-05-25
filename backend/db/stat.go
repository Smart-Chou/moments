package db

import (
	"time"
)

type Stat struct {
	Id        int32      `gorm:"column:id;primary_key;NOT NULL" json:"id,omitempty"`
	Date      string     `gorm:"column:date;NOT NULL;unique" json:"date,omitempty"`
	ViewCount int64      `gorm:"column:viewCount;default:0;NOT NULL" json:"viewCount,omitempty"`
	CreatedAt *time.Time `gorm:"column:createdAt;default:CURRENT_TIMESTAMP;NOT NULL" json:"createdAt,omitempty"`
	UpdatedAt *time.Time `gorm:"column:updatedAt;NOT NULL" json:"updatedAt,omitempty"`
}

func (s *Stat) TableName() string {
	return "Stat"
}
