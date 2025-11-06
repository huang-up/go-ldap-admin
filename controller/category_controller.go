package controller

import (
	"github.com/eryajf/go-ldap-admin/logic"
	"github.com/eryajf/go-ldap-admin/model/request"

	"github.com/gin-gonic/gin"
)

type CategoryController struct{}

func (m *CategoryController) List(c *gin.Context) {
	req := new(request.CategoryListReq)
	Run(c, req, func() (any, any) {
		return logic.Category.List(c, req)
	})
}
