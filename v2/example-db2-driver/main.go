// Copyright 2026 The Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// example-db2-driver demonstrates the zos-db2 database/sql driver in
// driver.go. Pass the DSNAOINI value to sql.Open:
//
//	sql.Open("zos-db2", "/path/to/odbc.ini")
//	sql.Open("zos-db2", "./odbc.ini")
//	sql.Open("zos-db2", "HLQ.PDS(MEMBER)")
//
// A USS initialization file must be tagged IBM-1047. A data set or PDS member
// uses the normal Db2 for z/OS DSNAOINI syntax. The driver sets the DSNAOINI
// environment variable internally before it connects.
package main

import (
	"context"
	"database/sql"
	"flag"
	"fmt"
	"log"
	"os"
	"time"
)

var (
	dsn   = flag.String("dsn", "", "DSNAOINI value: /path/file, ./file, HLQ.PDS(MEMBER), HLQ.DSN or //DD:name")
	query = flag.String("query", "SELECT 1 AS ONE FROM SYSIBM.SYSDUMMY1", "SQL query to run")
)

func main() {
	log.SetFlags(log.Ltime | log.Lshortfile)
	flag.Parse()
	if *dsn == "" {
		fmt.Fprintln(os.Stderr, "usage: example-db2-driver -dsn <DSNAOINI file> [-query SQL]")
		flag.PrintDefaults()
		os.Exit(2)
	}

	db, err := sql.Open("zos-db2", *dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		log.Fatalf("ping failed: %v", err)
	}
	fmt.Println("connected with DSNAOINI", *dsn)

	rows, err := db.QueryContext(ctx, *query)
	if err != nil {
		log.Fatalf("query failed: %v", err)
	}
	cols, err := rows.Columns()
	if err != nil {
		rows.Close()
		log.Fatalf("columns failed: %v", err)
	}
	fmt.Println("query:", *query)
	for i, name := range cols {
		if i > 0 {
			fmt.Print("\t")
		}
		fmt.Print(name)
	}
	fmt.Println()

	for rows.Next() {
		values := make([]interface{}, len(cols))
		ptrs := make([]interface{}, len(cols))
		for i := range values {
			ptrs[i] = &values[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			rows.Close()
			log.Fatalf("scan failed: %v", err)
		}
		for i, v := range values {
			if i > 0 {
				fmt.Print("\t")
			}
			switch x := v.(type) {
			case nil:
				fmt.Print("NULL")
			case []byte:
				fmt.Print(string(x))
			default:
				fmt.Print(x)
			}
		}
		fmt.Println()
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		log.Fatalf("rows failed: %v", err)
	}
	if err := rows.Close(); err != nil {
		log.Fatalf("rows close failed: %v", err)
	}

	// Show a parameterized prepared statement through database/sql.
	var answer string
	if err := db.QueryRowContext(ctx,
		"SELECT CAST(? AS INTEGER) + 1 AS ANSWER FROM SYSIBM.SYSDUMMY1", 41,
	).Scan(&answer); err != nil {
		log.Fatalf("parameter query failed: %v", err)
	}
	fmt.Println("parameterized query result:", answer)

	// Show transaction begin and rollback.
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		log.Fatalf("begin failed: %v", err)
	}
	if err := tx.Rollback(); err != nil {
		log.Fatalf("rollback failed: %v", err)
	}
	fmt.Println("transaction begin and rollback succeeded")
}
