package main

import (
	"context"
	"database/sql"
	"fmt"
	"os"

	"github.com/Zrossiz/mylvus/internal/helpers"
	_ "github.com/mattn/go-sqlite3"
	"go.uber.org/zap"
)

func main() {
	logger, err := zap.NewProduction()
	if err != nil {
		panic(err)
	}
	defer logger.Sync()

	migrationPath, err := helpers.WithBasePath("migrations")
	if err != nil {
		logger.Fatal("get migrations path err", zap.Error(err))
	}

	filePath, err := helpers.WithBasePath("dbs/data.db")
	if err != nil {
		logger.Fatal("get db filepath err", zap.Error(err))
	}

	files, err := os.ReadDir(migrationPath)
	if err != nil {
		logger.Fatal("read migrations dir err", zap.Error(err))
	}

	conn, err := sql.Open("sqlite3", filePath)
	if err != nil {
		logger.Fatal("db connect err", zap.Error(err))
	}
	defer conn.Close()

	tx, err := conn.BeginTx(context.Background(), &sql.TxOptions{})
	if err != nil {
		logger.Fatal("start transaction err", zap.Error(err))
	}

	for _, file := range files {
		migrationFilePath := fmt.Sprintf("%s/%s", migrationPath, file.Name())

		migrationBytes, err := os.ReadFile(migrationFilePath)
		if err != nil {
			tx.Rollback()
			logger.Fatal("read migration file err", zap.Error(err))
		}

		_, err = tx.Exec(string(migrationBytes))
		if err != nil {
			tx.Rollback()
			logger.Fatal("exec migration err", zap.Error(err))
		}
	}

	err = tx.Commit()
	if err != nil {
		logger.Fatal("tx commit err", zap.Error(err))
	}
}
