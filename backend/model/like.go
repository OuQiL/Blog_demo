package model

import "time"

type Like struct {
	PostID     int64     `gorm:"column:post_id;not null;index:idx_post_id;comment:帖子ID"`
	UserID     int64     `gorm:"column:user_id;not null;index:idx_user_id;comment:用户ID"`
	Status     int8      `gorm:"column:status;not null;default:1;comment:点赞状态:1-点赞,0-取消"`
	CreateTime time.Time `gorm:"column:create_time;default:CURRENT_TIMESTAMP;comment:创建时间"`
	UpdateTime time.Time `gorm:"column:update_time;default:CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP;comment:更新时间"`
}
type LikeReq struct {
	PostID int64 `json:"post_id"`
}
