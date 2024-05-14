package implementation

import (
	"bufio"
	"bytes"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"
)

// 创建一个全局切片用于存储域名
var TycdomainList []string
var selectedName string
var input = ""
var ResultName = "" // 保存公司名称

// 定义全局的map变量
var globalMap = make(map[string]string)
var domainlist []string

func SearchCompany(companyName string) map[string]int {
	url := "https://capi.tianyancha.com/cloud-tempest/app/searchCompany"

	// 准备要发送的 JSON 数据
	jsonStr := []byte(fmt.Sprintf(`{"sortType":0,"pageSize":25,"pageNum":1,"word":"%s","allowModifyQuery":1}`, companyName))

	// 创建 HTTP 请求
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonStr))
	if err != nil {
		fmt.Println("Error creating request:", err)
		return nil
	}

	// 设置请求头
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Xweb_xhr", "1")
	req.Header.Set("User-Agent", "Mozilla/5.0")
	req.Header.Set("Version", "TYC-XCX-WX")

	// 忽略证书验证
	tr := &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
	}

	// 发送请求并获取响应
	client := &http.Client{Transport: tr}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Println("Error sending request:", err)
		return nil
	}
	defer resp.Body.Close()

	// 读取响应内容
	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		fmt.Println("Error reading response:", err)
		return nil
	}

	// 解析JSON响应
	var response map[string]interface{}
	err = json.Unmarshal(body, &response)
	if err != nil {
		fmt.Println("Error parsing JSON:", err)
		return nil
	}

	// 创建一个 map 用于存储名称和 ID 的对应关系
	nameIDMap := make(map[string]int)

	// 提取所有"id"字段的值并打印
	if companyList, ok := response["data"].(map[string]interface{})["companyList"].([]interface{}); ok {
		for _, company := range companyList {
			if id, ok := company.(map[string]interface{})["id"].(float64); ok {
				if name, ok := company.(map[string]interface{})["name"].(string); ok {
					// 移除 <em> 标签
					re := regexp.MustCompile(`<[^>]*>`)
					name = re.ReplaceAllString(name, "")
					nameIDMap[name] = int(id)
				}
			}
		}
	}

	// 打印所有公司名称
	i := 1
	var companyNames []string
	for name := range nameIDMap {
		companyNames = append(companyNames, name)
		fmt.Printf("%d. %s\n", i, name)
		i++
	}

	// 交互式选择
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("请输入要选择的公司名称的序号或输入'all'：")
	input, _ = reader.ReadString('\n')
	input = strings.TrimSpace(input)
	if input == "all" {
		// 循环传入 PrintCompanyNames 函数并输出结果
		fmt.Println("\n\n正在获取天眼查结果\n")

	} else {
		// 根据用户输入的序号选择要传入的值
		index, err := strconv.Atoi(input)
		if err == nil && index > 0 && index <= len(companyNames) {
			selectedName = companyNames[index-1]
			ResultName = selectedName // 设置结果名称
		} else {
			fmt.Println("无效的输入")
		}
	}

	return nameIDMap
}

// 根据id查找域名
func PrintCompanyNames(companyName string) []string {
	ResultName = companyName
	nameIDMap := SearchCompany(companyName)
	if input == "all" {

		// 获取所有ID
		ids := make([]int, 0, len(nameIDMap))
		for _, id := range nameIDMap {
			ids = append(ids, id)
		}
		// 调用getAndPrintDomainInfo函数
		getAndPrintDomainInfo(ids)
	} else {
		id, ok := nameIDMap[selectedName]
		if ok {
			getAndPrintDomainInfo([]int{id})
		} else {
			fmt.Println("未找到选择的公司名称")
		}
	}
	return domainlist
}

// 将结果写入全局map
func getAndPrintDomainInfo(ids []int) {
	for _, id := range ids {
		url := fmt.Sprintf("https://capi.tianyancha.com/cloud-intellectual-property/intellectualProperty/icpRecordList?id=%d&pageSize=100&pageNum=1", id)

		// 创建 HTTP 请求
		req, err := http.NewRequest("GET", url, nil)
		if err != nil {
			fmt.Println("Error creating request:", err)
			return
		}

		// 设置请求头
		req.Header.Set("Xweb_xhr", "1")
		req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/107.0.0.0 Safari/537.36 MicroMessenger/6.8.0(0x16080000) NetType/WIFI MiniProgramEnv/Mac MacWechat/WMPF MacWechat/3.8.6(0x13080610) XWEB/1156")
		req.Header.Set("Version", "TYC-XCX-WX")

		// 忽略证书验证
		tr := &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		}

		// 发送请求并获取响应
		client := &http.Client{Transport: tr}
		resp, err := client.Do(req)
		if err != nil {
			fmt.Println("Error sending request:", err)
			return
		}
		defer resp.Body.Close()

		// 读取响应内容
		body, err := ioutil.ReadAll(resp.Body)
		if err != nil {
			fmt.Println("Error reading response:", err)
			return
		}

		// 解析JSON响应
		var response map[string]interface{}
		err = json.Unmarshal(body, &response)
		if err != nil {
			fmt.Println("Error parsing JSON:", err)
			return
		}

		// 提取所有"ym"字段的值并打印
		if data, ok := response["data"].(map[string]interface{}); ok {
			if items, ok := data["item"].([]interface{}); ok {
				for _, item := range items {
					if ym, ok := item.(map[string]interface{})["ym"].(string); ok {
						TycdomainList = append(TycdomainList, ym)
						fmt.Println(ym)
						// 将结果写入全局map
						globalMap[ym] = ym
						domainlist = append(domainlist, ym)
						// 将结果写入文件
						//saveResultToFile(companyName, ym)
					}
				}
			}
		}
	}
}
