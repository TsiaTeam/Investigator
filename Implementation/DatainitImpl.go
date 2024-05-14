package implementation

import (
	"Investigator/Dao"
	"database/sql"
	"fmt"
	"os"

	_ "github.com/mattn/go-sqlite3"
)

func DataInit() {
	// 检查当前目录下是否存在 Investigator.db 文件
	dbPath := "Investigator.db"
	_, err := os.Stat(dbPath)
	if os.IsNotExist(err) {
		// 如果文件不存在，创建数据库
		db, err := sql.Open("sqlite3", dbPath)
		if err != nil {
			fmt.Println("Error opening database:", err)
			return
		}
		defer db.Close()
		//创建数据表
		Dao.DatainitDao(db)
		fmt.Println("首次运行项目，未检测到数据库文件，Investigator.db创建成功")
	}
}
