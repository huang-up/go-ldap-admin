package response

// ItemListRsp 获取item列表响应
type CategoryItemRsp struct {
	ID         uint   `json:"ID"`
	IsPin      bool   `json:"isPin"`
	PinSort    int    `json:"pinSort"`
	IsBanner   bool   `json:"isBanner"`
	BannerImg  string `json:"bannerImg"`
	BannerSort int    `json:"bannerSort"`
	CategoryId int64  `json:"categoryId"`
	Name       string `json:"name"`
	Url        string `json:"url"`
	Img        string `json:"img"`
	Sort       int    `json:"sort"`
}
