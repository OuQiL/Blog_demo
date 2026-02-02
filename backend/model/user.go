package model

import (
	"time"
)

type User struct {
	UserID     int64     `gorm:"column:user_id;unique;not null" json:"user_id"`                   // 对应SQL中的 user_id 字段
	Username   string    `gorm:"type:varchar(64);unique;not null" json:"username"`                // 用户名，varchar(64)，唯一
	Password   string    `gorm:"type:varchar(64);not null" json:"-"`                              // 密码，varchar(64)
	Email      string    `gorm:"type:varchar(64)" json:"email"`                                   // 邮箱，varchar(64)，可为空
	Gender     int8      `gorm:"type:tinyint;default:0;not null" json:"gender"`                   // 性别，tinyint，默认0
	CreateTime time.Time `gorm:"column:create_time;default:CURRENT_TIMESTAMP" json:"create_time"` // 创建时间
	UpdateTime time.Time `gorm:"column:update_time;default:CURRENT_TIMESTAMP" json:"update_time"` // 更新时间
}

type UserCreateReq struct {
	Username   string `json:"username" binding:"required,min=3,max=14"`
	Password   string `json:"password" binding:"required,min=6,max=64"`
	RePassword string `json:"re_password" binding:"required,min=6,max=64,eqfield=Password"`
	Email      string `json:"email" binding:"required"`
}

type UserLoginReq struct {
	Username string `json:"username" binding:"required,min=3,max=14"`
	Password string `json:"password" binding:"required,min=6,max=64"`
}

type UserShowRes struct {
	Username string `json:"username"`
	UserID   int64  `json:"user_id,string"`
}
