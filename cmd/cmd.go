package cmd

import (
	"Investigator/configuration"
	"fmt"
	"os"

	"github.com/urfave/cli/v2"
)

func Cmd() {
	app := &cli.App{
		Name:    configuration.AppName,
		Version: configuration.Version,
		Usage:   configuration.Description,
		Commands: []*cli.Command{
			Assets,
			Message,
		},
	}

	err := app.Run(os.Args)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
	}
}

func showHelpMessage() {
	fmt.Println("请使用 -h 或 --help 参数查看帮助文档")
}
