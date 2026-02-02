package controller

import (
	"backend/logic"
	"backend/model"
	"backend/pkg/ecode"
	"backend/pkg/response"
	"fmt"

	"github.com/gin-gonic/gin"
)

func PostLikeHandler(c *gin.Context) {
	var req model.LikeReq
	err := c.ShouldBindJSON(&req)
	if err != nil {
		response.BadRequest(c)
		return
	}
	userID, ok := c.Get("userID")
	if !ok {
		response.Error(c, ecode.ErrUserNotLogin)
	}
	err = logic.PostLike(&req, userID.(int64))
	if err != nil {
		fmt.Println(err)
		response.Error(c, ecode.ErrBusy)
	}
	response.Success(c)
}
