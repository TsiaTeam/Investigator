package Subfinder

import (
	"bytes"
	"context"
	"github.com/projectdiscovery/subfinder/v2/pkg/runner"
	"io"
	"log"
	"strings"
	"sync"
	"time"
)

// multiThreadedEnumeration 使用Subfinder多线程枚举子域名
func MultiThreadedEnumeration(domains []string, subfinder *runner.Runner, output *bytes.Buffer, threads int, printTime bool) {
	startTime := time.Now()

	// 控制并发数的通道
	semaphore := make(chan struct{}, threads)
	var wg sync.WaitGroup

	// 枚举每个域名
	for _, domain := range domains {
		wg.Add(1)
		semaphore <- struct{}{} // 获取信号量

		go func(domain string) {
			defer wg.Done()
			defer func() { <-semaphore }() // 释放信号量

			// 在上下文中执行子域名枚举操作
			if err := subfinder.EnumerateSingleDomainWithCtx(context.Background(), domain, []io.Writer{output}); err != nil {
				log.Printf("failed to enumerate domain %s: %v", domain, err)
				return
			}
		}(domain)
	}

	// 等待所有 goroutine 完成
	wg.Wait()

	if printTime {
		duration := time.Since(startTime)
		log.Printf("Execution time: %s", duration)
	}
}

func processSubdomain(output *bytes.Buffer) []string {
	subdomainlist := []string{}
	lines := strings.Split(output.String(), "\n")
	for _, line := range lines {
		subdomain := strings.TrimSpace(line)
		if subdomain != "" {
			subdomainlist = append(subdomainlist, subdomain)
		}
	}
	return subdomainlist
}

func Runner(domains []string) []string {
	var subdomainlist []string
	// 创建一个 Options 结构体实例来设置配置选项
	subfinderOpts := &runner.Options{
		Threads:            10, // 线程数
		Timeout:            3,  // 超时时间
		MaxEnumerationTime: 10, // 最大枚举时间 // 指定配置文件的路径
	}

	// 禁用日志中的时间戳 / 配置日志记录器
	log.SetFlags(0)

	// 创建一个 subfinder 实例
	subfinder, err := runner.NewRunner(subfinderOpts)
	if err != nil {
		log.Fatalf("failed to create subfinder runner: %v", err)
	}

	// 创建一个输出缓冲区
	output := &bytes.Buffer{}

	// 使用多线程枚举子域名
	MultiThreadedEnumeration(domains, subfinder, output, 3, true)

	// 打印输出
	log.Println(output.String())
	subdomainlist = processSubdomain(output)
	return subdomainlist
}
