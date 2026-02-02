package model

import (
	"time"
)

type Community struct {
	ID   int64  `gorm:"column:community_id" json:"id"`
	Name string `gorm:"column:community_name" json:"name"`
}
type CommunityDetail struct {
	ID           int64     `gorm:"column:community_id;primaryKey;autoIncrement" json:"id"`
	Name         string    `gorm:"column:community_name;type:varchar(100);not null" json:"name"`
	Introduction string    `gorm:"column:introduction;type:text;default:''" json:"introduction,omitempty"`
	CreateTime   time.Time `gorm:"column:create_time;autoCreateTime" json:"create_time"`
}
