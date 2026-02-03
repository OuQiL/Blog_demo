package redis

import (
	"backend/dao/mysql"
	"backend/pkg/ecode"
	"encoding/json"
	"fmt"
	"strconv"
	"time"
)

func Like(postID, userID int64) error {
	// 防刷
	isLimit, err := isUserLimit(userID)
	if err != nil || isLimit {
		return ecode.New(ecode.ErrBusy)
	}
	// 检查是否已点赞
	isLiked, err := isLiked(postID, userID)
	if err != nil {
		return err
	}
	if isLiked {
		// 取消点赞
		fmt.Println("cancelLike")
		return cancelLike(postID, userID)
	}
	// 点赞
	fmt.Println("addLike")
	return addLike(postID, userID)

}

// 用户是否被限流
func isUserLimit(userID int64) (bool, error) {
	limitKey := fmt.Sprintf("rate:limit:like:%d", userID)
	current, err := rdb.Get(limitKey).Int64()
	if err != nil && err != Nil {
		return true, err
	}
	// 每分钟60次max
	if current >= 60 {
		return true, nil
	}
	rdb.Incr(limitKey) // current自增1
	if current == 0 {
		rdb.Expire(limitKey, time.Minute) // 设一分钟生存时间
	}

	return false, nil
}

// 是否被点赞
func isLiked(postID, userID int64) (bool, error) {
	// 先查缓存
	userKey := fmt.Sprintf(userLikeKey, userID, postID)
	val, err := rdb.Get(userKey).Result()
	if err == nil {
		if val == "0" {
			return false, nil
		} else {
			return true, nil
		}
	}
	// 找不到再查Hash
	statusKey := fmt.Sprintf(likeStatusKey, postID)
	val, err = rdb.HGet(statusKey, strconv.FormatInt(userID, 10)).Result()
	if err != nil {
		// if err == Nil {
		// 	return false, nil // 未找到记录，表示未点赞
		// }
		return false, err
	}
	// 还找不到查数据库 TODO
	bloomKey := fmt.Sprintf(bloomFilterKey, userID)
	offset1 := postID % 11451400
	offset2 := postID % 19198100
	v1, _ := rdb.GetBit(bloomKey, offset1).Result()
	v2, _ := rdb.GetBit(bloomKey, offset2).Result()
	if v1 != 1 || v2 != 1 {
		return false, ecode.New(ecode.ErrBusy)
	}

	// 查完放缓存
	if val != "0" {
		rdb.Set(userKey, "1", 1*time.Hour)
		return true, nil
	}
	return false, nil
}

// 取消点赞操作
func cancelLike(postID, userID int64) error {
	tx := rdb.TxPipeline()
	// 更新点赞状态
	statusKey := fmt.Sprintf(likeStatusKey, postID)
	tx.HSet(statusKey, strconv.FormatInt(userID, 10), "0")
	// 减少点赞计数
	countKey := fmt.Sprintf(likeCountKey, postID)
	tx.Decr(countKey)
	// 删除点赞记录
	userKey := fmt.Sprintf(userLikeKey, userID, postID)
	tx.Del(userKey)
	// 将取消操作放入异步队列
	cancelData := map[string]any{
		"post_id":   postID,
		"user_id":   userID,
		"status":    0,
		"timestamp": time.Now().Unix(),
		"operation": "cancel",
	}
	data, _ := json.Marshal(cancelData) // 传json格式能在cli直接看
	tx.LPush(likeQueueKey, data)
	// 执行tx
	_, err := tx.Exec()
	if err != nil {
		return fmt.Errorf("cancel like transaction failed: %v", err)
	}
	return nil

}

// 完成点赞操作
func addLike(postID, userID int64) error {
	tx := rdb.TxPipeline()
	// 设置点赞状态
	statusKey := fmt.Sprintf(likeStatusKey, postID)
	tx.HSet(statusKey, strconv.FormatInt(userID, 10), "1")
	tx.Expire(statusKey, 24*time.Hour) // 设置24小时过期
	// 增加点赞计数
	countKey := fmt.Sprintf(likeCountKey, postID)
	tx.Incr(countKey)
	tx.Expire(countKey, 24*time.Hour)
	// 设置点赞记录,可快速查询
	userKey := fmt.Sprintf(userLikeKey, userID, postID)
	tx.Set(userKey, "1", 24*time.Hour)
	// 将点赞操作放入异步队列
	likeData := map[string]any{
		"post_id":   postID,
		"user_id":   userID,
		"status":    1,
		"timestamp": time.Now().Unix(),
		"operation": "like",
	}
	data, _ := json.Marshal(likeData)
	tx.LPush(likeQueueKey, data) // redis list实现的简单消息队列
	// 设置布隆过滤器
	bloomKey := fmt.Sprintf(bloomFilterKey, userID)
	offset1 := postID % 114514
	offset2 := postID % 1919810
	tx.SetBit(bloomKey, offset1, 1)
	tx.SetBit(bloomKey, offset2, 1)
	// 执行tx
	_, err := tx.Exec()
	if err != nil {
		return fmt.Errorf("add like transaction failed: %v", err)
	}
	return nil
}

// 同步数据库
func SyncLikesToDB(batchSize int) error {
	for i := 0; i < batchSize; i++ {
		data, err := rdb.RPop(likeQueueKey).Bytes()
		if err != nil {
			if err == Nil {
				break // 队列为空
			}
			return err
		}
		fmt.Println("query not nil") //delete
		var likeData map[string]any
		if err := json.Unmarshal(data, &likeData); err != nil {
			continue // 跳过错误数据
		}
		err = mysql.CreateLikeRecords(likeData)
		if err != nil {
			fmt.Println(err)
			return nil
		}
	}

	return nil
}
