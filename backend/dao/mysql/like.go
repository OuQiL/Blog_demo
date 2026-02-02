package mysql

import (
	"fmt"
)

func CreateLikeRecords(like map[string]interface{}) error {
	userID := int64(like["user_id"].(float64))
	postID := int64(like["post_id"].(float64))
	status := int8(like["status"].(float64))
	err := DB.Exec(`
    INSERT INTO likes (user_id, post_id, status, update_time) 
    VALUES (?, ?, ?, NOW())
    ON DUPLICATE KEY UPDATE status = ?, update_time = NOW()`,
		userID, postID, status, status).Error
	if err == nil {
		fmt.Println("成功同步点赞数据到数据库")
		return err
	}
	fmt.Println("同步数据库失败")
	return err
}
