package main

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/lib/pq"
)

func main() {
	connStr := "postgres://postgres:mysecretpassword@127.0.0.1:5432/gobackend?sslmode=disable"
	
	fmt.Printf("Trying: %s\n", connStr)
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatalf("❌ Open failed: %v", err)
	}
	
	err = db.Ping()
	if err != nil {
		log.Fatalf("❌ Ping failed: %v", err)
	}
	
	fmt.Println("✅ SUCCESS! Connection works!")
	
	// Test query
	var version string
	err = db.QueryRow("SELECT version()").Scan(&version)
	if err != nil {
		log.Fatalf("❌ Query failed: %v", err)
	}
	fmt.Printf("✅ PostgreSQL version: %s\n", version[:50])
	
	db.Close()
}
