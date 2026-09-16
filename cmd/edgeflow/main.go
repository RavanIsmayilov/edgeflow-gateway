package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"edgeflow-gateway/internal/gateway"
	"github.com/spf13/cobra"
)

func main() {
	var configPath string
	root := &cobra.Command{
		Use: "edgeflow",
		RunE: func(cmd *cobra.Command, args []string) error {
			level := slog.LevelInfo
			log := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: level}))
			g, err := gateway.New(configPath, log)
			if err != nil {
				return err
			}
			ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
			defer stop()
			err = g.Run(ctx)
			if err == http.ErrServerClosed {
				return nil
			}
			return err
		},
	}
	root.Flags().StringVarP(&configPath, "config", "c", "edgeflow.yaml", "configuration file")
	if err := root.Execute(); err != nil {
		os.Exit(1)
	}
}
