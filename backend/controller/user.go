package controller

import (
	"backend/dao/mysql"
	"backend/logic"
	"backend/model"
	"backend/pkg/ecode"
	"backend/pkg/response"
	"errors"
	"fmt"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func UserRegisterHandler(c *gin.Context) {
	// 参数校验
	var req model.UserCreateReq
	err := c.ShouldBindJSON(&req)
	if err != nil {
		zap.L().Error("Sign up with invalid param", zap.Error(err))
		response.BadRequest(c)
		return
	}

	// 业务处理
	err = logic.Create(&req)
	if err != nil {
		fmt.Println(err)
		if errors.Is(err, mysql.EUserExists) {
			response.Error(c, ecode.ErrUserExists)
			return
		} else {
			response.Error(c, ecode.ErrRegisterFailed)
		}
		return
	}
	// 返回响应
	response.Success(c)

}

func UserLoginHandler(c *gin.Context) {
	// 参数校验
	var req model.UserLoginReq
	err := c.ShouldBindJSON(&req)
	if err != nil {
		zap.L().Error("Login with invalid param", zap.Error(err))
		response.BadRequest(c)
		return
	}

	// 业务处理
	token, err := logic.Login(&req)
	if err != nil {
		fmt.Println(err)
		if errors.Is(err, mysql.EUserNotExists) {
			response.Error(c, ecode.ErrUserNotExists)
			return
		} else if errors.Is(err, mysql.EPasswordIncorrect) {
			response.Error(c, ecode.ErrPassword)
			return
		} else {
			response.Error(c, ecode.ErrLoginFailed)
		}
		return
	}
	fmt.Println(token)
	// 返回响应
	response.Success(c, token)

}
