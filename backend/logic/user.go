package logic

import (
	"backend/dao/mysql"
	"backend/model"
	"backend/pkg/jwt"
	"backend/pkg/snowflake"
	"crypto/md5"
	"encoding/hex"
)

const secret = "954"

func hashedpassword(password string) string {
	h := md5.New()
	h.Write([]byte(secret))
	return hex.EncodeToString(h.Sum([]byte(password)))
}

func Create(req *model.UserCreateReq) error {
	// 查重
	exist, err := mysql.IsUserExist(req.Username)
	if err != nil {
		return err
	}
	if exist {
		return err
	}
	// 生成ID
	userID := snowflake.GenID()
	user := &model.User{
		UserID:   userID,
		Username: req.Username,
		Password: hashedpassword(req.Password),
		Email:    req.Email,
	}
	// 进数据库
	err = mysql.CreateUser(user)
	if err != nil {
		return err
	}
	return nil
}

func Login(req *model.UserLoginReq) (t *model.TokenRes, err error) {
	u := &model.User{
		Username: req.Username,
		Password: hashedpassword(req.Password),
	}
	err = mysql.Login(u)
	if err != nil {
		return nil, err
	}
	// 登录成功,获取信息
	u, err = mysql.GetUserInfoByName(u)
	if err != nil {
		return nil, err
	}
	// 生成Token
	t, err = jwt.GenJwt(u.UserID)
	if err != nil {
		return nil, err
	}
	return t, nil
}
