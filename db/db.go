package db

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

var DB *sql.DB

func DbConfig() {
	var err error
	DB, err = sql.Open("sqlite", "api.db")
	if err != nil {
		panic("faild to initialize db" + err.Error())
	}

	DB.SetMaxOpenConns(10)
	DB.SetMaxIdleConns(5)
	createTables()
}

func createTables() {
	createEventTable := `CREATE TABLE IF NOT EXISTS events (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		description TEXT NOT NULL,
		location TEXT NOT NULL,
		dateTime DATETIME NOT NULL,
		user_id INTEGER
	);`

	_, err := DB.Exec(createEventTable)
	if err != nil {
		panic("failed to create tables: " + err.Error())
	}
	fmt.Println("tables initialized")
}
