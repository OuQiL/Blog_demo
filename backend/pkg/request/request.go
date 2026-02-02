package request

import (
	"backend/pkg/ecode"
	"errors"
	"github.com/gin-gonic/gin"
)

func GetUserID(c *gin.Context) (int64, error) {
	uid, ok := c.Get("userID")
	if !ok {
		err := errors.New(ecode.GetMsg(ecode.ErrUserNotLogin))
		return 0, err
	}
	userID := uid.(int64)
	return userID, nil
}
