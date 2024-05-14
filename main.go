package main

import (
	implementation "Investigator/Implementation"
	"Investigator/cmd"
	"os"
)

func main() {
	implementation.DataInit()
	//每次运行前删除ksubdomain配置文件，重新生成，扫描效果比较好
	if _, err := os.Stat("ksubdomain.yaml"); err == nil {
		err := os.Remove("ksubdomain.yaml")
		if err != nil {
		}
	}
	/////-------进入主程序逻辑-------///////
	cmd.Cmd()
	/////-------进入主程序逻辑-------///////

}
