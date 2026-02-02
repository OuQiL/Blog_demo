package mysql

import (
	"backend/settings"
	"fmt"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/jinzhu/gorm"
)

var DB *gorm.DB

func Init(cfg *setting.MySQLConfig) (err error) {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=true&loc=Local",
		cfg.User, cfg.Password, cfg.Host, cfg.Port, cfg.DB)
	db, err := gorm.Open("mysql", dsn)
	if err != nil {
		return
	}
	// 设置连接池参数
	sqlDB := db.DB()
	sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)    // 最大打开连接数
	sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)    // 最大空闲连接数
	sqlDB.SetConnMaxLifetime(time.Second * 30) // 连接最大存活时间（可配置化）
	DB = db
	return
}

// Close 关闭MySQL连接
func Close() {
	_ = DB.Close()
}
