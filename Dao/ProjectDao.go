package Dao

import (
	"database/sql"
	"fmt"
)

// CreateProject 在项目表中插入项目名称和备注
func CreateProject(db *sql.DB, projectName, projectRemark string) error {
	// 准备 SQL 语句
	sqlStatement := `INSERT INTO Projects (project_name, project_remark) VALUES (?, ?)`
	// 执行 SQL 语句
	_, err := db.Exec(sqlStatement, projectName, projectRemark)
	return err
}

// ShowProject 查询指定项目的域名、子域名、IP 和 URL 的数量
func ShowProject(db *sql.DB, projectID int) (domainCount, subdomainCount, ipCount, urlCount int, err error) {
	// 查询域名数量
	err = db.QueryRow("SELECT COUNT(*) FROM ProjectDomains WHERE project_id = ?", projectID).Scan(&domainCount)
	if err != nil {
		return 0, 0, 0, 0, fmt.Errorf("查询域名数量失败：%v", err)
	}

	// 查询子域名数量
	err = db.QueryRow("SELECT COUNT(*) FROM ProjectSubdomains WHERE project_id = ?", projectID).Scan(&subdomainCount)
	if err != nil {
		return 0, 0, 0, 0, fmt.Errorf("查询子域名数量失败：%v", err)
	}

	// 查询IP数量
	err = db.QueryRow("SELECT COUNT(*) FROM ProjectIPs WHERE project_id = ?", projectID).Scan(&ipCount)
	if err != nil {
		return 0, 0, 0, 0, fmt.Errorf("查询IP数量失败：%v", err)
	}

	// 查询URL数量
	err = db.QueryRow("SELECT COUNT(*) FROM ProjectURL WHERE project_id = ?", projectID).Scan(&urlCount)
	if err != nil {
		return 0, 0, 0, 0, fmt.Errorf("查询URL数量失败：%v", err)
	}

	return domainCount, subdomainCount, ipCount, urlCount, nil
}
