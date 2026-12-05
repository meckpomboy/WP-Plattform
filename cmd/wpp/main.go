// Command wpp is the WP-Plattform panel.
package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/meckpomboy/wp-plattform/internal/auth"
	"github.com/meckpomboy/wp-plattform/internal/config"
	"github.com/meckpomboy/wp-plattform/internal/crypto"
	"github.com/meckpomboy/wp-plattform/internal/jobs"
	"github.com/meckpomboy/wp-plattform/internal/store"
	"github.com/meckpomboy/wp-plattform/internal/web"
	"golang.org/x/term"
)

var version = "dev" // set with -ldflags "-X main.version=..."

const usage = "usage: wpp serve | wpp user add <name> | wpp migrate | wpp version"

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "wpp:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	switch {
	case len(args) == 1 && args[0] == "version":
		fmt.Println(version)
		return nil
	case len(args) == 1 && (args[0] == "serve" || args[0] == "migrate"),
		len(args) == 3 && args[0] == "user" && args[1] == "add":
	default:
		return errors.New(usage)
	}

	cfg, err := config.Load()
	if err != nil {
		return err
	}
	st, box, err := open(cfg)
	if err != nil {
		return err
	}
	defer st.Close()

	switch args[0] {
	case "serve":
		return serve(cfg, st, auth.New(st, box))
	case "user":
		return addUser(auth.New(st, box), args[2])
	default:
		fmt.Println("database is up to date")
		return nil
	}
}

// open loads database and master key. Only a fresh development setup gets a new key.
func open(cfg config.Config) (*store.Store, *crypto.Box, error) {
	_, err := os.Stat(cfg.DBPath())
	fresh := errors.Is(err, fs.ErrNotExist)
	if cfg.Dev && fresh {
		if err := os.MkdirAll(cfg.DataDir, 0o700); err != nil {
			return nil, nil, err
		}
		if err := crypto.CreateKey(cfg.KeyFile); err != nil && !errors.Is(err, fs.ErrExist) {
			return nil, nil, err
		} else if err == nil {
			log.Printf("development setup: created %s", cfg.KeyFile)
		}
	}
	box, err := crypto.LoadKey(cfg.KeyFile) // before the database, so a failed start leaves nothing behind
	if err != nil {
		return nil, nil, err
	}
	st, err := store.Open(cfg.DBPath())
	if err != nil {
		return nil, nil, err
	}
	if err := st.CheckKey(box); err != nil {
		st.Close()
		return nil, nil, err
	}
	return st, box, nil
}

// newQueue registers all job kinds and the daily plan.
func newQueue(st *store.Store, a *auth.Service) (*jobs.Queue, []jobs.Daily) {
	q := jobs.New(st)
	q.Register(web.MaintenanceJob, "Panel-Wartung", func(ctx context.Context, r *jobs.Run) error {
		return r.Step(ctx, "Abgelaufene Sitzungen und alte Anmeldeversuche entfernen", time.Minute, a.Prune)
	})
	return q, []jobs.Daily{{Kind: web.MaintenanceJob, Hour: 2, Minute: 30}}
}

func serve(cfg config.Config, st *store.Store, a *auth.Service) error {
	queue, plan := newQueue(st, a)
	app, err := web.New(cfg, a, queue)
	if err != nil {
		return err
	}
	srv := &http.Server{
		Addr:              config.Listen,
		Handler:           app.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       2 * time.Minute,
		MaxHeaderBytes:    32 << 10,
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := queue.Recover(ctx); err != nil {
		return err
	}
	// Cancel and wait for the background work before the database is closed.
	background, cancelBackground := context.WithCancel(ctx)
	var wg sync.WaitGroup
	defer wg.Wait()
	defer cancelBackground()
	done := make(chan error, 1)
	go func() { done <- srv.ListenAndServe() }()
	wg.Go(func() { queue.Work(background) })
	wg.Go(func() { queue.Schedule(background, plan) })
	log.Printf("listening on http://%s (origin %s)", config.Listen, cfg.Origin)

	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return srv.Shutdown(shutdown)
	}
}

// addUser reads the password without echo, or as one line from a pipe. Never from arguments.
func addUser(a *auth.Service, name string) error {
	password, err := readPassword()
	if err != nil {
		return err
	}
	key, err := a.CreateUser(context.Background(), name, password)
	if err != nil {
		return err
	}
	fmt.Printf("User %q created.\nAdd this to your authenticator app now, it is shown only once:\n\n%s\n\nManual entry key: %s\n",
		name, key.URL(), key.Secret())
	return nil
}

func readPassword() (string, error) {
	fd := int(os.Stdin.Fd())
	if !term.IsTerminal(fd) {
		line, err := bufio.NewReader(os.Stdin).ReadString('\n')
		if err != nil && !errors.Is(err, io.EOF) {
			return "", err
		}
		return strings.TrimRight(line, "\r\n"), nil
	}
	read := func(prompt string) (string, error) {
		fmt.Fprint(os.Stderr, prompt)
		b, err := term.ReadPassword(fd)
		fmt.Fprintln(os.Stderr)
		return string(b), err
	}
	first, err := read(fmt.Sprintf("Password (at least %d characters): ", auth.MinPasswordLen))
	if err != nil {
		return "", err
	}
	second, err := read("Repeat password: ")
	if err != nil {
		return "", err
	}
	if first != second {
		return "", errors.New("passwords do not match")
	}
	return first, nil
}
