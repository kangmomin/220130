package structure

type DBConfig struct {
	Driver   string `json:"driver"`
	User     string `json:"user"`
	Password string `json:"password"`
	Database string `json:"database"`
}

type Products struct {
	Id         int     `json:"id"`
	SellerId   int     `json:"sellerId"`   //판매자 아이디
	Name       string  `json:"name"`       //제품 이름
	Price      int     `json:"price"`      //가격
	Vendor     string  `json:"vendor"`     //판매처
	Image      string  `json:"image"`      //메인 이미지
	Category   string  `json:"category"`   //카테고리
	Star       float32 `json:"star"`       //별점
	VendorItem string  `json:"vendorItem"` //상품 설명 이미지
	Created    string  `json:"created"`
}
