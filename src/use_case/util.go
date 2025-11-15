package usecase

func findUniqCabang(val []string) []string {
	cabangMap := make(map[string]struct{})
	res := make([]string, 0)
	for _, v := range val {
		if _, exist := cabangMap[v]; !exist {
			cabangMap[v] = struct{}{}
			res = append(res, v)
		}
	}
	return res
}
