package database

import (
	"database/sql"
)

func createSchema(db *sql.DB) error {
	// Create the database if it doesn't exist
	_, err := db.Exec("CREATE DATABASE IF NOT EXISTS go_project_db;")
	if err != nil {
		return err
	}

	// Tell MySQL to use the database for subsequent table creations
	_, err = db.Exec("USE go_project_db;")
	if err != nil {
		return err
	}

	createUsersTable := `
	CREATE TABLE IF NOT EXISTS users (
		id VARCHAR(255) PRIMARY KEY,
		email VARCHAR(255) UNIQUE NOT NULL,
		password_hash VARCHAR(255) NOT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);`

	// 2. Tasks Table (using INT AUTO_INCREMENT and explicit FOREIGN KEY)
	createTasksTable := `
	CREATE TABLE IF NOT EXISTS tasks (
		id INT AUTO_INCREMENT PRIMARY KEY,
		user_id VARCHAR(255) NOT NULL,
		title VARCHAR(255) NOT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
	);`

	// 3. Labels Table (using INT AUTO_INCREMENT and explicit FOREIGN KEY)
	createLabelsTable := `
	CREATE TABLE IF NOT EXISTS labels (
		id INT AUTO_INCREMENT PRIMARY KEY,
		user_id VARCHAR(255) NOT NULL,
		name VARCHAR(255) NOT NULL,
		color VARCHAR(7), -- Holds hex codes like '#FF5733'
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
	);`

	// 4. Task_Labels Join Table (enforces composite PRIMARY KEY)
	createTaskLabelsTable := `
	CREATE TABLE IF NOT EXISTS task_labels (
		task_id INT NOT NULL,
		label_id INT NOT NULL,
		PRIMARY KEY (task_id, label_id),
		FOREIGN KEY (task_id) REFERENCES tasks(id) ON DELETE CASCADE,
		FOREIGN KEY (label_id) REFERENCES labels(id) ON DELETE CASCADE
	);`

	// 5. Time Sessions Table
	createTimeSessionsTable := `
	CREATE TABLE IF NOT EXISTS time_sessions (
		id INT AUTO_INCREMENT PRIMARY KEY,
		task_id INT NOT NULL,
		title VARCHAR(255),
		start_time TIMESTAMP NOT NULL,
		end_time TIMESTAMP NULL,
		note TEXT,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (task_id) REFERENCES tasks(id) ON DELETE CASCADE
	);`

	// Execute each table creation in order (parent tables must be created first!)
	tables := []string{
		createUsersTable,
		createTasksTable,
		createLabelsTable,
		createTaskLabelsTable,
		createTimeSessionsTable,
	}

	for _, query := range tables {
		_, err := db.Exec(query)
		if err != nil {
			return err
		}
	}

	return nil
}
