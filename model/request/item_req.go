package request

// ItemListReq 获取item列表结构体
type ItemListReq struct {
	SearchText string `json:"searchText" form:"searchText"`
	IsBanner   *bool  `json:"isBanner" form:"isBanner"`
}
