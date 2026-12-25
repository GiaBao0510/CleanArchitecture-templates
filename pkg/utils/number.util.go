package utils

//Chuẩn hóa phân trang
func NormalizePage(limit, offset, defaultLimit, maxLimit int32) (int32, int32){
	if limit <= 0 {
		limit = defaultLimit
	}
	return min(limit, maxLimit), max(offset, 0)
}