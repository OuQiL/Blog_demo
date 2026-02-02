package model

import "time"

type Post struct {
	ID          int64     `gorm:"column:post_id;primaryKey;autoIncrement" json:"id,string"`
	AuthorID    int64     `gorm:"column:author_id;not null;index" json:"author_id"`
	CommunityID int64     `gorm:"column:community_id;not null;index" json:"community_id"`
	Status      int32     `gorm:"column:status;type:tinyint;default:1" json:"status"` // 1-正常，0-删除，2-审核中
	Title       string    `gorm:"column:title;type:varchar(200);not null" json:"title"`
	Content     string    `gorm:"column:content;type:text;not null" json:"content"`
	CreateTime  time.Time `gorm:"column:create_time;default:CURRENT_TIMESTAMP" json:"create_time"`
	UpdateTime  time.Time `gorm:"column:update_time;default:CURRENT_TIMESTAMP" json:"update_time,omitempty"`
}

type CreatePostReq struct {
	CommunityID int64  `json:"community_id"`
	Title       string `json:"title"`
	Content     string `json:"content"`
}

type PostRes struct {
	*UserShowRes
	*Post
}
