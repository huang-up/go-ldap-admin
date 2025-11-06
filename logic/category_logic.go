package logic

import (
	"fmt"

	"github.com/eryajf/go-ldap-admin/model"
	"github.com/eryajf/go-ldap-admin/model/request"
	"github.com/eryajf/go-ldap-admin/public/tools"
	"github.com/eryajf/go-ldap-admin/service/isql"

	"github.com/gin-gonic/gin"
)

type CategoryLogic struct{}

// List 数据列表
func (l CategoryLogic) List(c *gin.Context, req any) (data any, rspError any) {
	r, ok := req.(*request.CategoryListReq)
	if !ok {
		return nil, ReqAssertErr
	}
	_ = c

	// 获取数据列表
	categorys, err := isql.Category.List(r)
	if err != nil {
		return nil, tools.NewMySqlError(fmt.Errorf("获取分类列表失败: %s", err.Error()))
	}

	rets := make([]model.Category, 0)
	for _, category := range categorys {
		rets = append(rets, *category)
	}

	return rets, nil
}
