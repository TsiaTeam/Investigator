package runner

var Subdomainlist []string

// 在 handleResult() 方法中处理爆破成功的结果
func (r *runner) handleResult() {
	for result := range r.recver {
		for _, out := range r.options.Writer {
			_ = out.WriteDomainResult(result)

			// 检查切片中是否已经包含该子域名，避免重复添加
			found := false
			for _, subdomain := range Subdomainlist {
				if subdomain == result.Subdomain {
					found = true
					break
				}
			}
			if !found {
				Subdomainlist = append(Subdomainlist, result.Subdomain)
			}
		}
		r.printStatus()
	}
}
