package implementation

import "regexp"

// FilterDomains 函数接收一个包含 IP 地址和域名的切片，然后返回一个只包含域名的切片
func FilterDomains(input []string) []string {
	var domains []string
	// 使用正则表达式匹配域名
	re := regexp.MustCompile(`^(?:[a-zA-Z0-9](?:[a-zA-Z0-9\-]{0,61}[a-zA-Z0-9])?\.)+[a-zA-Z]{2,63}$`)
	for _, item := range input {
		if re.MatchString(item) {
			domains = append(domains, item)
		}
	}
	return domains
}
