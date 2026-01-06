package database

import (
	//"database/sql"
	"fmt"
	"os"

	"github.com/brunocriado/go-rest-api/config"
	//_ "github.com/lib/pq"
)

func DBConnSetup() (string, error) {

	// Do I have to load it
	if err := config.LoadConfig(); err != nil {
		return "", fmt.Errorf("dbconnsetup: %w", err)
	}

	dbVars := make(map[string]string)
	dbVars["DB_DRIVER"] = ""
	dbVars["DB_HOST"] = ""
	dbVars["DB_PORT"] = ""
	dbVars["DB_USER"] = ""
	dbVars["DB_PASSWORD"] = ""
	dbVars["DB_NAME"] = ""
	dbVars["DB_SSLMODE"] = ""

	for key, _ := range dbVars {
		val, ok := os.LookupEnv(key)
		if !ok {
			return "", fmt.Errorf("dbconnsetup: env var %v not defined", key)
		}
		dbVars[key] = val
	}

	connStr := dbVars["DB_DRIVER"] + "://" + dbVars["DB_USER"] + ":" + dbVars["DB_PASSWORD"] + "@" + dbVars["DB_HOST"] + ":" + dbVars["DB_PORT"] + "/" + dbVars["DB_NAME"] + "?sslmode=" + dbVars["DB_SSLMODE"]

	return connStr, nil

}
