/*
Abstract: Daniel (TBD) and Paul (NT7PS) have written a lightweight QSO logger
targetted at the Raspberry Pi platform. The objective was to develop a simple
to use logger that can be used anywhere and resolve US FCC callsigns.
*/
package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"pilogapp/pkgs/crud"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

func main() {
	// Allow passing the ID via CLI: --id 12345
	var id int64
	flag.Int64Var(&id, "id", 0, "unique_system_identifier to fetch")
	flag.Parse()

	if id == 0 {
		log.Fatalf("missing --id. Example: %s --id 123456", os.Args[0])
	}

	dbPath := "../../fcccallsigns.db"

	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// Optional: quick sanity check + avoid “database is locked” surprises
	db.SetMaxOpenConns(1)
	if err := db.Ping(); err != nil {
		log.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	rec, err := crud.GetENModByUniqueSystemIdentifier(ctx, db, id)
	if err != nil {
		log.Fatal(err)
	}

	// Pretty-print JSON (sql.Null* will show as objects; see note below)
	b, err := json.MarshalIndent(rec, "", "  ")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(string(b))
}
