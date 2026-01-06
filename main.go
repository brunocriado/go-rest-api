package main

import (
	"fmt"
	"log"

	"github.com/brunocriado/go-rest-api/config"
	"github.com/brunocriado/go-rest-api/database"
)

func main() {

	// TODO: Check how can load it outside of main
	if err := config.LoadConfig(); err != nil {
		log.Fatal(err)
	}

	conn, err := database.DBConnSetup()
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(conn)
}
