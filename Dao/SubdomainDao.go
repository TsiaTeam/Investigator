package Dao

import (
	"database/sql"
	"fmt"
)

// InsertSubdomainsAndRelations 函数用于将子域名插入到 SubdomainAddresses 表，并将其与项目关联在 ProjectSubdomains 表中
// 同时返回成功插入的子域名数量和重复的子域名数量
func InsertSubDomainsAndRelations(db *sql.DB, subdomains []string, projectID int) (int, int, error) {
	// 开启数据库事务
	tx, err := db.Begin()
	if err != nil {
		return 0, 0, fmt.Errorf("error beginning transaction: %v", err)
	}
	defer tx.Rollback()

	// 插入子域名到 SubdomainAddresses 表
	stmtSubDomain, err := tx.Prepare("INSERT OR IGNORE INTO SubdomainAddresses (subdomain_address) VALUES (?)")
	if err != nil {
		return 0, 0, fmt.Errorf("error preparing statement for SubdomainAddresses table: %v", err)
	}
	defer stmtSubDomain.Close()

	// 记录成功插入的域名数量和重复的域名数量
	var insertedCount, duplicateCount int
	for _, subdomain := range subdomains {
		result, err := stmtSubDomain.Exec(subdomain)
		if err != nil {
			return 0, 0, fmt.Errorf("error inserting domain into SubdomainAddresses table: %v", err)
		}
		rowsAffected, _ := result.RowsAffected()
		if rowsAffected > 0 {
			insertedCount++
		} else {
			duplicateCount++
		}
	}

	// 插入 domain_id 和 project_id 到 ProjectDomains 表
	stmtRelation, err := tx.Prepare("INSERT OR IGNORE INTO ProjectSubdomains (project_id, subdomain_id) VALUES (?, (SELECT subdomain_id FROM SubdomainAddresses WHERE subdomain_address = ?))")
	if err != nil {
		return 0, 0, fmt.Errorf("error preparing statement for ProjectDomains table: %v", err)
	}
	defer stmtRelation.Close()

	for _, subdomain := range subdomains {
		_, err := stmtRelation.Exec(projectID, subdomain)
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

// GetSubDomainsByProjectID 函数根据给定的项目ID查询对应的子域名列表
func GetSubDomainsByProjectID(db *sql.DB, projectID, limit int, scanned bool, getip bool, portscan bool, allportscan bool) ([]string, error) {
	var domains []string

	// 准备 SQL 查询语句
	var query string
	if scanned {
		query = `
			SELECT da.subdomain_address
			FROM SubdomainAddresses da
			INNER JOIN ProjectSubdomains pd ON da.subdomain_id = pd.subdomain_id
			WHERE pd.project_id = ? AND da.scanned = 0
			ORDER BY da.subdomain_id DESC
			LIMIT ?;
		`
	} else if getip {
		query = `
			SELECT da.subdomain_address
			FROM SubdomainAddresses da
			INNER JOIN ProjectSubdomains pd ON da.subdomain_id = pd.subdomain_id
			WHERE pd.project_id = ? AND da.getip = 0
			ORDER BY da.subdomain_id DESC
			LIMIT ?;
		`
	} else if portscan {
		query = `
			SELECT da.subdomain_address
			FROM SubdomainAddresses da
			INNER JOIN ProjectSubdomains pd ON da.subdomain_id = pd.subdomain_id
			WHERE pd.project_id = ? AND da.portscan = 0
			ORDER BY da.subdomain_id DESC
			LIMIT ?;
		`
	} else if allportscan {
		query = `
			SELECT da.subdomain_address
			FROM SubdomainAddresses da
			INNER JOIN ProjectSubdomains pd ON da.subdomain_id = pd.subdomain_id
			WHERE pd.project_id = ? AND da.allportscan = 0
			ORDER BY da.subdomain_id DESC
			LIMIT ?;
		`
	} else {
		query = `
			SELECT da.subdomain_address
			FROM SubdomainAddresses da
			INNER JOIN ProjectSubdomains pd ON da.subdomain_id = pd.subdomain_id
			WHERE pd.project_id = ?
			ORDER BY da.subdomain_id DESC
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

// 设置标识符号，判断子域名经过哪些处理
// IncrementScannedByProjectID 函数接收一个项目ID，然后将该项目ID对应的域名的 scanned set为 1 表示不是最近一次运行结果
func IncrementSubdomainScannedByProjectID(db *sql.DB, projectID int) error {
	// 准备 SQL 更新语句
	query := `
		UPDATE SubdomainAddresses 
		SET scanned = 1
		WHERE domain_id IN (
			SELECT subdomain_id FROM ProjectSubdomains WHERE project_id = ?
		);
	`

	// 执行更新
	_, err := db.Exec(query, projectID)
	if err != nil {
		return fmt.Errorf("error incrementing scanned by project ID: %v", err)
	}

	return nil
}

// IncrementCheckipCount 接收一个域名切片，将这些子域名在数据库中的 check 字段的值加 1，用于记录已经checkcdn获取ip的子域名
func IncrementCheckipCount(db *sql.DB, subdomains []string) error {
	// 开始事务
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %v", err)
	}

	// 准备 SQL 语句
	stmt, err := tx.Prepare("UPDATE SubdomainAddresses SET getip = getip + 1 WHERE subdomain_address = ?")
	if err != nil {
		tx.Rollback()
		return fmt.Errorf("failed to prepare statement: %v", err)
	}
	defer stmt.Close()

	// 执行 SQL 语句
	for _, domain := range subdomains {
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

// IncrementSubdomainPortScanCount 接收一个域名切片，将这些子域名在数据库中的 portscan 字段的值加1
func IncrementSubdomainPortScanCount(db *sql.DB, subdomains []string) error {
	// 开始事务
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %v", err)
	}

	// 准备 SQL 语句
	stmt, err := tx.Prepare("UPDATE SubdomainAddresses SET portscan = portscan + 1 WHERE subdomain_address = ?")
	if err != nil {
		tx.Rollback()
		return fmt.Errorf("failed to prepare statement: %v", err)
	}
	defer stmt.Close()

	// 执行 SQL 语句
	for _, domain := range subdomains {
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

// IncrementSubdomainAllPortScanCount 接收一个域名切片，将这些子域名在数据库中的 allportscan 字段的值加 1
func IncrementSubdomainAllPortScanCount(db *sql.DB, subdomains []string) error {
	// 开始事务
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %v", err)
	}

	// 准备 SQL 语句
	stmt, err := tx.Prepare("UPDATE SubdomainAddresses SET allportscan = allportscan + 1 WHERE subdomain_address = ?")
	if err != nil {
		tx.Rollback()
		return fmt.Errorf("failed to prepare statement: %v", err)
	}
	defer stmt.Close()

	// 执行 SQL 语句
	for _, domain := range subdomains {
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
