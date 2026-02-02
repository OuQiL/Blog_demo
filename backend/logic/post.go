package logic

import (
	"backend/dao/mysql"
	"backend/model"
	"backend/pkg/snowflake"
)

func CreatePost(p *model.CreatePostReq, userID int64) error {
	newid := snowflake.GenID()
	var post *model.Post
	post = &model.Post{
		ID:          newid,
		AuthorID:    userID,
		CommunityID: p.CommunityID,
		Status:      2, // 默认审核中
		Title:       p.Title,
		Content:     p.Content,
	}
	err := mysql.CreatePost(post)
	return err
}

func GetPostDetail(postID int64) (any, error) {
	data, err := mysql.GetPostByID(postID)
	return data, err
}

func GetPostList(offset, limit int) (any, error) {
	data, err := mysql.GetPostList(offset, limit)
	if err != nil {
		return nil, err
	}
	return data, nil
}

func PostReview() {
	mysql.PostReview()
}
