package mysql

import (
	"backend/model"
	"errors"
)

var (
	EUserNotExists     = errors.New("用户不存在")
	EUserExists        = errors.New("用户名已存在")
	EPasswordIncorrect = errors.New("密码错误")
)

func IsUserExist(username string) (bool, error) {
	var count int
	err := DB.Model(&model.User{}).Where("username=?", username).Count(&count).Error
	if err != nil {
		return false, err
	}
	if count == 0 {
		return false, nil
	}
	return true, EUserExists
}
func CreateUser(u *model.User) error {
	// 用户信息进数据库
	err := DB.Create(u).Error
	if err != nil {
		return err
	}
	return nil
}

func Login(u *model.User) error {
	var user model.User
	err := DB.Where("username=?", u.Username).First(&user).Error
	if err != nil {
		// 检查是否是"记录不存在"的错误
		if err.Error() == "record not found" {
			return EUserNotExists
		}
		return err
	}
	if user.Password != u.Password {
		return EPasswordIncorrect
	}
	return nil
}
func GetUserInfoByName(u *model.User) (*model.User, error) {
	var user model.User
	err := DB.Where("username=?", u.Username).First(&user).Error
	if err != nil {
		// 检查是否是"记录不存在"的错误
		if err.Error() == "record not found" {
			return nil, EUserNotExists
		}
		return nil, err
	}
	return &user, nil
}
