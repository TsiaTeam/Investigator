package Dao

import (
	"database/sql"
	"fmt"
)

// InsertUrlsAndRelations 函数用于将URL插入到 UrlsAddresses 表，并将其与项目关联在 ProjectUrls 表中
// 同时返回成功插入的url（包括子域名端口扫描和ip端口扫描结果）数量和重复的URL数量
func InsertUrlsAndRelations(db *sql.DB, urls []string, projectID int) (int, int, error) {
	// 开启数据库事务
	tx, err := db.Begin()
	if err != nil {
		return 0, 0, fmt.Errorf("error beginning transaction: %v", err)
	}
	defer tx.Rollback()

	// 插入URl到 URLAddresses 表
	stmtIp, err := tx.Prepare("INSERT OR IGNORE INTO URLAddresses (url_address) VALUES (?)")
	if err != nil {
		return 0, 0, fmt.Errorf("error preparing statement for URLAddresses table: %v", err)
	}
	defer stmtIp.Close()

	// 记录成功插入的URl数量和重复的URL数量
	var insertedCount, duplicateCount int
	for _, url := range urls {
		result, err := stmtIp.Exec(url)
		if err != nil {
			return 0, 0, fmt.Errorf("error inserting domain into URLAddresses table: %v", err)
		}
		rowsAffected, _ := result.RowsAffected()
		if rowsAffected > 0 {
			insertedCount++
		} else {
			duplicateCount++
		}
	}

	// 插入 url_id 和 project_id 到 ProjectUrls 表
	stmtRelation, err := tx.Prepare("INSERT OR IGNORE INTO ProjectURl (project_id, url_id) VALUES (?, (SELECT url_id FROM URLAddresses WHERE url_address = ?))")
	if err != nil {
		return 0, 0, fmt.Errorf("error preparing statement for URLAddresses table: %v", err)
	}
	defer stmtRelation.Close()

	for _, url := range urls {
		_, err := stmtRelation.Exec(projectID, url)
		if err != nil {
			return 0, 0, fmt.Errorf("error inserting relation into ProjectURl table: %v", err)
		}
	}

	// 提交事务
	err = tx.Commit()
	if err != nil {
		return 0, 0, fmt.Errorf("error committing transaction: %v", err)
	}

	return insertedCount, duplicateCount, nil
}

// IncrementUrlScannedByProjectID 函数接收一个项目ID，然后将该项目ID对应的ip的 scanned set为 1 表示不是最近一次运行结果
func IncrementUrlScannedByProjectID(db *sql.DB, projectID int) error {
	// 准备 SQL 更新语句
	query := `
		UPDATE URLAddresses 
		SET scanned = 1
		WHERE url_id IN (
			SELECT url_id FROM ProjectIPs WHERE project_id = ?
		);
	`

	// 执行更新
	_, err := db.Exec(query, projectID)
	if err != nil {
		return fmt.Errorf("error incrementing scanned by project ID: %v", err)
	}

	return nil
}

// GetUrlsByProjectID 函数根据给定的项目ID查询对应的ip列表
func GetUrlsByProjectID(db *sql.DB, projectID, limit int, scanned bool) ([]string, error) {
	var domains []string

	// 准备 SQL 查询语句
	var query string
	if scanned {
		query = `
			SELECT da.url_address
			FROM URLAddresses da
			INNER JOIN ProjectURL pd ON da.url_id = pd.url_id
			WHERE pd.project_id = ? AND da.scanned = 0
			ORDER BY da.url_id DESC
			LIMIT ?;
		`
	} else {
		query = `
			SELECT da.url_address
			FROM URLAddresses da
			INNER JOIN ProjectURL pd ON da.url_id = pd.url_id
			WHERE pd.project_id = ?
			ORDER BY da.url_id DESC
			LIMIT ?;
		`
	}

	// 执行查询
	rows, err := db.Query(query, projectID, limit)
	if err != nil {
		return nil, fmt.Errorf("error querying subdomains by project ID: %v", err)
	}
	defer rows.Close()

	// 遍历查询结果并将域名添加到列表中
	for rows.Next() {
		var domain string
		if err := rows.Scan(&domain); err != nil {
			return nil, fmt.Errorf("error scanning subdomain: %v", err)
		}
		domains = append(domains, domain)
	}

	// 检查查询过程中是否出现错误
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating over subdomains: %v", err)
	}

	return domains, nil
}
