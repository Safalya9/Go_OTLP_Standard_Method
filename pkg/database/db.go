package database

import (
	"database/sql"
	"log"

	"github.com/XSAM/otelsql"
	_ "github.com/microsoft/go-mssqldb"
)

func Connect() *sql.DB {

	connString := "sqlserver://sa:Swain%401234@localhost:1433?database=goappdb_new"

	driverName, err := otelsql.Register("sqlserver",
		otelsql.WithSQLCommenter(true),
	)
	if err != nil {
		log.Fatal("Register error:", err)
	}

	db, err := sql.Open(driverName, connString)
	if err != nil {
		log.Fatal("DB Open Error:", err)
	}

	if err := db.Ping(); err != nil {
		log.Println("DB Ping Error:", err)
		log.Fatal(err)
	}

	log.Println("🔥 MSSQL Connected Successfully!")
	return db
}
