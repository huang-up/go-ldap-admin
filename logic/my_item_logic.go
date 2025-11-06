package logic

import (
	"fmt"

	"github.com/eryajf/go-ldap-admin/model"
	"github.com/eryajf/go-ldap-admin/model/request"
	"github.com/eryajf/go-ldap-admin/public/tools"
	"github.com/eryajf/go-ldap-admin/service/isql"

	"github.com/gin-gonic/gin"
)

type MyItemLogic struct{}

var MyItem = new(MyItemLogic)

// List 获取我的项目列表
func (l MyItemLogic) List(c *gin.Context, req any) (data any, rspError any) {
	r, ok := req.(*request.MyItemListReq)
	if !ok {
		return nil, ReqAssertErr
	}

	// 获取数据列表
	myItems, err := isql.MyItem.List(r)
	if err != nil {
		return nil, tools.NewMySqlError(fmt.Errorf("获取我的项目列表失败: %s", err.Error()))
	}

	// 转换为返回数据格式
	rets := make([]model.MyItem, 0)
	for _, item := range myItems {
		rets = append(rets, *item)
	}

	return rets, nil
}

// Create 创建我的项目
func (l MyItemLogic) Create(c *gin.Context, req any) (data any, rspError any) {
	r, ok := req.(*request.MyItemCreateReq)
	if !ok {
		return nil, ReqAssertErr
	}

	// 获取当前登录用户
	currentUser, err := isql.User.GetCurrentLoginUser(c)
	if err != nil {
		return nil, tools.NewMySqlError(fmt.Errorf("获取当前登录用户失败: %s", err.Error()))
	}

	// 创建我的项目数据
	myItem := &model.MyItem{
		UserId: currentUser.ID,
		ItemId: r.ItemId,
		Sort:   r.Sort,
	}

	err = isql.MyItem.Create(myItem)
	if err != nil {
		return nil, tools.NewMySqlError(fmt.Errorf("创建我的项目失败: %s", err.Error()))
	}

	return myItem, nil
}

// Update 更新我的项目
func (l MyItemLogic) Update(c *gin.Context, req any) (data any, rspError any) {
	r, ok := req.(*request.MyItemUpdateReq)
	if !ok {
		return nil, ReqAssertErr
	}

	// 获取当前登录用户
	currentUser, err := isql.User.GetCurrentLoginUser(c)
	if err != nil {
		return nil, tools.NewMySqlError(fmt.Errorf("获取当前登录用户失败: %s", err.Error()))
	}

	// 检查记录是否存在且属于当前用户
	myItem, err := isql.MyItem.GetByID(r.Id)
	if err != nil {
		return nil, tools.NewMySqlError(fmt.Errorf("获取我的项目失败: %s", err.Error()))
	}
	if myItem.UserId != currentUser.ID {
		return nil, tools.NewMySqlError(fmt.Errorf("无权修改他人的项目"))
	}

	// 更新数据
	updateData := map[string]interface{}{
		"Sort": r.Sort,
	}
	err = isql.MyItem.Update(myItem.ID, updateData)
	if err != nil {
		return nil, tools.NewMySqlError(fmt.Errorf("更新我的项目失败: %s", err.Error()))
	}

	// 返回更新后的项目
	updatedItem, _ := isql.MyItem.GetByID(r.Id)
	return updatedItem, nil
}

// Delete 删除我的项目
func (l MyItemLogic) Delete(c *gin.Context, req any) (data any, rspError any) {
	r, ok := req.(*request.MyItemDeleteReq)
	if !ok {
		return nil, ReqAssertErr
	}

	// 获取当前登录用户
	currentUser, err := isql.User.GetCurrentLoginUser(c)
	if err != nil {
		return nil, tools.NewMySqlError(fmt.Errorf("获取当前登录用户失败: %s", err.Error()))
	}
	r.UserId = currentUser.ID
	// 批量删除
	err = isql.MyItem.Delete(r.ItemId, r.UserId)
	if err != nil {
		return nil, tools.NewMySqlError(fmt.Errorf("删除我的项目失败: %s", err.Error()))
	}

	return map[string]interface{}{"count": 1}, nil
}
