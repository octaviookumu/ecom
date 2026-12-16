// entry point for API
package main

import (
	"database/sql"
	"log"

	"github.com/go-sql-driver/mysql"
	"github.com/octaviookumu/ecom/cmd/api"
	"github.com/octaviookumu/ecom/config"
	"github.com/octaviookumu/ecom/db"
)

func main() {
	db, err := db.NewMySQLStorage(mysql.Config{
		User:                 config.Envs.DBUser,
		Passwd:               config.Envs.DBPassword,
		Addr:                 config.Envs.DBAddress,
		DBName:               config.Envs.DBName,
		Net:                  "tcp",
		AllowNativePasswords: true,
		ParseTime:            true,
	})
	if err != nil {
		log.Fatalf("woi db failed: %v", err)
	}

	initStorage(db)

	server := api.NewAPIServer(":8080", db)
	if err := server.Run(); err != nil {
		log.Fatalf("woi server run failed: %v", err)
	}
}

func initStorage(db *sql.DB) {
	err := db.Ping() // what actually starts the db connection
	if err != nil {
		log.Fatalf("failed ping: %v", err)
	}

	log.Println("db: successfully connected!")
}
