package Dao

import (
	"database/sql"
	"fmt"
)

// InsertSubdomainsAndRelations 函数用于将子域名插入到 SubdomainAddresses 表，并将其与项目关联在 ProjectSubdomains 表中
// 同时返回成功插入的ip（已排除cdn）数量和重复的子域名数量
func InsertIpsAndRelations(db *sql.DB, ips []string, projectID int) (int, int, error) {
	// 开启数据库事务
	tx, err := db.Begin()
	if err != nil {
		return 0, 0, fmt.Errorf("error beginning transaction: %v", err)
	}
	defer tx.Rollback()

	// 插入子域名到 SubdomainAddresses 表
	stmtIp, err := tx.Prepare("INSERT OR IGNORE INTO IPsAddresses (ip_address) VALUES (?)")
	if err != nil {
		return 0, 0, fmt.Errorf("error preparing statement for IPsAddresses table: %v", err)
	}
	defer stmtIp.Close()

	// 记录成功插入的域名数量和重复的域名数量
	var insertedCount, duplicateCount int
	for _, ip := range ips {
		result, err := stmtIp.Exec(ip)
		if err != nil {
			return 0, 0, fmt.Errorf("error inserting domain into IPsAddresses table: %v", err)
		}
		rowsAffected, _ := result.RowsAffected()
		if rowsAffected > 0 {
			insertedCount++
		} else {
			duplicateCount++
		}
	}

	// 插入 domain_id 和 project_id 到 ProjectDomains 表
	stmtRelation, err := tx.Prepare("INSERT OR IGNORE INTO ProjectIPs (project_id, ip_id) VALUES (?, (SELECT ip_id FROM IPsAddresses WHERE ip_address = ?))")
	if err != nil {
		return 0, 0, fmt.Errorf("error preparing statement for IPsAddresses table: %v", err)
	}
	defer stmtRelation.Close()

	for _, ip := range ips {
		_, err := stmtRelation.Exec(projectID, ip)
		if err != nil {
			return 0, 0, fmt.Errorf("error inserting relation into ProjectIPs table: %v", err)
		}
	}

	// 提交事务
	err = tx.Commit()
	if err != nil {
		return 0, 0, fmt.Errorf("error committing transaction: %v", err)
	}

	return insertedCount, duplicateCount, nil
}

// GetIpsByProjectID 函数根据给定的项目ID查询对应的ip列表
func GetIpsByProjectID(db *sql.DB, projectID, limit int, scanned bool, portscan bool, allportscan bool) ([]string, error) {
	var domains []string

	// 准备 SQL 查询语句
	var query string
	if scanned {
		query = `
			SELECT da.ip_address
			FROM IPsAddresses da
			INNER JOIN ProjectIPs pd ON da.ip_id = pd.ip_id
			WHERE pd.project_id = ? AND da.scanned = 0
			ORDER BY da.ip_id DESC
			LIMIT ?;
		`
	} else if portscan {
		query = `
			SELECT da.ip_address
			FROM IPsAddresses da
			INNER JOIN ProjectIPs pd ON da.ip_id = pd.ip_id
			WHERE pd.project_id = ? AND da.portscan = 0
			ORDER BY da.ip_id DESC
			LIMIT ?;
		`
	} else if allportscan {
		query = `
			SELECT da.ip_address
			FROM IPsAddresses da
			INNER JOIN ProjectIPs pd ON da.ip_id = pd.ip_id
			WHERE pd.project_id = ? AND da.allportscan = 0
			ORDER BY da.ip_id DESC
			LIMIT ?;
		`
	} else {
		query = `
			SELECT da.ip_address
			FROM IPsAddresses da
			INNER JOIN ProjectIPs pd ON da.ip_id = pd.ip_id
			WHERE pd.project_id = ?
			ORDER BY da.ip_id DESC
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

// IncrementIpScannedByProjectID 函数接收一个项目ID，然后将该项目ID对应的ip的 scanned set为 1 表示不是最近一次运行结果
func IncrementIpScannedByProjectID(db *sql.DB, projectID int) error {
	// 准备 SQL 更新语句
	query := `
		UPDATE IPsAddresses 
		SET scanned = 1
		WHERE ip_id IN (
			SELECT ip_id FROM ProjectIPs WHERE project_id = ?
		);
	`

	// 执行更新
	_, err := db.Exec(query, projectID)
	if err != nil {
		return fmt.Errorf("error incrementing scanned by project ID: %v", err)
	}

	return nil
}

// IncrementIpPortScanCount 接收一个域名切片，将这些ip名在数据库中的 portscan 字段的值加 1
func IncrementIpPortScanCount(db *sql.DB, ips []string) error {
	// 开始事务
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %v", err)
	}

	// 准备 SQL 语句
	stmt, err := tx.Prepare("UPDATE IPsAddresses SET portscan = portscan + 1 WHERE ip_address = ?")
	if err != nil {
		tx.Rollback()
		return fmt.Errorf("failed to prepare statement: %v", err)
	}
	defer stmt.Close()

	// 执行 SQL 语句
	for _, ip := range ips {
		_, err := stmt.Exec(ip)
		if err != nil {
			tx.Rollback()
			return fmt.Errorf("failed to execute statement for domain %s: %v", ip, err)
		}
	}

	// 提交事务
	err = tx.Commit()
	if err != nil {
		return fmt.Errorf("failed to commit transaction: %v", err)
	}

	return nil
}

// IncrementIpAllPortScanCount 接收一个域名切片，将这些ip在数据库中的 allportscan 字段的值加 1
func IncrementIpAllPortScanCount(db *sql.DB, ips []string) error {
	// 开始事务
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %v", err)
	}

	// 准备 SQL 语句
	stmt, err := tx.Prepare("UPDATE IPsAddresses SET allportscan = allportscan + 1 WHERE ip_address = ?")
	if err != nil {
		tx.Rollback()
		return fmt.Errorf("failed to prepare statement: %v", err)
	}
	defer stmt.Close()

	// 执行 SQL 语句
	for _, ip := range ips {
		_, err := stmt.Exec(ip)
		if err != nil {
			tx.Rollback()
			return fmt.Errorf("failed to execute statement for domain %s: %v", ip, err)
		}
	}

	// 提交事务
	err = tx.Commit()
	if err != nil {
		return fmt.Errorf("failed to commit transaction: %v", err)
	}

	return nil
}
