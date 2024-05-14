package Naabu

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/projectdiscovery/naabu/v2/pkg/result"
	"github.com/projectdiscovery/naabu/v2/pkg/runner"
)

func removeIPsWithManyOpenPorts(ipPortList []string, threshold int) []string {
	ipCount := make(map[string]int)

	// 统计每个IP的开放端口数量
	for _, ipPort := range ipPortList {
		ip := strings.Split(ipPort, ":")[0]
		ipCount[ip]++
	}

	// 删除开放端口数量超过阈值的IP
	filteredList := []string{}
	for _, ipPort := range ipPortList {
		ip := strings.Split(ipPort, ":")[0]
		if ipCount[ip] <= threshold {
			filteredList = append(filteredList, ipPort)
		}
	}

	return filteredList
}

func Runner(iplist []string, ports string) []string {
	var openPorts []string

	options := runner.Options{
		Host:              iplist,
		ScanType:          "s",
		Timeout:           3000,
		SkipHostDiscovery: false,
		Rate:              600,
		ExcludeCDN:        true,
		OnResult: func(hr *result.HostResult) {
			for _, port := range hr.Ports {
				openPorts = append(openPorts, fmt.Sprintf("%s:%d", hr.Host, port.Port))
			}
		},
		Ports: ports,
	}

	naabuRunner, err := runner.NewRunner(&options)
	if err != nil {
		log.Fatal(err)
	}
	defer naabuRunner.Close()

	// 创建一个后台上下文并传递给 RunEnumeration() 函数
	ctx := context.Background()
	naabuRunner.RunEnumeration(ctx)

	//删除开放端口大于600的结果，过滤脏数据
	resultipport := removeIPsWithManyOpenPorts(openPorts, 600)
	return resultipport
}
