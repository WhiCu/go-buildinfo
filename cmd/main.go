package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/urfave/cli/v3"
)

const (
	ExitOK          = 0  // Successful termination
	ExitGeneral     = 1  // General errors
	ExitNoInput     = 66 // No input data was provided
	ExitUnavailable = 69 // Service unavailable
	ExitSoftware    = 70 // Internal software error
	ExitConfig      = 78 // Configuration error
)

func main() {
	if err := cmdRun(); err != nil {
		log.Fatal(err)
	}
}

func cmdRun() error {
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	cmd := &cli.Command{
		Name:                   "buildinfo",
		Usage:                  "Buildinfo Backend Service",
		UseShortOptionHandling: true,
		Flags: []cli.Flag{
			&cli.BoolFlag{
				Name:    "cfg-view",
				Aliases: []string{"v"},
				Usage:   "Print the resolved configuration on startup",
				Sources: cli.EnvVars("CFG_VIEW"),
			},
		},
		Action: func(ctx context.Context, _ *cli.Command) error {
			return runHTTP(ctx)
		},
	}

	return cmd.Run(ctx, os.Args)
}

func runHTTP(ctx context.Context) error {
	server := &http.Server{
		Addr:              ":8080",
		Handler:           newRouter(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	errCh := make(chan error, 1)

	go func() {
		log.Printf("HTTP server listening on %s", server.Addr)
		errCh <- server.ListenAndServe()
	}()

	select {
	case err := <-errCh:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err

	case <-ctx.Done():
		log.Println("Shutting down HTTP server")

		shutdownCtx, cancel := context.WithTimeout(
			context.WithoutCancel(ctx),
			10*time.Second,
		)
		defer cancel()

		if err := server.Shutdown(shutdownCtx); err != nil {
			_ = server.Close()
			return err
		}

		return nil
	}
}
