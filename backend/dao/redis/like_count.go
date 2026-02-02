package redis

import "fmt"

func GetLikeCount(postID int64) (int64, error) {
	countKey := fmt.Sprintf(likeCountKey, postID)
	count, err := rdb.Get(countKey).Int64()
	if err != nil {
		if err == Nil {
			return 0, nil // 没有记录
		}
		return 0, err
	}
	return count, nil
}
