// Package main contains the main binary entrypoint for the application, reads
// the configuration and attaches the slash command handlers to a Discord API
// session.
package main

import (
	"context"
	_ "embed"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"

	"go.jamescun.com/snowmageddon/cmd"
	"go.jamescun.com/snowmageddon/db"
	"go.jamescun.com/snowmageddon/game"
	"go.jamescun.com/snowmageddon/pkg/slash"

	configv1 "go.jamescun.com/snowmageddon/api/v1/config"
)

// commit will be injected at build using linker flags.
var commit = "dev"

// defaultCards are the card templates used when not configured by user.
//
//go:embed cards.tpl
var defaultCards string

func run(ctx context.Context, log *slog.Logger, configPath, cardsPath string) error {
	cfg, err := configv1.Read(configPath)
	if err != nil {
		return err
	}

	app := &cmd.Commands{
		Config: cfg.Game,
		Theme:  cfg.Theme,
		Game:   game.New(cfg.Game, cfg.Theme),
	}

	if cardsPath == "" {
		// no cards templates configured, use default templates.
		app.Cards, err = cmd.ParseCards(defaultCards)
		if err != nil {
			return fmt.Errorf("could not parse card templates: %w", err)
		}
	} else {
		// compile user-defined card templates.
		tpl, err := os.ReadFile(cardsPath)
		if err != nil {
			return fmt.Errorf("could not read cards template file: %w", err)
		}

		app.Cards, err = cmd.ParseCards(string(tpl))
		if err != nil {
			return fmt.Errorf("could not parse card templates: %w", err)
		}
	}

	app.DB, err = db.New(ctx, cfg.DB)
	if err != nil {
		return err
	}
	defer app.DB.Close()

	log.Info("starting snowmageddon", slog.String("build", commit))

	srv, err := slash.New(ctx, log, cfg.Discord.AppID, cfg.Discord.Token)
	if err != nil {
		return err
	}

	app.Register(srv)

	log.Info("server started")

	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, os.Interrupt)

	// wait for interrupt signal for shutdown.
	<-sigs

	err = srv.Close()
	if err != nil {
		return err
	}

	return nil
}

func main() {
	var (
		configPath = flag.String("config", "config.json", "path to JSON configuration file")
		cardsPath  = flag.String("cards", "", "path to card template file (optional)")
	)

	flag.Parse()

	ctx := context.Background()

	log := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	}))

	err := run(ctx, log, *configPath, *cardsPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %s\n", err)
		os.Exit(1)
	}
}
