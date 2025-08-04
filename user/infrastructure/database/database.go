package database

import "encore.dev/storage/sqldb"

var userdb = sqldb.NewDatabase("user_db", sqldb.DatabaseConfig{
	Migrations: "./migrations",
})

var GetUserDb = func() *sqldb.Database {
	return userdb
}
