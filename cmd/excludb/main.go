package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/mairesse24/ExcluDB/internal/cli"
	"github.com/mairesse24/ExcluDB/internal/engine"
	"github.com/mairesse24/ExcluDB/internal/storage"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() (err error) {
	db := engine.New(nil)
	log, err := storage.Open("data.db", db.Replay)
	if err != nil {
		return fmt.Errorf("open data.db: %w", err)
	}
	defer func() {
		if closeErr := log.Close(); closeErr != nil {
			err = errors.Join(err, fmt.Errorf("close data.db: %w", closeErr))
		}
	}()

	db.SetPersistence(func(m engine.Mutation) error {
		return log.Append([]engine.Mutation{m})
	})
	return cli.Run(os.Stdin, os.Stdout, db)
}
