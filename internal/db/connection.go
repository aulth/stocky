package db

import (
	"database/sql"
	"fmt"
	"sync"

	_ "github.com/lib/pq"
	"github.com/sirupsen/logrus"
)

var (
	instance *sql.DB
	once     sync.Once
	log      *logrus.Logger
)

// InitDB initializes the database connection
func InitDB(host, port, user, password, dbname string) (*sql.DB, error) {
	var err error
	once.Do(func() {
		psqlInfo := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
			host, port, user, password, dbname)

		instance, err = sql.Open("postgres", psqlInfo)
		if err != nil {
			return
		}

		// Test connection
		err = instance.Ping()
		if err != nil {
			instance = nil
			return
		}

		instance.SetMaxOpenConns(25)
		instance.SetMaxIdleConns(5)
	})

	return instance, err
}

// GetDB returns the database instance
func GetDB() *sql.DB {
	return instance
}

// CloseDB closes the database connection
func CloseDB() error {
	if instance != nil {
		return instance.Close()
	}
	return nil
}
