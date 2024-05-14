package cmd

import (
	"Investigator/Dao"
	implementation "Investigator/Implementation"
	"fmt"
	"github.com/olekukonko/tablewriter"
	"log"
	"os"

	"github.com/urfave/cli/v2"
)

var Assets = &cli.Command{
	Name:    "assets",
	Aliases: []string{"a"},
	Usage:   "资产管理模块",
	Flags: []cli.Flag{
		&cli.BoolFlag{
			Name:    "cp",
			Usage:   "创建新的项目",
			Value:   false,
			Aliases: []string{"CreatProject"},
		},
		&cli.StringFlag{
			Name:    "p",
			Usage:   "项目名称",
			Aliases: []string{"Projectname"},
		},
		&cli.BoolFlag{
			Name:    "show",
			Usage:   "输出项目概况",
			Value:   false,
			Aliases: []string{"ShowProject"},
		},
		&cli.StringFlag{
			Name:    "pr",
			Usage:   "项目备注",
			Aliases: []string{"ProjectReadme"},
		},
		&cli.BoolFlag{
			Name:    "sd",
			Usage:   "搜索对应项目下的域名",
			Value:   false,
			Aliases: []string{"SearchDomain"},
		},
		&cli.BoolFlag{
			Name:    "ns",
			Usage:   "查询未进行过子域名扫描的域名",
			Value:   false,
			Aliases: []string{"NoSubdomainScan"},
		},
		&cli.BoolFlag{
			Name:    "ssd",
			Usage:   "搜索对应项目下的子域名",
			Value:   false,
			Aliases: []string{"SearchSubdomain"},
		},
		&cli.BoolFlag{
			Name:    "nip",
			Usage:   "搜索未进行过CheckCdn、获取Ip的子域名",
			Value:   false,
			Aliases: []string{"NoGetIp"},
		},
		&cli.BoolFlag{
			Name:    "ips",
			Usage:   "搜索对应项目下的ip",
			Value:   false,
			Aliases: []string{"SearchIps"},
		},
		&cli.BoolFlag{
			Name:    "url",
			Usage:   "搜索对应项目下的url",
			Value:   false,
			Aliases: []string{"SearchUrls"},
		},
		&cli.BoolFlag{
			Name:    "nps",
			Usage:   "搜索未进行过默认端口扫描的子域名/Ip",
			Value:   false,
			Aliases: []string{"NoPortScan"},
		},
		&cli.BoolFlag{
			Name:    "naps",
			Usage:   "搜索未进行过全端口扫描的子域名/Ip",
			Value:   false,
			Aliases: []string{"NoallPortScan"},
		},
		&cli.BoolFlag{
			Name:    "ls",
			Usage:   "查询程序上次运行所获取的结果",
			Value:   false,
			Aliases: []string{"LastScan"},
		},
		&cli.IntFlag{
			Name:    "num",
			Usage:   "需要查询的条数,默认50条",
			Value:   50,
			Aliases: []string{"DomainNum"},
		},
	},
	Action: func(c *cli.Context) error {
		projectname := c.String("p")
		remark := c.String("pr")
		db, err := Dao.OpenDatabase("./Investigator.db")
		if err != nil {
			fmt.Println(err)
		}
		if err != nil {
			// 处理错误
			fmt.Println(err)
		}
		if c.Bool("cp") {
			if projectname != "" {
				implementation.CreateProject(db, projectname, remark)
			}
		} else if c.Bool("sd") {
			if projectname != "" {
				projectid, err := Dao.GetProjectIDByName(db, projectname)
				domainlist, err := Dao.GetDomainsByProjectID(db, projectid, c.Int("num"), c.Bool("ls"), c.Bool("ns"))
				if err != nil {
					fmt.Println(err)
				}
				for _, domain := range domainlist {
					fmt.Println(domain)
				}
			}
		} else if c.Bool("ssd") {
			if projectname != "" {
				projectid, err := Dao.GetProjectIDByName(db, projectname)
				subdomainlist, err := Dao.GetSubDomainsByProjectID(db, projectid, c.Int("num"), c.Bool("ls"), c.Bool("nip"), c.Bool("nps"), c.Bool("naps"))
				if err != nil {
					fmt.Println(err)
				}
				for _, subdomain := range subdomainlist {
					fmt.Println(subdomain)
				}
			}
		} else if c.Bool("ips") {
			if projectname != "" {
				projectid, err := Dao.GetProjectIDByName(db, projectname)
				ips, err := Dao.GetIpsByProjectID(db, projectid, c.Int("num"), c.Bool("ls"), c.Bool("nps"), c.Bool("naps"))
				if err != nil {
					fmt.Println(err)
				}
				for _, ip := range ips {
					fmt.Println(ip)
				}
			}
		} else if c.Bool("url") {
			if projectname != "" {
				projectid, err := Dao.GetProjectIDByName(db, projectname)
				urls, err := Dao.GetUrlsByProjectID(db, projectid, c.Int("num"), c.Bool("ls"))
				if err != nil {
					fmt.Println(err)
				}
				for _, url := range urls {
					fmt.Println(url)
				}

			}
		} else if c.Bool("show") {
			if projectname != "" {
				projectid, err := Dao.GetProjectIDByName(db, projectname)
				domainCount, subdomainCount, ipCount, urlCount, err := Dao.ShowProject(db, projectid)
				if err != nil {
					log.Fatal(err)
				}
				// 创建一个新的表格
				table := tablewriter.NewWriter(os.Stdout)

				// 设置表头
				table.SetHeader([]string{"项目概况", "数量"})

				// 添加数据行
				table.Append([]string{"域名", fmt.Sprint(domainCount)})
				table.Append([]string{"子域名", fmt.Sprint(subdomainCount)})
				table.Append([]string{"IP", fmt.Sprint(ipCount)})
				table.Append([]string{"URL", fmt.Sprint(urlCount)})

				// 输出表格到命令行
				table.Render()
			}
		}

		return nil
	},
}
