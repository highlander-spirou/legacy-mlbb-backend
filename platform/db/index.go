package db

import (
	"database/sql"
	"embed"
	"fmt"

	_ "github.com/go-sql-driver/mysql"
	"github.com/rs/zerolog/log"

	"mlbb_backend/core/config"
)

var (
	host = "127.0.0.1"
)

//go:embed schemas/*.sql
var schemas embed.FS

func bootstrap(user, pass, host, schema string) {
	// Connect to 'mysql' system DB instead of the target schema
	bootstrapDSN := fmt.Sprintf("%s:%s@tcp(%s)/mysql", user, pass, host)
	db, err := sql.Open("mysql", bootstrapDSN)
	if err != nil {
		log.Fatal().Msgf("Failed to connect to bootstrap DB: %v", err)
	}
	defer db.Close()

	// Use a raw query to create the schema
	query := fmt.Sprintf("CREATE SCHEMA IF NOT EXISTS %s;", schema)
	_, err = db.Exec(query)
	if err != nil {
		log.Fatal().Msgf("Failed to create schema %s: %v", schema, err)
	}

	log.Info().Msgf("Schema '%s' verified/created successfully.", schema)
}

func connect(user, pass, host, schema string) *sql.DB {
	bootstrap(user, pass, host, schema)

	dsn := fmt.Sprintf("%s:%s@tcp(%s)/%s?parseTime=true", user, pass, host, schema)

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatal().Msgf("Error opening %s: %v", schema, err)
	}

	if err := db.Ping(); err != nil {
		log.Fatal().Msgf("Could not ping %s: %v", schema, err)
	}

	return db
}

type Tournament struct {
	db *sql.DB
}

func (t *Tournament) GetDb() *sql.DB {
	return t.db
}

func (t *Tournament) WithTransaction(fn func(tx *sql.Tx) error) error {
	//TODO implement me
	panic("implement me")
}

func (t *Tournament) connect(user, pass, host string) {
	tournamentName := config.GetConfig().TournamentSchemaName
	t.db = connect(user, pass, host, tournamentName)
}

func (t *Tournament) initializeTournament() {
	entries, err := schemas.ReadDir("schemas")
	if err != nil {
		log.Fatal().Msgf("Error reading schemas folder: %v", err)
	}

	for _, entry := range entries {
		content, err := schemas.ReadFile("schemas/" + entry.Name())
		if err != nil {
			log.Fatal().Msgf("Error reading schema %s: %v", entry.Name(), err)
		}

		query := string(content)
		log.Debug().Msgf("Executing: %s", entry.Name())

		if _, err := t.db.Exec(query); err != nil {
			log.Fatal().Msgf("Error executing %s: %v", entry.Name(), err)
		} else {
			log.Info().Msgf("%s verified/created successfully", entry.Name())
		}
	}
}

//	type Catalog struct {
//		db *sql.DB
//	}
//
//	func (c *Catalog) connect(user, pass, host string) {
//		c.db = connect(user, pass, host, "catalog")
//	}
//
//	func (c *Catalog) WithTransaction(fn func(tx *sql.Tx) error) (err error) {
//		return WithTransaction(c.db, fn)
//	}
func NewTournament() *Tournament {
	t := &Tournament{}
	t.connect(config.GetConfig().DbUser, config.GetConfig().DbPassword, host)
	t.initializeTournament()
	return t
}

//
//func NewCatalog() *Catalog {
//	c := &Catalog{}
//	c.connect(config.GetConfig().DbUser, config.GetConfig().DbPassword, host)
//	return c
//}
