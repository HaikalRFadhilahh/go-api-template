package database

import (
	"database/sql"
	"fmt"
	"os"

	"github.com/charmbracelet/log"

	_ "github.com/denisenkom/go-mssqldb"
	_ "github.com/go-sql-driver/mysql"
)

func NewSqlServerDatabase() (*sql.DB, error) {
	dsn := fmt.Sprintf("server=%s;user id=%s;password=%s;port=%s;database=%s", os.Getenv("DB_HOST"), os.Getenv("DB_USERNAME"), os.Getenv("DB_PASSWORD"), os.Getenv("DB_PORT"), os.Getenv("DB_NAME"))
	db, err := sql.Open("mssql", dsn)
	if err != nil {
		log.Error("Error Create Database SQL Server Connection", "error", err)
		return nil, err
	}

	if err := db.Ping(); err != nil {
		log.Error("Error Ping Database SQL Server Connection", "error", err)
		return nil, err
	}

	log.Info("Database Sql Server Connected")

	return db, nil
}

func NewMysqlDatabase() (*sql.DB, error) {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s", os.Getenv("DB_USERNAME"), os.Getenv("DB_PASSWORD"), os.Getenv("DB_HOST"), os.Getenv("DB_PORT"), os.Getenv("DB_NAME"))
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Error("Error Create Database Mysql Connection", "error", err)
		return nil, err
	}

	if err := db.Ping(); err != nil {
		log.Error("Error Ping Database Mysql Connection", "error", err)
		return nil, err
	}

	log.Info("Database Mysql Connected")

	return db, nil

}
