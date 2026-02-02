package logic

import (
	"backend/dao/redis"
	"backend/model"
)

func PostLike(req *model.LikeReq, userID int64) error {
	err := redis.Like(req.PostID, userID)
	if err != nil {
		return err
	}
	return nil
}
