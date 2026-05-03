package database

import (
	"database/sql"
	"fmt"
	"time"
	"todo/internal/config"

	_ "github.com/lib/pq"
)

func NewPostgresConnection(cfg *config.DbConfig) (*sql.DB, error) {
	dsn := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=disable", cfg.DbHost, cfg.DbPort, cfg.DbUser, cfg.DbPassword, cfg.DbName)

	db, err := sql.Open("postgres", dsn)

	if err != nil {
		fmt.Println("Error while connecting database")
		return db, err
	}

	db.SetConnMaxLifetime(5 * time.Minute)
	db.SetMaxIdleConns(25)
	db.SetMaxOpenConns(25)

	return db, nil
}
