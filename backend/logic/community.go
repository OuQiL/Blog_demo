package logic

import "backend/dao/mysql"

func GetCommunityList() (data interface{}, err error) {
	return mysql.GetCommunityList()
}
func GetCommunityDetail(communityID int64) (data interface{}, err error) {
	return mysql.GetCommunityDetail(communityID)
}
