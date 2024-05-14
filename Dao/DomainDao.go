package Dao

import (
	"database/sql"
	"fmt"
)

// GetProjectIDByName 函数根据项目名称查询对应的项目ID并返回, 返回 insertedCount成功插入的条数, duplicateCount重复的条数
func GetProjectIDByName(db *sql.DB, projectName string) (int, error) {
	var projectID int

	// 准备 SQL 查询语句
	query := "SELECT project_id FROM Projects WHERE project_name = ?"

	// 执行查询
	err := db.QueryRow(query, projectName).Scan(&projectID)
	if err != nil {
		if err == sql.ErrNoRows {
			return 0, fmt.Errorf("project with name '%s' not found", projectName)
		}
		return 0, fmt.Errorf("error querying project ID: %v", err)
	}

	return projectID, nil
}

// InsertDomainsAndRelations 函数用于将域名插入到 DomainAddresses 表，并插入到 ProjectDomains 表中与给定项目关联
func InsertDomainsAndRelations(db *sql.DB, domains []string, projectID int) (int, int, error) {
	// 开启数据库事务
	tx, err := db.Begin()
	if err != nil {
		return 0, 0, fmt.Errorf("error beginning transaction: %v", err)
	}
	defer tx.Rollback()

	// 插入域名到 DomainAddresses 表
	stmtDomain, err := tx.Prepare("INSERT OR IGNORE INTO DomainAddresses (domain_address) VALUES (?)")
	if err != nil {
		return 0, 0, fmt.Errorf("error preparing statement for DomainAddresses table: %v", err)
	}
	defer stmtDomain.Close()

	// 记录成功插入的域名数量和重复的域名数量
	var insertedCount, duplicateCount int
	for _, domain := range domains {
		result, err := stmtDomain.Exec(domain)
		if err != nil {
			return 0, 0, fmt.Errorf("error inserting domain into DomainAddresses table: %v", err)
		}
		rowsAffected, _ := result.RowsAffected()
		if rowsAffected > 0 {
			insertedCount++
		} else {
			duplicateCount++
		}
	}

	// 插入 domain_id 和 project_id 到 ProjectDomains 表
	stmtRelation, err := tx.Prepare("INSERT OR IGNORE INTO ProjectDomains (project_id, domain_id) VALUES (?, (SELECT domain_id FROM DomainAddresses WHERE domain_address = ?))")
	if err != nil {
		return 0, 0, fmt.Errorf("error preparing statement for ProjectDomains table: %v", err)
	}
	defer stmtRelation.Close()

	for _, domain := range domains {
		_, err := stmtRelation.Exec(projectID, domain)
		if err != nil {
			return 0, 0, fmt.Errorf("error inserting relation into ProjectDomains table: %v", err)
		}
	}

	// 提交事务
	err = tx.Commit()
	if err != nil {
		return 0, 0, fmt.Errorf("error committing transaction: %v", err)
	}

	return insertedCount, duplicateCount, nil
}

// GetDomainsByProjectID 函数根据给定的项目ID查询对应的域名列表
func GetDomainsByProjectID(db *sql.DB, projectID, limit int, scanned bool, subdomain bool) ([]string, error) {
	var domains []string

	// 准备 SQL 查询语句
	var query string
	if scanned {
		query = `
			SELECT da.domain_address
			FROM DomainAddresses da
			INNER JOIN ProjectDomains pd ON da.domain_id = pd.domain_id
			WHERE pd.project_id = ? AND da.scanned = 0
			ORDER BY da.domain_id DESC
			LIMIT ?;
		`
	} else if subdomain {
		query = `
			SELECT da.domain_address
			FROM DomainAddresses da
			INNER JOIN ProjectDomains pd ON da.domain_id = pd.domain_id
			WHERE pd.project_id = ? AND da.subdomain = 0
			ORDER BY da.domain_id DESC
			LIMIT ?;
		`
	} else {
		query = `
			SELECT da.domain_address
			FROM DomainAddresses da
			INNER JOIN ProjectDomains pd ON da.domain_id = pd.domain_id
			WHERE pd.project_id = ?
			ORDER BY da.domain_id DESC
			LIMIT ?;
		`
	}

	// 执行查询
	rows, err := db.Query(query, projectID, limit)
	if err != nil {
		return nil, fmt.Errorf("error querying domains by project ID: %v", err)
	}
	defer rows.Close()

	// 遍历查询结果并将域名添加到列表中
	for rows.Next() {
		var domain string
		if err := rows.Scan(&domain); err != nil {
			return nil, fmt.Errorf("error scanning domain: %v", err)
		}
		domains = append(domains, domain)
	}

	// 检查查询过程中是否出现错误
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating over domains: %v", err)
	}

	return domains, nil
}

// IncrementScannedByProjectID 函数接收一个项目ID，然后将该项目ID对应的域名的 scanned set为 1 表示不是最近一次运行结果
func IncrementScannedByProjectID(db *sql.DB, projectID int) error {
	// 准备 SQL 更新语句
	query := `
		UPDATE DomainAddresses 
		SET scanned = 1
		WHERE domain_id IN (
			SELECT domain_id FROM ProjectDomains WHERE project_id = ?
		);
	`

	// 执行更新
	_, err := db.Exec(query, projectID)
	if err != nil {
		return fmt.Errorf("error incrementing scanned by project ID: %v", err)
	}

	return nil
}

// IncrementSubdomainCount 接收一个域名切片，将这些域名在数据库中的 subdomain 字段的值加 1，用于记录已经扫过子域名的域名
func IncrementSubdomainCount(db *sql.DB, domains []string) error {
	// 开始事务
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %v", err)
	}

	// 准备 SQL 语句
	stmt, err := tx.Prepare("UPDATE DomainAddresses SET subdomain = subdomain + 1 WHERE domain_address = ?")
	if err != nil {
		tx.Rollback()
		return fmt.Errorf("failed to prepare statement: %v", err)
	}
	defer stmt.Close()

	// 执行 SQL 语句
	for _, domain := range domains {
		_, err := stmt.Exec(domain)
		if err != nil {
			tx.Rollback()
			return fmt.Errorf("failed to execute statement for domain %s: %v", domain, err)
		}
	}

	// 提交事务
	err = tx.Commit()
	if err != nil {
		return fmt.Errorf("failed to commit transaction: %v", err)
	}

	return nil
}
