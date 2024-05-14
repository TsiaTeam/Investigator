package implementation

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"errors"
	"fmt"
	"io/ioutil"
	"net/http"
	"regexp"
	"strings"
)

// 获取项目列表，返回项目id和项目名称
func FetchCompanies() (map[string]string, error) {
	// Define the request body
	requestBody := `------WebKitFormBoundaryr4LaUCLwgKjnytrq
Content-Disposition: form-data; name="ajax"

1
------WebKitFormBoundaryr4LaUCLwgKjnytrq
Content-Disposition: form-data; name="name"


------WebKitFormBoundaryr4LaUCLwgKjnytrq
Content-Disposition: form-data; name="sort"

1
------WebKitFormBoundaryr4LaUCLwgKjnytrq--`

	// Define the request
	req, err := http.NewRequest("POST", "https://www.butian.net/Reward/corps", bytes.NewBuffer([]byte(requestBody)))
	if err != nil {
		return nil, err
	}

	// Set request headers
	req.Header.Set("Content-Type", "multipart/form-data; boundary=----WebKitFormBoundaryr4LaUCLwgKjnytrq")
	req.Header.Set("Sec-Ch-Ua", "\"Chromium\";v=\"124\", \"Google Chrome\";v=\"124\", \"Not-A.Brand\";v=\"99\"")
	req.Header.Set("Sec-Fetch-Site", "same-origin")
	req.Header.Set("Priority", "u=1, i")
	req.Header.Set("Accept", "application/json, text/plain, */*")
	req.Header.Set("Sec-Ch-Ua-Platform", "\"macOS\"")
	req.Header.Set("Sec-Fetch-Mode", "cors")
	req.Header.Set("Accept-Encoding", "gzip, deflate, br")
	req.Header.Set("Accept-Language", "zh-CN,zh;q=0.9")
	req.Header.Set("Sec-Ch-Ua-Mobile", "?0")
	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.0.0 Safari/537.36")
	req.Header.Set("Origin", "https://www.butian.net")
	req.Header.Set("Sec-Fetch-Dest", "empty")
	req.Header.Set("Referer", "https://www.butian.net/Reward/plan/2")
	req.Header.Set("Connection", "close")

	// Make the request using the default http.Client
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	// Read response body
	respBody, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	// 解压缩响应体
	uncompressedBody, err := decompressGzip(respBody)
	if err != nil {
		return nil, err
	}

	// Unmarshal response JSON
	var responseData map[string]interface{}
	err = json.Unmarshal(uncompressedBody, &responseData)
	if err != nil {
		return nil, err
	}

	// Extract company IDs and names
	companies := make(map[string]string)
	if responseData["status"].(float64) == 1 {
		for _, company := range responseData["data"].(map[string]interface{})["list"].([]interface{}) {
			companyData := company.(map[string]interface{})
			companies[companyData["company_id"].(string)] = decodeUnicode(companyData["company_name"].(string))
		}
	}

	return companies, nil
}

// GetBtassets 根据项目ID从特定端点获取资产信息并按类型分类
func GetBtassets(companyID string) (map[string]map[string][]string, error) {
	// 构造请求
	req, err := http.NewRequest("GET", fmt.Sprintf("https://www.butian.net/Company/Info/assetRange?ajax=1&company_id=%s", companyID), nil)
	if err != nil {
		return nil, err
	}

	// 设置请求头
	req.Header.Set("Cookie", "UM_distinctid=18deac7db4b131f-0c097e8c91eb4a-1d525637-16a7f0-18deac7db4c22f2; wzws_sessionid=gTdmNDM5NYAxMTIuNjYuMzMuMjaCYmE1MjQ0oGY4Nlk=; PHPSESSID=afhto4dmqvciu7k8ulmtsf02m6; __btu__=5c51ad5f19518d3c051309f22a610e625f79dff9; __btc__=e6d257aeb68e346f072b45ca5771325c2e251653; __btuc__=367da48fbb911fe6f303c2b9354096b5bef0a06f; _currentUrl_=%2FMessage")
	req.Header.Set("Sec-Ch-Ua", "\"Chromium\";v=\"124\", \"Google Chrome\";v=\"124\", \"Not-A.Brand\";v=\"99\"")
	req.Header.Set("Sec-Fetch-Site", "same-origin")
	req.Header.Set("Priority", "u=1, i")
	req.Header.Set("Accept", "application/json, text/plain, */*")
	req.Header.Set("Sec-Ch-Ua-Platform", "\"macOS\"")
	req.Header.Set("Sec-Fetch-Mode", "cors")
	req.Header.Set("Accept-Encoding", "gzip, deflate, br")
	req.Header.Set("Accept-Language", "zh-CN,zh;q=0.9")
	req.Header.Set("Sec-Ch-Ua-Mobile", "?0")
	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.0.0 Safari/537.36")
	req.Header.Set("Origin", "https://www.butian.net")
	req.Header.Set("Sec-Fetch-Dest", "empty")
	req.Header.Set("Referer", "https://www.butian.net/Company/64103")
	req.Header.Set("Connection", "close")

	// 发送请求
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	// 读取响应体
	respBody, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	// 解压缩响应体
	uncompressedBody, err := decompressGzip(respBody)
	if err != nil {
		return nil, err
	}

	// 解析 JSON 响应
	var responseData map[string]interface{}
	err = json.Unmarshal(uncompressedBody, &responseData)
	if err != nil {
		return nil, err
	}

	// 解析资产信息并按类型分类
	assets := make(map[string]map[string][]string)
	testAssets, ok := responseData["data"].(map[string]interface{})["test_assets"].(map[string]interface{})
	if !ok {
		return nil, errors.New("test_assets字段不存在或不是map类型")
	}

	for assetType, assetInfo := range testAssets {
		// 跳过不需要的分类
		if assetType == "其他" {
			continue
		}

		assets[assetType] = make(map[string][]string)
		systemAssets := assetInfo.([]interface{})
		for _, systemAsset := range systemAssets {
			systemAssetMap := systemAsset.(map[string]interface{})

			var systemName string
			if assetType == "域名" {
				systemName = systemAssetMap["content"].(string)
				// 去除域名开头的 *
				if strings.HasPrefix(systemName, "*.") {
					systemName = systemName[2:]
				}
			} else {
				systemName = systemAssetMap["system_name"].(string)
			}

			// 如果系统名称已经存在，则跳过
			if _, ok := assets[assetType][systemName]; ok {
				continue
			}

			// 将系统名称添加到相应类型的map中
			assets[assetType][systemName] = []string{}
		}
	}

	return assets, nil
}

// 将Unicode编码字符解码为汉字
func decodeUnicode(s string) string {
	var buf bytes.Buffer
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i < len(s)-1 && s[i+1] == 'u' {
			var r rune
			fmt.Sscanf(s[i+2:i+6], "%04x", &r)
			buf.WriteRune(r)
			i += 5
		} else {
			buf.WriteByte(s[i])
		}
	}
	return buf.String()
}

// 解压缩函数
func decompressGzip(data []byte) ([]byte, error) {
	reader := bytes.NewReader(data)
	gzReader, err := gzip.NewReader(reader)
	if err != nil {
		return nil, err
	}
	defer gzReader.Close()

	uncompressedData, err := ioutil.ReadAll(gzReader)
	if err != nil {
		return nil, err
	}

	return uncompressedData, nil
}

// 处理结果生成新的map
// 处理域名函数，添加处理空格逻辑
func ProcessDomains(data map[string]interface{}) map[string]interface{} {
	// 创建一个新的映射，用于存储处理后的数据
	result := make(map[string]interface{})

	// 遍历原始映射中的每个键值对
	for key, value := range data {
		// 检查是否存在 "域名" 这个键，并且值的类型是 map[string][]string
		if key == "域名" {
			if domainMap, ok := value.(map[string][]string); ok {
				// 创建一个新的子映射，用于存储处理后的键值对
				tempMap := make(map[string][]string)
				urlMap := make(map[string][]string) // 用于存储URL的子映射

				// 遍历 "域名" 下的子映射中的每个键值对
				for subKey, subValue := range domainMap {
					// 检查是否为URL
					if strings.HasPrefix(subKey, "http://") || strings.HasPrefix(subKey, "https://") {
						// 将URL添加到URL子映射中
						urlMap[subKey] = subValue
					} else {
						// 检查是否存在多个域名
						if strings.Contains(subKey, "、") {
							// 分割域名中的多个子域名
							subDomains := strings.Split(subKey, "、")

							// 处理每个子域名
							for _, subDomain := range subDomains {
								// 去除可能存在的通配符和中文汉字
								cleanedDomain := CleanDomain(subDomain)
								// 将处理后的子域名添加到临时映射中
								tempMap[cleanedDomain] = subValue
							}
						} else if strings.Contains(subKey, ",") {
							// 空格分割多个域名的情况
							subDomains := strings.Split(subKey, ",")

							// 处理每个子域名
							for _, subDomain := range subDomains {
								// 去除可能存在的通配符和中文汉字
								cleanedDomain := CleanDomain(subDomain)
								// 将处理后的子域名添加到临时映射中
								tempMap[cleanedDomain] = subValue
							}
						} else {
							// 去除可能存在的通配符和中文汉字
							cleanedDomain := CleanDomain(subKey)
							// 添加单个域名到临时映射中
							tempMap[cleanedDomain] = subValue
						}
					}
				}

				// 将URL子映射添加到结果映射中
				result["URL"] = urlMap
				// 将处理后的子映射添加到结果映射中
				result[key] = tempMap
			}
		} else {
			// 其他键直接复制到结果映射中
			result[key] = value
		}
	}

	// 返回处理后的结果映射
	return result
}

// 去除通配符、中文汉字和括号内容的函数
func CleanDomain(domain string) string {
	// 使用正则表达式去除可能存在的通配符和中文汉字，但保留除了 * 外的其他字符和点号
	reg := regexp.MustCompile(`\*+(?:\.)?|\p{Han}+`)
	domain = reg.ReplaceAllString(domain, "")

	// 使用正则表达式去除中文括号及其内容
	reg = regexp.MustCompile(`（[^）]*）`)
	domain = reg.ReplaceAllString(domain, "")

	// 使用正则表达式去除括号及其内容
	reg = regexp.MustCompile(`\([^)]*\)`)
	return reg.ReplaceAllString(domain, "")
}
