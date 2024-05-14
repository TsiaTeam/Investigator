package tyc

import (
	"encoding/json"
	"fmt"
	"github.com/go-resty/resty/v2"
	"strings"
)

func TycId(companyname string) int {
	client := resty.New()
	headers := map[string]string{
		"Content-Type":  "application/json",
		"Authorization": "0###oo34J0QgiddoUHQOSw-mT89z9Pjk###1709546034497###5171f75dd91f44a6a8f23b5d31092a39",
		"Version":       "TYC-XCX-WX",
	}
	Body := `{"sortType":0,"pageSize":20,"pageNum":1,"word":"%s","allowModifyQuery":1}`
	Body = fmt.Sprintf(Body, companyname)
	resp, err := client.R().SetHeaders(headers).SetBody(Body).Post("https://capi.tianyancha.com/cloud-tempest/app/searchCompany")
	if err != nil {
		fmt.Println("天眼查连接异常，请检查是否ip被封")
	}
	//fmt.Println(string(resp.Body()))

	var data map[string]interface{}
	err = json.Unmarshal(resp.Body(), &data)
	if err != nil {
		fmt.Println("天眼查返回结果有误，请检查是否ip被封")
	}

	//fmt.Println(data)
	if companyList, ok := data["data"].(map[string]interface{})["companyList"].([]interface{}); ok {
		for _, company := range companyList {
			companyData := company.(map[string]interface{})
			name := companyData["name"].(string)
			name = strings.ReplaceAll(name, "<em>", "")
			name = strings.ReplaceAll(name, "</em>", "")
			if name == companyname {
				id := companyData["id"].(float64)

				return int(id)
			}
		}
	}
	return -1
}

func TycSubdomain(CompanyId int) []string {
	var ymlist []string
	client := resty.New()
	URL := fmt.Sprintf("https://capi.tianyancha.com/cloud-intellectual-property/intellectualProperty/icpRecordList?id=%d&pageSize=100&pageNum=1", CompanyId)
	resp, err := client.R().Get(URL)
	if err != nil {
		fmt.Println("天眼查连接异常，请检查是否ip被封")
	}
	//fmt.Println("Response Status Code:", string(resp.Body()))
	var data map[string]interface{}
	err = json.Unmarshal(resp.Body(), &data)
	if err != nil {
		fmt.Println("天眼查返回结果有误，请检查是否ip被封")
	}
	if item, ok := data["data"].(map[string]interface{})["item"].([]interface{}); ok {
		for _, item := range item {
			itemData := item.(map[string]interface{})
			ym := itemData["ym"].(string)
			ymlist = append(ymlist, ym)
		}
	} else {
		return nil
	}
	return ymlist
}

func TycIdbatch(companyname string) int {
	client := resty.New()
	headers := map[string]string{
		"Content-Type":  "application/json",
		"Authorization": "0###oo34J0QgiddoUHQOSw-mT89z9Pjk###1709546034497###5171f75dd91f44a6a8f23b5d31092a39",
		"Version":       "TYC-XCX-WX",
	}
	Body := `{"sortType":0,"pageSize":20,"pageNum":1,"word":"%s","allowModifyQuery":1}`
	Body = fmt.Sprintf(Body, companyname)
	resp, err := client.R().SetHeaders(headers).SetBody(Body).Post("https://capi.tianyancha.com/cloud-tempest/app/searchCompany")
	if err != nil {
		fmt.Println("天眼查连接异常，请检查是否ip被封")
	}
	//fmt.Println(string(resp.Body()))

	var data map[string]interface{}
	err = json.Unmarshal(resp.Body(), &data)
	if err != nil {
		fmt.Println("天眼查返回结果有误，请检查是否ip被封")
	}

	//fmt.Println(data)
	if companyList, ok := data["data"].(map[string]interface{})["companyList"].([]interface{}); ok {
		for _, company := range companyList {
			companyData := company.(map[string]interface{})
			name := companyData["name"].(string)
			name = strings.ReplaceAll(name, "<em>", "")
			name = strings.ReplaceAll(name, "</em>", "")
			if name == companyname {
				id := companyData["id"].(float64)

				return int(id)
			}
		}
	}
	return -1
}

func TycSubdomainbatch(CompanyId int) []string {
	var ymlist []string
	client := resty.New()
	URL := fmt.Sprintf("https://capi.tianyancha.com/cloud-intellectual-property/intellectualProperty/icpRecordList?id=%d&pageSize=100&pageNum=1", CompanyId)
	resp, err := client.R().Get(URL)
	if err != nil {
		fmt.Println("天眼查连接异常，请检查是否ip被封")
	}
	//fmt.Println("Response Status Code:", string(resp.Body()))
	var data map[string]interface{}
	err = json.Unmarshal(resp.Body(), &data)
	if err != nil {
		fmt.Println("天眼查返回结果有误，请检查是否ip被封")
	}
	if item, ok := data["data"].(map[string]interface{})["item"].([]interface{}); ok {
		for _, item := range item {
			itemData := item.(map[string]interface{})
			ym := itemData["ym"].(string)
			ymlist = append(ymlist, ym)
		}
	} else {
		return nil
	}
	return ymlist
}
