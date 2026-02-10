package server

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "github.com/mattn/go-sqlite3"
	"github.com/okunix/golinks"
	"github.com/okunix/golinks/config"
	"github.com/okunix/golinks/link"
	"github.com/okunix/golinks/router"
	"github.com/okunix/golinks/services"
)

func Run() {
	db, err := sql.Open("sqlite3", config.DbAddr)
	if err != nil {
		log.Fatalf("Can't open database: %s", err.Error())
	}
	defer db.Close()

	if _, err := db.Exec(golinks.SqlSchema); err != nil {
		log.Fatalf("Failed to initialize db schema: %s", err.Error())
	}
	linkService := services.NewLinkService(link.NewLinkSqliteRepo(db))

	server := http.Server{
		Addr:    config.HttpAddr,
		Handler: router.NewRouter(linkService),
	}

	go func() {
		log.Printf("Server is listening on %s", config.HttpAddr)
		if err := server.ListenAndServe(); err != nil &&
			!errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("Server error: %s", err.Error())
		}
	}()

	signalCh := make(chan os.Signal, 1)
	signal.Notify(signalCh, os.Interrupt, syscall.SIGTERM)
	<-signalCh

	timeoutCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := server.Shutdown(timeoutCtx); err != nil {
		log.Fatalf("Error while shutting down server: %s", err.Error())
	}
}
