package controller

import (
	"backend/logic"
	"backend/pkg/ecode"
	"backend/pkg/response"
	"strconv"

	"github.com/gin-gonic/gin"
)

// 社区列表
func CommunityHandler(c *gin.Context) {
	data, err := logic.GetCommunityList()
	if err != nil {
		if err.Error() == ecode.GetMsg(ecode.ErrParam) {
			response.BadRequest(c)
			return
		}
		response.Error(c, ecode.ErrBusy)
		return
	}
	response.Success(c, data)
}

// 社区列表详情
func CommunityDetailHandler(c *gin.Context) {
	strCommunityID := c.Param("id")
	communityID, err := strconv.ParseInt(strCommunityID, 10, 64)
	if err != nil {
		response.BadRequest(c)
		return
	}
	//
	data, err := logic.GetCommunityDetail(communityID)
	if err != nil {
		if err.Error() == ecode.GetMsg(ecode.ErrIDInvalid) {
			response.Error(c, ecode.ErrIDInvalid)
			return
		}
		response.Error(c, ecode.ErrBusy)
		return
	}
	response.Success(c, data)
}
