package isql

import (
	"github.com/eryajf/go-ldap-admin/model"
	"github.com/eryajf/go-ldap-admin/model/request"
	"github.com/eryajf/go-ldap-admin/public/common"
)

// MyItemService 我的项目服务
type MyItemService struct{}

// List 获取我的项目列表
func (s MyItemService) List(req *request.MyItemListReq) ([]*model.MyItem, error) {
	var list []*model.MyItem
	db := common.DB.Model(&model.MyItem{})

	// 添加查询条件
	if req.UserId > 0 {
		db = db.Where("user_id = ?", req.UserId)
	}
	if req.ItemId > 0 {
		db = db.Where("item_id = ?", req.ItemId)
	}
	// 按排序字段降序排列
	// db = db.Order("sort DESC")
	err := db.Find(&list).Error
	return list, err
}

// Create 创建我的项目
func (s MyItemService) Create(myItem *model.MyItem) error {
	return common.DB.Create(myItem).Error
}

// Update 更新我的项目
func (s MyItemService) Update(id uint, data map[string]interface{}) error {
	return common.DB.Model(&model.MyItem{}).Where("id = ?", id).Updates(data).Error
}

// Delete 删除我的项目
func (s MyItemService) Delete(itemID, userID uint) error {
	return common.DB.Where("item_id = ? AND user_id = ?", itemID, userID).Delete(&model.MyItem{}).Error
}

// GetByID 根据ID获取我的项目
func (s MyItemService) GetByID(id uint) (*model.MyItem, error) {
	myItem := new(model.MyItem)
	err := common.DB.Where("id = ?", id).First(myItem).Error
	return myItem, err
}

// GetByUserAndItem 根据用户ID和项目ID获取我的项目
func (s MyItemService) GetByUserAndItem(userID, itemID uint64) (*model.MyItem, error) {
	myItem := new(model.MyItem)
	err := common.DB.Where("user_id = ? AND item_id = ?", userID, itemID).First(myItem).Error
	return myItem, err
}
