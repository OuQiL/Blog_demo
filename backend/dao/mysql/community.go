package mysql

import (
	"backend/model"
	"backend/pkg/ecode"
)

func GetCommunityList() (data []*model.Community, err error) {
	// Implementation to fetch community list from MySQL database
	err = DB.Table("community").Find(&data).Error
	if err != nil {
		return
	}
	if data == nil {
		err = ecode.New(ecode.ErrParam)
	}
	return
}

func GetCommunityDetail(communityID int64) (data []*model.CommunityDetail, err error) {
	// Implementation to fetch community detail by ID from MySQL database
	err = DB.Table("community").Where("community_id = ?", communityID).Find(&data).Error
	if err != nil {
		return
	}
	if len(data) == 0 {
		err = ecode.New(ecode.ErrIDInvalid)
	}
	return
}
