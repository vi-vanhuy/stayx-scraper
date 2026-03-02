package mapper

import "strings"

// AmenityMap maps OTA amenity names (lowercase Vietnamese/English) to StayX amenity IDs
// StayX amenity IDs reference:
// 1=WiFi, 2=Bếp, 3=Máy giặt, 4=Điều hòa, 5=TV, 6=Bàn làm việc, 7=BBQ, 8=Lò sưởi
// 9=Két an toàn, 10=View núi, 11=View vườn, 12=View hồ, 13=Đỗ xe, 14=Bể bơi, 15=View biển
// 16=TV lớn, 17=Sofa, 18=Điều hòa, 19=Quạt trần, 20=Rèm cửa, 21=Loa bluetooth
// 22=Bàn ăn, 23=Ghế tựa, 24=Đèn trang trí, 25=Tủ giày, 26=Giường đôi, 27=Giường đơn
// 28=Nệm cc, 29=Chăn ga, 30=Tủ quần áo, 31=Móc treo, 32=Bàn trang điểm, 33=Đèn ngủ
// 34=Rèm che sáng, 35=Ổ cắm đầu giường, 36=Giường phụ, 37=Mùng, 38=Gối ôm, 39=Chăn lông vũ
// 40=Đồng hồ, 41=Vòi sen, 42=Bồn tắm, 43=Máy nước nóng, 44=Khăn tắm, 45=Dầu gội
// 46=Máy sấy tóc, 47=Giấy vệ sinh, 48=Bàn chải, 49=Kem đánh răng, 50=Gương soi
// 51=Toilet, 52=Bồn rửa mặt, 53=Áo choàng tắm, 54=Dép, 55=Jacuzzi
// 56=Bếp gas/điện, 57=Lò vi sóng, 58=Tủ lạnh, 59=Ấm đun nước, 60=Bộ bát đĩa
// 61=Nồi cơm điện, 62=Máy pha cà phê, 63=Bếp nướng BBQ, 64=Lò nướng, 65=Máy xay sinh tố
// 66=Máy nướng bánh mì, 67=Dụng cụ nấu ăn, 68=Máy rửa bát, 69=Bình nước lọc, 70=Tủ thức ăn
// 71=Hồ bơi, 72=Sân vườn, 73=Bàn ghế ngoài trời, 74=Ghế tắm nắng, 75=Dù che nắng
// 76=Sân thượng, 77=Ban công, 78=Xích đu, 79=Võng, 80=BBQ ngoài trời, 81=Sân cỏ
// 82=Vườn hoa, 83=Hồ cá, 84=Thác nước mini, 85=Sân chơi trẻ em, 86=Karaoke
// 87=Bi-a, 88=Bóng bàn, 89=Máy game, 90=Sách, 91=Cờ/Board games, 92=Rạp phim mini
// 93=Gym, 94=Xông hơi, 95=Xe đạp, 96=Bình chữa cháy, 97=Cảm biến khói
// 98=Camera, 99=Khóa điện tử, 100=Két sắt, 101=Wifi, 102=Bãi đậu xe, 103=Máy giặt
// 104=Máy sấy quần áo, 105=Bàn ủi, 106=Dọn phòng, 107=Thang máy, 108=Thú cưng
// 109=Hút thuốc, 110=Đón sân bay, 111=Cũi em bé, 112=Ghế cao bé, 113=Đồ chơi, 114=Bể bơi trẻ em, 115=Xe đẩy
var AmenityMap = map[string]int{
	// ===== INTERNET =====
	"wifi":                      1,
	"free wifi":                 1,
	"wifi miễn phí":             1,
	"wi-fi miễn phí":            1,
	"internet":                  1,
	"wi-fi":                     1,
	"wifi miễn phí ở các phòng": 1,

	// ===== BẾP =====
	"kitchen":     2,
	"kitchenette": 2,
	"bếp":         2,
	"bếp chung":   2,
	"nhà bếp":     2,

	// ===== MÁY GIẶT =====
	"washing machine": 3,
	"máy giặt":        3,
	"laundry":         3,
	"giặt ủi":         3,
	"giặt khô":        3,

	// ===== ĐIỀU HÒA =====
	"air conditioning":  4,
	"điều hòa":          4,
	"điều hòa nhiệt độ": 4,
	"air-conditioned":   4,
	"máy lạnh":          4,

	// ===== TV & TRUYỀN THÔNG =====
	"tv":                   5,
	"flat-screen tv":       5,
	"flat screen tv":       5,
	"tv màn hình phẳng":    5,
	"television":           5,
	"truyền hình cáp":      5,
	"truyền hình vệ tinh":  5,
	"truyền hình trả tiền": 5,
	"dịch vụ streaming":    5,
	"streaming":            5,
	"netflix":              5,

	// ===== BÀN LÀM VIỆC =====
	"desk":         6,
	"bàn làm việc": 6,

	// ===== BBQ =====
	"bbq":                    7,
	"bbq facilities":         7,
	"barbecue":               7,
	"khu vực bbq":            80,
	"khu vực bbq ngoài trời": 80,
	"bếp nướng bbq":          63,

	// ===== KÉT AN TOÀN =====
	"safe":               9,
	"safety deposit box": 9,
	"két an toàn":        9,
	"két sắt":            100,

	// ===== VIEW =====
	"mountain view": 10,
	"view núi":      10,
	"garden view":   11,
	"view vườn":     11,
	"lake view":     12,
	"view hồ":       12,
	"sea view":      15,
	"ocean view":    15,
	"beach view":    15,
	"view biển":     15,

	// ===== ĐỖ XE =====
	"free parking":             13,
	"parking":                  13,
	"đỗ xe miễn phí":           13,
	"chỗ đỗ xe miễn phí":       13,
	"chỗ đỗ xe riêng miễn phí": 13,
	"chỗ đậu xe":               13,
	"chỗ đậu xe ngoài đường":   13,
	"bãi đậu xe miễn phí":      102,

	// ===== HỒ BƠI =====
	"swimming pool": 14,
	"pool":          14,
	"bể bơi":        14,
	"private pool":  71,
	"hồ bơi":        71,
	"bể bơi trẻ em": 114,

	// ===== SOFA =====
	"sofa": 17,

	// ===== QUẠT ====
	"quạt trần": 19,
	"fan":       19,

	// ===== RÈM =====
	"rèm cửa":      20,
	"rèm che sáng": 34,
	"curtains":     20,

	// ===== BÀN ĂN =====
	"bàn ăn": 22,

	// ===== PHÒNG NGỦ =====
	"giường đôi":               26,
	"double bed":               26,
	"king bed":                 26,
	"queen bed":                26,
	"giường đơn":               27,
	"single bed":               27,
	"twin beds":                27,
	"ra trải giường":           29,
	"tủ quần áo":               30,
	"tủ hoặc phòng để quần áo": 30,
	"wardrobe":                 30,
	"closet":                   30,
	"đèn ngủ":                  33,
	"ổ cắm điện đầu giường":    35,
	"giường cực dài":           36,
	"giường phụ":               36,

	// ===== PHÒNG TẮM =====
	"shower":                      41,
	"vòi sen":                     41,
	"bathtub":                     42,
	"bath":                        42,
	"bồn tắm":                     42,
	"bồn tắm hoặc vòi sen":        42,
	"hot water":                   43,
	"máy nước nóng":               43,
	"khăn tắm":                    44,
	"towels":                      44,
	"dầu gội":                     45,
	"sữa tắm":                     45,
	"đồ vệ sinh cá nhân miễn phí": 45,
	"hairdryer":                   46,
	"hair dryer":                  46,
	"máy sấy tóc":                 46,
	"giấy vệ sinh":                47,
	"toilet paper":                47,
	"bàn chải đánh răng":          48,
	"gương soi":                   50,
	"toilet":                      51,
	"nhà vệ sinh":                 51,
	"bồn rửa mặt":                 52,
	"phòng tắm riêng":             41,
	"áo choàng tắm":               53,
	"bathrobe":                    53,
	"dép":                         54,
	"dép trong nhà":               54,
	"slippers":                    54,
	"chậu rửa vệ sinh":            52,
	"bidet":                       52,
	"jacuzzi":                     55,

	// ===== BẾP & NẤU ĂN =====
	"bếp gas":        56,
	"bếp điện":       56,
	"lò vi sóng":     57,
	"microwave":      57,
	"tủ lạnh":        58,
	"refrigerator":   58,
	"minibar":        58,
	"ấm đun nước":    59,
	"kettle":         59,
	"bộ bát đĩa":     60,
	"nồi cơm điện":   61,
	"máy pha cà phê": 62,
	"coffee machine": 62,
	"lò nướng":       64,
	"oven":           64,
	"dụng cụ nấu ăn": 67,

	// ===== NGOÀI TRỜI =====
	"garden":             72,
	"sân vườn":           72,
	"outdoor furniture":  73,
	"bàn ghế ngoài trời": 73,
	"ghế tắm nắng":       74,
	"sun loungers":       74,
	"terrace":            76,
	"sân thượng":         76,
	"sân thượng / hiên":  76,
	"hiên":               76,
	"balcony":            77,
	"ban công":           77,
	"xích đu":            78,
	"võng":               79,
	"sân cỏ":             81,
	"vườn hoa":           82,
	"hồ cá":              83,

	// ===== GIẢI TRÍ =====
	"children's playground": 85,
	"sân chơi trẻ em":       85,
	"karaoke":               86,
	"phòng karaoke":         86,
	"billiards":             87,
	"bàn bi-a":              87,
	"table tennis":          88,
	"bàn bóng bàn":          88,
	"sách":                  90,
	"sách/tạp chí":          90,
	"board games":           91,
	"cờ":                    91,

	// ===== THỂ THAO & SỨC KHỎE =====
	"gym":            93,
	"phòng gym":      93,
	"fitness":        93,
	"sauna":          94,
	"phòng xông hơi": 94,
	"xe đạp":         95,

	// ===== AN NINH =====
	"bình chữa cháy":    96,
	"fire extinguisher": 96,
	"cảm biến khói":     97,
	"smoke detector":    97,
	"thiết bị báo cháy": 97,
	"báo động an ninh":  97,
	"camera an ninh":    98,
	"camera":            98,
	"cctv":              98,
	"hệ thống cctv":     98,
	"hệ thống cctv bên ngoài chỗ nghỉ":  98,
	"hệ thống cctv trong khu vực chung": 98,
	"khóa điện tử":                      99,
	"ổ khóa mở bằng thẻ":                99,
	"key card":                          99,

	// ===== DỊCH VỤ =====
	"máy sấy quần áo":         104,
	"bàn ủi":                  105,
	"iron":                    105,
	"dọn phòng":               106,
	"dọn phòng hàng ngày":     106,
	"housekeeping":            106,
	"daily housekeeping":      106,
	"thang máy":               107,
	"elevator":                107,
	"lift":                    107,
	"cho phép thú cưng":       108,
	"pets allowed":            108,
	"đón sân bay":             110,
	"dịch vụ đưa đón":         110,
	"airport shuttle":         110,
	"shuttle":                 110,
	"cũi em bé":               111,
	"crib":                    111,
	"ghế cao cho bé":          112,
	"high chair":              112,
	"đồ chơi trẻ em":          113,
	"cửa an toàn cho trẻ nhỏ": 113,

	// ===== LỄ TÂN =====
	"lễ tân 24 giờ":          107,
	"24-hour front desk":     107,
	"giữ hành lí":            107,
	"luggage storage":        107,
	"nhận/trả phòng riêng":   107,
	"private check-in":       107,
	"nhận/trả phòng cấp tốc": 107,
	"express check-in":       107,
	"có xuất hóa đơn":        107,

	// ===== MISC =====
	"phòng không hút thuốc":               4,
	"non-smoking rooms":                   4,
	"dịch vụ phòng":                       106,
	"room service":                        106,
	"khu vực tiếp khách":                  17,
	"sitting area":                        17,
	"sảnh chung":                          17,
	"khu vực xem tv/sảnh chung":           17,
	"không gây dị ứng":                    4,
	"hypoallergenic":                      4,
	"hệ thống cách âm":                    4,
	"soundproofing":                       4,
	"sàn lát gạch":                        4,
	"sàn lát gạch/đá cẩm thạch":           4,
	"lối vào riêng":                       4,
	"private entrance":                    4,
	"dịch vụ là":                          105,
	"dịch vụ là (ủi)":                     105,
	"ironing service":                     105,
	"cửa hàng tạp hóa":                    2,
	"cửa hàng tạp hóa (trong khuôn viên)": 2,
	"bảo vệ 24/7":                         98,
	"24-hour security":                    98,
	"dịch vụ trợ giúp đặc biệt":           107,
	"concierge":                           107,
	"dịch vụ concierge":                   107,
}

// MapAmenities takes a list of OTA amenity names and returns StayX amenity IDs
func MapAmenities(otaNames []string) []int {
	seen := make(map[int]bool)
	var ids []int

	for _, name := range otaNames {
		name = strings.ToLower(strings.TrimSpace(name))
		if name == "" {
			continue
		}
		if id, ok := AmenityMap[name]; ok {
			if !seen[id] {
				seen[id] = true
				ids = append(ids, id)
			}
		} else {
			// Try partial match for longer amenity names
			for key, id := range AmenityMap {
				if strings.Contains(name, key) || strings.Contains(key, name) {
					if !seen[id] {
						seen[id] = true
						ids = append(ids, id)
					}
					break
				}
			}
		}
	}

	return ids
}
