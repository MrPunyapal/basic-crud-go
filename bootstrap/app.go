package bootstrap

import (
	"app/commands"
	"app/database/migrations"
	"app/database/seeders"
	"app/resources"
	"app/routes"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/db/sqlite"
)

func Options() laravel.Options {
	return laravel.Options{
		Configure: func(cfg *config.Config, _ *config.Env) {
			cfg.Filesystems.Disks["public"] = config.LocalDisk{
				Root: "storage/app/public", Public: true,
			}
		},
		Routes:     laravel.Routes{Web: routes.Web, API: routes.API, Health: "/up"},
		Views:      resources.Views,
		Drivers:    []db.Driver{sqlite.Driver, postgres.Driver},
		Migrations: migrations.All,
		Seeders:    seeders.All,
		Commands:   []laravel.Command{&commands.APIToken{}},
		Packages:   auditorPackages(),
	}
}
