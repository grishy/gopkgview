// Package main is the CLI of gopkgview. gopkgview shows the import graph of a Go project in the browser.
package main

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"runtime/debug"
	"syscall"
	"time"

	"github.com/pkg/browser"
	"github.com/urfave/cli/v3"

	"github.com/grishy/gopkgview/graph"
)

// Version data. The release build sets these values with ldflags.
var (
	version = "dev"
	commit  = "none"
	date    = "unknown"
)

//go:embed frontend/dist/*
var frontend embed.FS

// A build from `go install module@version` has no ldflags. Then use the module version.
func buildVersion() string {
	if version != "dev" {
		return fmt.Sprintf("v%s (commit: %s, built: %s)", version, commit, date)
	}
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
		return info.Main.Version
	}
	return version
}

func run(ctx context.Context, cmd *cli.Command) error {
	root := cmd.String("root")
	patterns := cmd.Args().Slice()
	if len(patterns) == 0 {
		patterns = []string{"work"}
	}

	log.Printf("Loading packages %q from directory %q", patterns, root)
	packageGraph, err := graph.Load(ctx, root, patterns)
	if err != nil {
		return err
	}
	for _, node := range packageGraph.Nodes {
		if node.Error != "" {
			log.Printf("Failed to load %s: %s", node.ImportPath, node.Error)
		}
	}
	log.Printf("Loaded %d packages and %d imports", len(packageGraph.Nodes), len(packageGraph.Edges))

	graphJSON, err := json.Marshal(packageGraph)
	if err != nil {
		return fmt.Errorf("marshal graph: %w", err)
	}

	dist, err := fs.Sub(frontend, "frontend/dist")
	if err != nil {
		return fmt.Errorf("frontend files: %w", err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/data", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if _, writeErr := w.Write(graphJSON); writeErr != nil {
			log.Printf("Failed to write graph: %v", writeErr)
		}
	})
	mux.Handle("/", http.FileServerFS(dist))

	listener, err := new(net.ListenConfig).Listen(ctx, "tcp", cmd.String("addr"))
	if err != nil {
		return fmt.Errorf("listen: %w", err)
	}

	server := &http.Server{Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	serveErr := make(chan error, 1)
	go func() { serveErr <- server.Serve(listener) }()

	webAddr := "http://" + listener.Addr().String()
	log.Print("Serving on ", webAddr)
	if !cmd.Bool("skip-browser") {
		if browserErr := browser.OpenURL(webAddr); browserErr != nil {
			log.Printf("Failed to open browser: %v", browserErr)
		}
	}

	select {
	case err = <-serveErr:
		return fmt.Errorf("serve: %w", err)
	case <-ctx.Done():
	}

	log.Print("Shutting down...")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err = server.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shutdown: %w", err)
	}
	return nil
}

func main() {
	log.SetFlags(log.Lmicroseconds)

	cmd := &cli.Command{
		Name:      "gopkgview",
		Usage:     "Show the import graph of a Go project",
		ArgsUsage: "[packages]",
		Description: "The packages are go list patterns. They are relative to --root.\n" +
			"The default is work: all packages of the module, or of all modules in go.work.\n" +
			"The go command (Go 1.25 or later) must be in PATH. It finds the packages, modules and workspaces.",
		Version: buildVersion(),
		// Return the error to main, which prints it. By default, cli also prints it with the full help.
		OnUsageError: func(_ context.Context, _ *cli.Command, err error, _ bool) error {
			return fmt.Errorf("%w. See gopkgview --help", err)
		},
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:    "addr",
				Sources: cli.EnvVars("GO_PKGVIEW_ADDR"),
				Usage:   "Address to listen on. With port 0, the system selects a free port.",
				Value:   "127.0.0.1:0",
			},
			&cli.StringFlag{
				Name:    "root",
				Sources: cli.EnvVars("GO_PKGVIEW_ROOT"),
				Usage:   "Directory to run go list in. Use the module root or a directory in the module.",
				Value:   ".",
			},
			&cli.BoolFlag{
				Name:    "skip-browser",
				Sources: cli.EnvVars("GO_PKGVIEW_SKIP_BROWSER"),
				Usage:   "Do not open the browser at start.",
			},
		},
		Action: run,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err := cmd.Run(ctx, os.Args)
	stop()
	if err != nil {
		log.Printf("Error: %v", err)
		os.Exit(1)
	}
}
