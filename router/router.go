package router

import (
	"net/http"

	"github.com/okunix/golinks"
	"github.com/okunix/golinks/handlers"
	"github.com/okunix/golinks/services"
)

func NewRouter(linkServ services.LinkService) http.Handler {
	router := http.NewServeMux()

	router.Handle("/static/", http.FileServerFS(golinks.StaticFS))

	router.HandleFunc("GET /{$}", handlers.IndexHandler(linkServ))

	router.HandleFunc("GET /{slug}", handlers.RedirectHandler(linkServ))
	router.HandleFunc("POST /{$}", handlers.AddLinkHandler(linkServ))

	return router
}
