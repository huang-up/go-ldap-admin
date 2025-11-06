package request

// MyItemListReq 获取我的项目列表结构体
type MyItemListReq struct {
	UserId uint `json:"userId" form:"userId"` // 用户ID，可选
	ItemId uint `json:"itemId" form:"itemId"` // 项目ID，可选
}

// MyItemCreateReq 创建我的项目结构体
type MyItemCreateReq struct {
	ItemId uint `json:"itemId" form:"itemId" binding:"required"` // 项目ID
	Sort   int  `json:"sort"`                                    // 排序
}

// MyItemUpdateReq 更新我的项目结构体
type MyItemUpdateReq struct {
	Id   uint `json:"id" form:"itemId" binding:"required"` // 主键ID
	Sort int  `json:"sort" form:"sort"`                    // 排序
}

// MyItemDeleteReq 删除我的项目结构体
type MyItemDeleteReq struct {
	ItemId uint `json:"itemId" form:"itemId" binding:"required"` // 项目ID
	UserId uint `json:"userId" form:"userId"`                    // 用户ID，可选
}
