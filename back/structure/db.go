package structure

type DBConfig struct {
	Driver   string `json:"driver"`
	User     string `json:"user"`
	Password string `json:"password"`
	Database string `json:"database"`
}

type Products struct {
	name       string   //제품 이름
	price      int      //가격
	vendor     string   //판매처
	image      string   //메인 이미지
	category   []string //카테고리
	star       float32  //별점
	vendorItem []string //상품 설명 이미지
}
