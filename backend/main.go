package main

import (
	"backend/dao/mysql"
	"backend/dao/redis"
	"backend/logger"
	"backend/pkg/snowflake"
	"backend/router"
	"backend/settings"
	"fmt"
	"time"
)

func main() {

	// 加载配置
	if err := setting.Init(); err != nil {
		fmt.Printf("load config failed, err:%v\n", err)
		return
	}

	if err := logger.Init(setting.Conf.LogConfig, setting.Conf.Mode); err != nil {
		fmt.Printf("init logger failed, err:%v\n", err)
		return
	}

	if err := mysql.Init(setting.Conf.MySQLConfig); err != nil {
		fmt.Printf("init mysql failed, err:%v\n", err)
		return
	}
	defer mysql.Close() // 程序退出关闭数据库连接

	if err := redis.Init(setting.Conf.RedisConfig); err != nil {
		fmt.Printf("init redis failed, err:%v\n", err)
		return
	}
	defer redis.Close()

	if err := snowflake.Init(setting.Conf.StartTime, setting.Conf.MachineID); err != nil {
		fmt.Printf("init snowflake failed, err:%v\n", err)
		return
	}
	// 启动异步同步协程
	go func() {
		fmt.Println("consumer init success")
		ticker := time.NewTicker(5 * time.Second)
		for range ticker.C {
			redis.SyncLikesToDB(1000) // 每次同步1000条
		}
	}()
	// 注册路由
	r := router.SetupRouter()
	err := r.Run(fmt.Sprintf(":%d", setting.Conf.Port))
	if err != nil {
		fmt.Printf("run server failed, err:%v\n", err)
		return
	}

}
