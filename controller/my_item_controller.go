package controller

import (
	"github.com/eryajf/go-ldap-admin/logic"
	"github.com/eryajf/go-ldap-admin/model/request"

	"github.com/gin-gonic/gin"
)

// MyItemController 定义MyItem控制器
type MyItemController struct{}

// Create 创建我的项目
func (m *MyItemController) Create(c *gin.Context) {
	req := new(request.MyItemCreateReq)
	Run(c, req, func() (any, any) {
		return logic.MyItem.Create(c, req)
	})
}

// Update 更新我的项目
func (m *MyItemController) Update(c *gin.Context) {
	req := new(request.MyItemUpdateReq)
	Run(c, req, func() (any, any) {
		return logic.MyItem.Update(c, req)
	})
}

// Delete 删除我的项目
func (m *MyItemController) Delete(c *gin.Context) {
	req := new(request.MyItemDeleteReq)
	Run(c, req, func() (any, any) {
		return logic.MyItem.Delete(c, req)
	})
}
