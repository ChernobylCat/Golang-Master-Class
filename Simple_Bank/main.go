package main

import (
	"database/sql"
	"log"
	"simple_bank/api"
	db "simple_bank/db/sqlc"
	"simple_bank/util"

	_ "github.com/lib/pq"
)

// In Order to Create a Server we Need to Connect to The Database
// And Create a Store First.
// const (
// 	dbDriver      = "postgres"
// 	dbSource      = "postgresql://root:1234@localhost:5432/simple_bank?sslmode=disable"
// 	serverAddress = "0.0.0.0:8080"
// )

func main() {

	// Using app.env
	config, err := util.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot Load Config: ", err)
	}

	conn, err := sql.Open(config.DBDriver, config.DBSource)
	if err != nil {
		log.Fatal("Cannot connect to db: ", err)
	}

	store := db.NewStore(conn)
	server := api.NewServer(store)

	err = server.Start(config.ServerAddress)
	if err != nil {
		log.Fatal("Cannot Start Server: ", err)
	}
}
