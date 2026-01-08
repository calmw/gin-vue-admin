package service

import (
	"context"
	"github.com/flipped-aurora/gin-vue-admin/server/global"
	"github.com/flipped-aurora/gin-vue-admin/server/plugin/announcement/model"
	"github.com/flipped-aurora/gin-vue-admin/server/plugin/announcement/model/request"
)

var Ann = new(ann)

type ann struct{}

// CreateAnn 创建Ann记录
// Author [yourname](https://github.com/yourname)
func (s *ann) CreateAnn(ctx context.Context, ann *model.Ann) (err error) {
	err = global.GVA_DB.Create(ann).Error
	return err
}

// DeleteAnn 删除Ann记录
// Author [yourname](https://github.com/yourname)
func (s *ann) DeleteAnn(ctx context.Context, ID string) (err error) {
	err = global.GVA_DB.Delete(&model.Ann{}, "id = ?", ID).Error
	return err
}

// DeleteAnnByIds 批量删除Ann记录
// Author [yourname](https://github.com/yourname)
func (s *ann) DeleteAnnByIds(ctx context.Context, IDs []string) (err error) {
	err = global.GVA_DB.Delete(&[]model.Ann{}, "id in ?", IDs).Error
	return err
}

// UpdateAnn 更新Ann记录
// Author [yourname](https://github.com/yourname)
func (s *ann) UpdateAnn(ctx context.Context, ann model.Ann) (err error) {
	err = global.GVA_DB.Model(&model.Ann{}).Where("id = ?", ann.ID).Updates(&ann).Error
	return err
}

// GetAnn 根据ID获取Ann记录
// Author [yourname](https://github.com/yourname)
func (s *ann) GetAnn(ctx context.Context, ID string) (ann model.Ann, err error) {
	err = global.GVA_DB.Where("id = ?", ID).First(&ann).Error
	return
}

// GetAnnInfoList 分页获取Ann记录
// Author [yourname](https://github.com/yourname)
func (s *ann) GetAnnInfoList(ctx context.Context, info request.AnnSearch) (list []model.Ann, total int64, err error) {
	limit := info.PageSize
	offset := info.PageSize * (info.Page - 1)
	// 创建db
	db := global.GVA_DB.Model(&model.Ann{})
	var anns []model.Ann
	// 如果有条件搜索 下方会自动创建搜索语句
	if len(info.CreatedAtRange) == 2 {
		db = db.Where("created_at BETWEEN ? AND ?", info.CreatedAtRange[0], info.CreatedAtRange[1])
	}

	err = db.Count(&total).Error
	if err != nil {
		return
	}

	if limit != 0 {
		db = db.Limit(limit).Offset(offset)
	}
	err = db.Find(&anns).Error
	return anns, total, err
}

func (s *ann) GetAnnPublic(ctx context.Context) {

}
