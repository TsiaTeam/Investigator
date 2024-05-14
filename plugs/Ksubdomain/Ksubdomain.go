package Ksubdomain

import (
	"Investigator/runner"
	"context"
	"fmt"
	"github.com/boy-hack/ksubdomain/core"
	"github.com/boy-hack/ksubdomain/core/dns"
	"github.com/boy-hack/ksubdomain/core/gologger"
	"github.com/boy-hack/ksubdomain/core/options"
	"github.com/boy-hack/ksubdomain/runner/outputter"
	"github.com/boy-hack/ksubdomain/runner/outputter/output"
	"github.com/boy-hack/ksubdomain/runner/processbar"
	"math/rand"
)

type KsubdomainOpts struct {
	Domain      string // 读取域名
	DomainList  string // 从文件中指定域名列表的路径
	FileName    string // 字典文件路径
	SkipWild    bool   // 是否跳过泛解析域名
	NS          bool   // 是否读取域名ns记录并加入到ns解析器中
	Level       int    // 枚举几级域名，默认为2，二级域名
	LevelDict   string // 枚举多级域名的字典文件路径
	Resolvers   string // dns服务器文件路径，一行一个dns地址，默认会使用内置dns
	Only_domain bool   // 只打印域名，不显示ip
	Output      string // 输出文件名
	Not_print   bool   // 不打印域名结果
	Band        string // 宽带的下行速度，可以5M,5K,5G
	Silent      bool   // 使用后屏幕将仅输出域名
	Timeout     int    // 超时时间
	Retry       int    // 重试次数,当为-1时将一直重试
	Dns_type    string // dns类型 可以是a,aaaa,ns,cname,txt
}

func SetKsubdomain(Domain string, level int) *KsubdomainOpts {
	return &KsubdomainOpts{
		Domain:      Domain,
		DomainList:  "",
		FileName:    "",
		SkipWild:    true,
		NS:          false,
		Level:       level,
		LevelDict:   "",
		Resolvers:   "",
		Only_domain: true,
		Output:      "",
		Not_print:   false,
		Band:        "2m",
		Silent:      false,
		Timeout:     6,
		Retry:       3,
		Dns_type:    "a",
	}
}

func Runner(opt *KsubdomainOpts) []string {
	var domains []string
	var writer []outputter.Output
	var processBar processbar.ProcessBar = &processbar.ScreenProcess{}
	var err error
	var domainTotal int = 0
	if opt.Domain != "" {
		domains = append([]string{opt.Domain}, domains...)
		fmt.Println(domains)
	}
	if opt.SkipWild {
		tmp := domains
		domains = []string{}
		for _, sub := range tmp {
			if !core.IsWildCard(sub) {
				domains = append(domains, sub)
			} else {
				gologger.Infof("域名:%s 存在泛解析,已跳过", sub)
			}
		}
	}
	var subdomainDict []string
	if opt.FileName == "" {
		subdomainDict = core.GetDefaultSubdomainData()
	} else {
		subdomainDict, err = core.LinesInFile(opt.FileName)
		if err != nil {
			gologger.Fatalf("打开文件:%s 错误:%s", opt.FileName, err.Error())
		}
	}
	levelDict := opt.LevelDict
	var levelDomains []string
	if levelDict != "" {
		dl, err := core.LinesInFile(levelDict)
		if err != nil {
			gologger.Fatalf("读取domain文件失败:%s,请检查--level-dict参数\n", err.Error())
		}
		levelDomains = dl
	} else if opt.Level > 2 {
		levelDomains = core.GetDefaultSubNextData()
	}
	render := make(chan string)
	go func() {
		defer close(render)
		for _, sub := range subdomainDict {
			for _, domain := range domains {
				dd := sub + "." + domain
				render <- dd
				if len(levelDomains) > 0 {
					for _, sub2 := range levelDomains {
						dd2 := sub2 + "." + dd
						render <- dd2
					}
				}
			}
		}
	}()
	domainTotal = len(subdomainDict) * len(domains)
	if len(levelDomains) > 0 {
		domainTotal *= len(levelDomains)
	}
	// 取域名的dns,加入到resolver中
	specialDns := make(map[string][]string)
	defaultResolver := options.GetResolvers(opt.Resolvers)
	if opt.NS {
		for _, domain := range domains {
			nsServers, ips, err := dns.LookupNS(domain, defaultResolver[rand.Intn(len(defaultResolver))])
			if err != nil {
				continue
			}
			specialDns[domain] = ips
			gologger.Infof("%s ns:%v", domain, nsServers)
		}
	}
	onlyDomain := opt.Only_domain
	if opt.Output != "" {
		fileWriter, err := output.NewFileOutput(opt.Output, onlyDomain)
		if err != nil {
			gologger.Fatalf(err.Error())
		}
		writer = append(writer, fileWriter)
	}
	if opt.Not_print {
		processBar = nil
	}
	screenWriter, err := output.NewScreenOutput(onlyDomain)
	if err != nil {
		gologger.Fatalf(err.Error())
	}
	writer = append(writer, screenWriter)

	opt2 := &options.Options{
		Rate:             options.Band2Rate(opt.Band),
		Domain:           render,
		DomainTotal:      domainTotal,
		Resolvers:        defaultResolver,
		Silent:           opt.Silent,
		TimeOut:          opt.Timeout,
		Retry:            opt.Retry,
		Method:           runner.VerifyType,
		DnsType:          opt.Dns_type,
		Writer:           writer,
		ProcessBar:       processBar,
		SpecialResolvers: specialDns,
	}
	opt2.Check()
	opt2.EtherInfo = options.GetDeviceConfig()
	ctx := context.Background()
	r, err := runner.New(opt2)
	if err != nil {
		gologger.Fatalf("%s\n", err.Error())
	}
	r.RunEnumeration(ctx)
	r.Close()
	return runner.Subdomainlist
}
