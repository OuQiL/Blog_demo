package ecode

import "errors"

// 成功码
const Success = 0

// 通用错误码 (1xxx)
const (
	ErrBusy           = 1000 // 系统繁忙
	ErrParam          = 1001 // 参数错误
	ErrUnauthorized   = 1002 // 未授权
	ErrForbidden      = 1003 // 禁止访问
	ErrNotFound       = 1004 // 资源不存在
	ErrMethodNotAllow = 1005 // 方法不允许
	ErrTooManyRequest = 1006 // 请求过于频繁
)

// 业务错误码 (2xxx)
const (
	ErrUserExists      = 2001 // 用户已存在
	ErrUserNotExists   = 2002 // 用户不存在
	ErrPassword        = 2003 // 密码错误
	ErrEmailFormat     = 2004 // 邮箱格式错误
	ErrPhoneFormat     = 2005 // 手机格式错误
	ErrCaptcha         = 2006 // 验证码错误
	ErrTokenExpired    = 2007 // Token过期
	ErrTokenInvalid    = 2008 // Token无效
	ErrAccountDisabled = 2009 // 账号已禁用
	ErrLoginFailed     = 2010 // 登录失败
	ErrRegisterFailed  = 2011 // 注册失败
	ErrOldPassword     = 2012 // 旧密码错误
	ErrWeakPassword    = 2013 // 密码强度不足
	ErrNicknameExists  = 2014 // 昵称已存在
	ErrEmailExists     = 2015 // 邮箱已存在
	ErrPhoneExists     = 2016 // 手机号已存在
	ErrUserNotLogin    = 2017 // 用户未登录
	ErrIDInvalid       = 2018 // 无效的ID
	ErrPostNotFound    = 2019 // 帖子不存在
)

// 系统错误码 (5xxx)
const (
	ErrSystem     = 5000 // 系统错误
	ErrDatabase   = 5001 // 数据库错误
	ErrCache      = 5002 // 缓存错误
	ErrFileSystem = 5003 // 文件系统错误
	ErrNetwork    = 5004 // 网络错误
	ErrThirdParty = 5005 // 第三方服务错误
	ErrConfig     = 5006 // 配置错误
	ErrUnknown    = 5999 // 未知错误
)

// 错误码映射表
var codeMsg = map[int]string{
	Success:         "成功",
	ErrBusy:         "系统繁忙，请稍后重试",
	ErrParam:        "参数错误",
	ErrUnauthorized: "未授权",
	ErrForbidden:    "禁止访问",
	ErrNotFound:     "资源不存在",

	// 业务错误
	ErrUserExists:      "用户已存在",
	ErrUserNotExists:   "用户不存在",
	ErrPassword:        "密码错误",
	ErrEmailFormat:     "邮箱格式错误",
	ErrCaptcha:         "验证码错误",
	ErrTokenExpired:    "Token已过期",
	ErrTokenInvalid:    "Token无效",
	ErrAccountDisabled: "账号已禁用",
	ErrLoginFailed:     "登录失败",
	ErrRegisterFailed:  "注册失败",
	ErrOldPassword:     "旧密码错误",
	ErrWeakPassword:    "密码强度不足，请使用字母+数字组合，长度8-20位",
	ErrNicknameExists:  "昵称已存在",
	ErrEmailExists:     "邮箱已存在",
	ErrUserNotLogin:    "用户未登录",
	ErrIDInvalid:       "无效的ID",
	ErrPostNotFound:    "帖子不存在",

	// 系统错误
	ErrSystem:     "系统错误，请稍后重试",
	ErrDatabase:   "数据库错误",
	ErrCache:      "缓存错误",
	ErrFileSystem: "文件系统错误",
}

// GetMsg 获取错误码对应的消息
func GetMsg(code int) string {
	if msg, ok := codeMsg[code]; ok {
		return msg
	}
	return codeMsg[ErrUnknown]
}

// New 创建一个错误对象
func New(code int) error {
	return errors.New(codeMsg[code])
}
