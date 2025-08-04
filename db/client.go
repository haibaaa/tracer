package db

import (
	"context"
	"embed"
	"log"
	"os"
	"path/filepath"
	"tracer/ent"

	"entgo.io/ent/dialect"
	_ "github.com/mattn/go-sqlite3"
)

//go:embed embed/default.db
var embeddedDb embed.FS

// Set up db
func SetupDatabase() {
	configDir, err := os.UserConfigDir()
	if err != nil {
		panic("could not find config dir: " + err.Error())
	}

	appDir := filepath.Join(configDir, "tracer")
	// Make sure the tracer directory exists
	err = os.MkdirAll(appDir, 0755)
	if err != nil {
		panic("could not create config dir: " + err.Error())
	}

	dbPath := filepath.Join(appDir, "tracer.db")

	// Generate only if not there already
	if _, err := os.Stat(dbPath); os.IsNotExist(err) {
		data, err := embeddedDb.ReadFile("embed/default.db")
		if err != nil {
			panic("could not read embedded db: " + err.Error())
		}
		if err := os.WriteFile(dbPath, data, 0644); err != nil {
			panic("could not write db to config dir: " + err.Error())
		}
	}
}

func NewClient() *ent.Client {
	configDir, err := os.UserConfigDir()
	if err != nil {
		log.Fatalf("could not get config dir: %v", err)
	}
	dbPath := filepath.Join(configDir, "tracer", "tracer.db")

	client, err := ent.Open(dialect.SQLite, "file:"+dbPath+"?_fk=1")
	if err != nil {
		log.Fatalf("you dun fucked up [SQLite ver], %v", err)
	}

	if err := client.Schema.Create(context.Background()); err != nil {
		log.Fatalf("you dun fucked up [Schema ver], %v", err)
	}

	return client
}
