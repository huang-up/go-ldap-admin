package controller

import (
	"github.com/eryajf/go-ldap-admin/logic"
	"github.com/eryajf/go-ldap-admin/model/request"

	"github.com/gin-gonic/gin"
)

type ItemController struct{}

// List 获取item列表
func (m *ItemController) List(c *gin.Context) {
	req := new(request.ItemListReq)
	Run(c, req, func() (any, any) {
		return logic.Item.List(c, req)
	})
}
