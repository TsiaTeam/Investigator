package implementation

import (
	"Investigator/Dao"
	"database/sql"
	"fmt"
)

// 创建项目
func CreateProject(db *sql.DB, projectName, projectRemark string) {
	err := Dao.CreateProject(db, projectName, projectRemark)
	if err != nil {
		fmt.Println("项目名称已存在", err)
		// 在这里可以根据需要进行错误处理，比如记录日志、返回错误信息给调用方等
	} else {
		fmt.Println(projectName + "创建成功")
	}
}
