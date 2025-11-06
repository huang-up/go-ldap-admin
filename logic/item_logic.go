package logic

import (
	"fmt"

	"github.com/eryajf/go-ldap-admin/model/request"
	"github.com/eryajf/go-ldap-admin/model/response"
	"github.com/eryajf/go-ldap-admin/public/tools"
	"github.com/eryajf/go-ldap-admin/service/isql"

	"github.com/gin-gonic/gin"
)

type ItemLogic struct{}

var Item = new(ItemLogic)

// List 获取item列表
func (l ItemLogic) List(c *gin.Context, req any) (data any, rspError any) {
	r, ok := req.(*request.ItemListReq)
	if !ok {
		return nil, ReqAssertErr
	}
	_ = c

	// 获取当前用户
	ctxUser, err := isql.User.GetCurrentLoginUser(c)
	if err != nil {
		return nil, tools.NewMySqlError(fmt.Errorf("获取当前登陆用户信息失败"))
	}

	// 获取数据列表
	items, err0 := isql.Item.List(r)
	if err0 != nil {
		return nil, tools.NewMySqlError(fmt.Errorf("获取item列表失败: %s", err0.Error()))
	}

	myItemListReq := &request.MyItemListReq{
		UserId: ctxUser.ID,
	}
	myItems, err1 := isql.MyItem.List(myItemListReq)

	if err1 != nil {
		return nil, tools.NewMySqlError(fmt.Errorf("获取my_item列表失败: %s", err1.Error()))
	}

	myMap := make(map[uint]int)
	for _, myItem := range myItems {
		myMap[myItem.ItemId] = myItem.Sort
	}

	rets := make([]response.CategoryItemRsp, 0)

	for _, item := range items {
		// 检查键是否存在
		value, exists := myMap[item.ID]
		ci := response.CategoryItemRsp{
			ID:         item.ID,
			IsPin:      exists,
			PinSort:    value,
			IsBanner:   item.IsBanner,
			BannerImg:  item.BannerImg,
			BannerSort: item.BannerSort,
			CategoryId: item.CategoryId,
			Name:       item.Name,
			Url:        item.Url,
			Img:        item.Img,
			Sort:       item.Sort,
		}
		rets = append(rets, ci)
	}
	return rets, nil
}
