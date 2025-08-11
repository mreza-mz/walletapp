package walletmigrate

import (
	"embed"
	migrate "github.com/rubenv/sql-migrate"
)

//go:embed migrations/*.sql
var fsWalletMigrations embed.FS

func Provide() migrate.MigrationSource {
	return &migrate.EmbedFileSystemMigrationSource{
		FileSystem: fsWalletMigrations,
		Root:       "migrations",
	}
}
