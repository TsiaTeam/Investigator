# 1. 简介

`Investigator(侦查者)` 自动化信息收集，自动化入库，资产整理，以项目划分资产，只需要关心不同资产的作用


# 2. 主要功能

目前集成了以下模块

域名收集模块：天眼查

子域名收集模块：Subfinder、Ksubdomain

Checkcdn：Cname、CDNip

端口扫描：Naabu


# 3. 使用说明

![](https://hexo-19989hexo-1233-1310773284.cos.ap-nanjing.myqcloud.com/20240514163048.png)![](https://hexo-19989hexo-1233-1310773284.cos.ap-nanjing.myqcloud.com/20240514163058.png)

cdn_cname 和 resolvers需要存放在同级目录下

## 简单用法

首次运行会自动创建本地sqlite数据库

`./Investigator a -cp -p xxx -pr xxx`

![](https://hexo-19989hexo-1233-1310773284.cos.ap-nanjing.myqcloud.com/20240514163230.png)

使用前需要先创建项目，后续所有信息收集以及资产入库均依赖于某个项目

### Message 模块

//通过传入公司名称 批量完成 域名检索、子域名检索、排除CDN、端口扫描并自动入库
`./Investigator m -p 测试项目2 -tyc -sc 海南省大数据局 -sm -cd -n`

![](https://hexo-19989hexo-1233-1310773284.cos.ap-nanjing.myqcloud.com/20240514162902.png)

```text
其他用法
//通过批量传入公司名称完成 域名检索、子域名检索、排除CDN、端口扫描并自动入库
./Investigator m -p 测试项目2 -tyc -dl ./company.txt -sm -cd -n

//仅查询域名并入库，需要其他操作通过直接添加参数即可
./Investigator m -p 测试项目2 -tyc -dl ./company.txt

//例如仅需要 搜索域名 爆破子域名
./Investigator m -p 测试项目2 -tyc -dl ./company.txt -sm
```


## Assets模块

//查看项目基本情况

`./Investigator -p xxx -show`

![](https://hexo-19989hexo-1233-1310773284.cos.ap-nanjing.myqcloud.com/20240514163451.png)

//搜索项目中的域名 - 倒序10条

`go run ./main.go a -p 测试项目2 -sd -num 10`

![image](assets/image-20240514163738-iuo120e.png)

//搜索上一次运行启发器新增的结果

`go run ./main.go a -p 测试项目2 -sd -num 10 -ls`

//获取10条未进行过端口扫描的ip

`go run ./main.go a -p 测试项目2  -num 10 -ips -nps`


# 使用实例

1.通过天眼查获取直接获取相关域名 进行 自动化 子域名扫描，Checkcdn后进行端口扫描并入库

`go run ./main.go m -p 测试项目2 -tyc -sc 中国移动 -sm -cd -n`

![](https://hexo-19989hexo-1233-1310773284.cos.ap-nanjing.myqcloud.com/20240514164358.png)

2.对公司名称进行精细化调整

例如 将某个单位的资产清单中的 公司名称 加入 company.txt

再通过 `go run ./main.go m -p 测试项目2 -tyc -dl ./company.txt -sm -cd -n` 进行再次查找

3.整理其他相关域名 ,通过域名再次进行 子域名扫描等

`go run ./main.go m -p 测试项目2 -sm -dl ./domain.txt -cd -n`

4.当资产稳定后 ，通过域名循环监测


# 完整参数

```text
Message
NAME:
   Investigator(侦查者) Message - 信息收集模块

USAGE:
   Investigator(侦查者) Message [command options]

OPTIONS:
   -p value, --project value       项目名称
   --tyc, --tianyancha             通过天眼查查找域名 (default: false)
   --sc value, --company value     查找的公司名称
   --sm, --SubdomainScan           进行子域名收集 (default: false)
   --cd, --CheckCdn                对子域名进行CheckCdn获取真实ip (default: false)
   --nb, --PortScan                使用naabu对子域名和ip进行端口扫描 (default: false)
   --pt value, --port value        指定扫描的端口
   --dl value, --DomainList value  tyc:根据公司名称列表批量获取域名 / Subfinder、Ksubdomain... 批量导入域名
   --help, -h                      show help

Assets
NAME:
   Investigator(侦查者) assets - 资产管理模块

USAGE:
   Investigator(侦查者) assets [command options]

OPTIONS:
   --cp, --CreatProject               创建新的项目 (default: false)
   -p value, --Projectname value      项目名称
   --show, --ShowProject              输出项目概况 (default: false)
   --pr value, --ProjectReadme value  项目备注
   --sd, --SearchDomain               搜索对应项目下的域名 (default: false)
   --ns, --NoSubdomainScan            查询未进行过子域名扫描的域名 (default: false)
   --ssd, --SearchSubdomain           搜索对应项目下的子域名 (default: false)
   --nip, --NoGetIp                   搜索未进行过CheckCdn、获取Ip的子域名 (default: false)
   --ips, --SearchIps                 搜索对应项目下的ip (default: false)
   --url, --SearchUrls                搜索对应项目下的url (default: false)
   --nps, --NoPortScan                搜索未进行过默认端口扫描的子域名/Ip (default: false)
   --naps, --NoallPortScan            搜索未进行过全端口扫描的子域名/Ip (default: false)
   --ls, --LastScan                   查询程序上次运行所获取的结果 (default: false)
   --num value, --DomainNum value     需要查询的条数,默认50条 (default: 50)
   --help, -h                         show help
```
