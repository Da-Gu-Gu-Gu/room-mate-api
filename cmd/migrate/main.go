// Run from the directory containing migrations/.
package main

import (
	"errors"
	"log"
	"os"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"room-mate-api/internal/config"
)

func main() {
	if len(os.Args) != 2 || (os.Args[1] != "up" && os.Args[1] != "down") {
		log.Fatal("usage: db-migrate up|down (down rolls back one migration)")
	}
	dsn, err := config.LoadDatabaseURL()
	if err != nil {
		log.Fatal(err)
	}
	m, err := migrate.New("file://migrations", dsn)
	if err != nil {
		log.Fatal("could not initialize migrations; check database connectivity and migrations directory")
	}
	defer m.Close()
	if os.Args[1] == "up" {
		err = m.Up()
	} else {
		err = m.Steps(-1)
	}
	if err != nil && !errors.Is(err, migrate.ErrNoChange) {
		log.Fatal(err)
	}
}
