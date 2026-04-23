package main

import (
	"database/sql"
	"log"

	"github.com/fiificode/ecom-api-golang/cmd/api"
	"github.com/fiificode/ecom-api-golang/config"
	"github.com/fiificode/ecom-api-golang/database"
	"github.com/go-sql-driver/mysql"
)



func main() {

	db,err := database.NewMySQLStorage(mysql.Config{
		User: config.Envs.DBUser,
		Passwd: config.Envs.DBPassword,
		Addr: config.Envs.DBAddress,
		DBName: config.Envs.DBName,
		Net: "tcp",
		AllowNativePasswords: true,
		ParseTime: true,

	})


	if err != nil {
		log.Fatal((err))
	}

	initStorage(db)


	server := api.NewAPIServer(":8080", db)
	if err := server.Run(); err != nil {
		log.Fatal(err)
	}
}

func initStorage(db *sql.DB) {
	err := db.Ping()
	if err != nil {
		log.Fatal(err)
	}
	log.Println("DB: Successfully connected")
}