package controller

import (
	"backend/logic"
	"backend/model"
	"backend/pkg/ecode"
	"backend/pkg/response"
	"strconv"

	"github.com/gin-gonic/gin"
)

// CreatePostHandler 创建帖子
func CreatePostHandler(c *gin.Context) {
	var p model.CreatePostReq
	err := c.ShouldBindJSON(&p)
	if err != nil {
		response.BadRequest(c)
		return
	}

	ID, ok := c.Get("userID")
	if !ok {
		response.Error(c, ecode.ErrTokenInvalid)
	}
	err = logic.CreatePost(&p, ID.(int64))
	if err != nil {
		response.Error(c, ecode.ErrBusy)
		return
	}
	response.Success(c, nil)
}

// GetPostDetailHandler 获取帖子详情
func GetPostDetailHandler(c *gin.Context) {
	strPostID := c.Param("id")
	postID, err := strconv.ParseInt(strPostID, 10, 64)
	if err != nil {
		response.BadRequest(c)
		return
	}
	data, err := logic.GetPostDetail(postID)
	if err != nil {
		if err.Error() == "record not found" {
			response.Error(c, ecode.ErrPostNotFound)
		}
		response.Error(c, ecode.ErrBusy)
		return
	}
	response.Success(c, data)
}

// GetPostListHandler 获取帖子列表
func GetPostListHandler(c *gin.Context) {
	pagestr := c.Query("page")
	limitstr := c.Query("limit")
	page, err := strconv.ParseInt(pagestr, 10, 32)
	if err != nil {
		page = 1
	}
	limit, err := strconv.ParseInt(limitstr, 10, 32)
	if err != nil || limit <= 0 {
		limit = 3
	}
	offset := (page - 1) * limit
	data, err := logic.GetPostList(int(offset), int(limit))
	if err != nil {
		response.Error(c, ecode.ErrBusy)
		return
	}
	response.Success(c, data)
}

// 帖子审核
func PostReviewHandler(c *gin.Context) {
	// status全部改为1(正常)
	logic.PostReview()
	response.Success(c)
}
