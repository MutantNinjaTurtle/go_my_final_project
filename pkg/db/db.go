package db

import (
	"database/sql"
	"fmt"
	"os"

	_ "modernc.org/sqlite"
)

var db *sql.DB

func Init(dbFile string) error {
	scheme := (`CREATE TABLE scheduler (
    	id INTEGER PRIMARY KEY AUTOINCREMENT,
    	date CHAR(8) NOT NULL DEFAULT "",
    	title VARCHAR(64) NOT NULL DEFAULT "",
    	comment TEXT NOT NULL DEFAULT "",
    	repeat VARCHAR(128) NOT NULL DEFAULT ""
    ); 
	CREATE INDEX scheduler_date ON scheduler(date);`)
	_, err := os.Stat(dbFile)
	var install bool
	if err != nil {
		install = true
	}
	// если install равен true, после открытия БД требуется выполнить
	// sql-запрос с CREATE TABLE и CREATE INDEX
	db, err = sql.Open("sqlite", dbFile)
	if err != nil {
		return err
	}
	if err = db.Ping(); err != nil {
		return fmt.Errorf("Database connection failed: %w", err)
	}
	//defer db.Close()
	if install {
		db.Exec(scheme)
	}
	return nil

}

func Close() {
	if db != nil {
		_ = db.Close()
	}
}

func dbCheck() error {
	if db == nil {
		return fmt.Errorf("Database connection is not init")
	}
	return nil
}
