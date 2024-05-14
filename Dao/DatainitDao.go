package Dao

import (
	"database/sql"
	"fmt"
)

func DatainitDao(db *sql.DB) {
	// 创建Projects表
	_, err := db.Exec(`CREATE TABLE IF NOT EXISTS Projects (
            project_id INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,
            project_name TEXT UNIQUE,
            project_remark TEXT
        )`)
	if err != nil {
		fmt.Println("Error creating Projects table:", err)
		return
	}

	// 创建DomainAddresses表
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS DomainAddresses (
            domain_id INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,
            domain_address TEXT UNIQUE,
            subdomain INTEGER DEFAULT 0,
            scanned INTEGER DEFAULT 0
        )`)
	if err != nil {
		fmt.Println("Error creating DomainAddresses table:", err)
		return
	}

	// 创建ProjectDomains表
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS ProjectDomains (
            project_id INTEGER NOT NULL,
            domain_id INTEGER NOT NULL UNIQUE,
            FOREIGN KEY(project_id) REFERENCES Projects(project_id),
            FOREIGN KEY(domain_id) REFERENCES DomainAddresses(domain_id)
        )`)
	if err != nil {
		fmt.Println("Error creating ProjectDomains table:", err)
		return
	}

	// 创建SubdomainAddresses表
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS SubdomainAddresses (
            subdomain_id INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,
            subdomain_address TEXT UNIQUE,
            getip INTEGER DEFAULT 0,
            portscan INTEGER DEFAULT 0,
            allportscan INTEGER DEFAULT 0,
            scanned INTEGER DEFAULT 0
        )`)
	if err != nil {
		fmt.Println("Error creating SubdomainAddresses table:", err)
		return
	}

	// 创建ProjectSubdomains表
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS ProjectSubdomains (
            project_id INTEGER NOT NULL,
            subdomain_id INTEGER NOT NULL UNIQUE,
            FOREIGN KEY(project_id) REFERENCES Projects(project_id),
            FOREIGN KEY(subdomain_id) REFERENCES SubdomainAddresses(subdomain_id)
        )`)
	if err != nil {
		fmt.Println("Error creating ProjectSubdomains table:", err)
		return
	}

	// 创建IPsAddresses表
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS IPsAddresses (
            ip_id INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,
            ip_address TEXT UNIQUE,
            portscan INTEGER DEFAULT 0,
            allportscan INTEGER DEFAULT 0,
            scanned INTEGER DEFAULT 0
        )`)
	if err != nil {
		fmt.Println("Error creating IPsAddresses table:", err)
		return
	}

	// 创建ProjectIPs表
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS ProjectIPs (
            project_id INTEGER NOT NULL,
            ip_id INTEGER NOT NULL UNIQUE,
            FOREIGN KEY(project_id) REFERENCES Projects(project_id),
            FOREIGN KEY(ip_id) REFERENCES IPsAddresses(ip_id)
        )`)
	if err != nil {
		fmt.Println("Error creating ProjectIPs table:", err)
		return
	}

	// 创建URLAddresses表
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS URLAddresses (
            url_id INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,
            url_address TEXT UNIQUE,
            survival INTEGER DEFAULT 0,
            scanned INTEGER DEFAULT 0
        )`)
	if err != nil {
		fmt.Println("Error creating URLAddresses table:", err)
		return
	}

	// 创建ProjectURL表
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS ProjectURL (
            project_id INTEGER NOT NULL,
            url_id INTEGER NOT NULL UNIQUE,
            FOREIGN KEY(project_id) REFERENCES Projects(project_id),
            FOREIGN KEY(url_id) REFERENCES URLAddresses(url_id)
        )`)
	if err != nil {
		fmt.Println("Error creating ProjectURL table:", err)
		return
	}

	fmt.Println("Tables created successfully!")
}

// OpenDatabase 打开 SQLite 数据库连接
func OpenDatabase(databasePath string) (*sql.DB, error) {
	db, err := sql.Open("sqlite3", databasePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %v", err)
	}

	// 设置数据库连接参数，如需要的话

	return db, nil
}
