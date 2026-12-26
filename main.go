// Package main contains the main binary entrypoint for the application, reads
// the configuration and attaches the slash command handlers to a Discord API
// session.
package main

import (
	"context"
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

func run(ctx context.Context, log *slog.Logger) error {
	if len(os.Args) != 2 {
		return fmt.Errorf("usage: snowmageddon <path to config file>")
	}

	log.Info("starting snowmageddon", slog.String("build", commit))

	cfg, err := configv1.Read(os.Args[1])
	if err != nil {
		return err
	}

	pg, err := db.New(ctx, cfg.DB)
	if err != nil {
		return err
	}
	defer pg.Close()

	play := cfg.Game.WithDefaults()

	app := &cmd.Commands{
		DB:     pg,
		Config: play,
		Theme:  cfg.Theme,
		Game:   game.New(play, cfg.Theme),
	}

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
	ctx := context.Background()

	log := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	}))

	err := run(ctx, log)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %s\n", err)
		os.Exit(1)
	}
}
