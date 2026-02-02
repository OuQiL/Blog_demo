package mysql

import (
	"backend/model"
	"backend/pkg/ecode"
)

func CreatePost(post *model.Post) error {
	result := DB.Table("post").Create(post)
	return result.Error
}
func GetPostByID(postID int64) (*model.PostRes, error) {
	var post model.Post
	result := DB.Table("post").Where("post_id = ?", postID).First(&post)
	if result.Error != nil {
		return nil, result.Error
	}
	if post.Status != 1 {
		return nil, ecode.New(ecode.ErrPostNotFound)
	}
	var author model.UserShowRes
	result = DB.Table("users").Where("user_id = ?", post.AuthorID).First(&author)
	if result.Error != nil {
		return nil, result.Error
	}
	return &model.PostRes{
		UserShowRes: &author,
		Post:        &post,
	}, nil
}

func GetPostList(offset, limit int) ([]*model.PostRes, error) {
	var posts []*model.PostRes
	var postIDs []int64
	result := DB.Table("post").
		Order("create_time DESC"). // 时间倒序
		Offset(offset).
		Limit(limit).
		Pluck("post_id", &postIDs)
	if result.Error != nil {
		return nil, result.Error
	}

	for _, id := range postIDs {
		post, err := GetPostByID(id)
		if err != nil {
			continue // 跳过此贴
		}
		posts = append(posts, post)
	}

	return posts, nil
}

func PostReview() {
	DB.Table("post").
		Model(&model.Post{}).
		Where("status = ?", 2).
		Update("status", 1)
}
