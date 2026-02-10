package handlers

import (
	"log"
	"net/http"
	"strconv"

	"github.com/okunix/golinks/config"
	"github.com/okunix/golinks/link"
	"github.com/okunix/golinks/services"
	"github.com/okunix/golinks/templates"
)

func IndexHandler(service services.LinkService) http.HandlerFunc {
	type templateData struct {
		Links    []*link.Link
		Hostname string
		Limit    int64
		Offset   int64
		Total    int64
	}
	return func(w http.ResponseWriter, r *http.Request) {
		limitStr := r.URL.Query().Get("limit")
		limit, err := strconv.ParseInt(limitStr, 10, 64)
		if err != nil {
			limit = 30
		}
		offsetStr := r.URL.Query().Get("offset")
		offset, err := strconv.ParseInt(offsetStr, 10, 64)
		if err != nil {
			offset = 0
		}

		links, total, err := service.GetLinks(r.Context(), limit, offset)
		if err != nil {
			log.Printf("failed to get links: %s", err.Error())
			http.Error(w, err.Error(), 500)
			return
		}
		templates.Index.ExecuteTemplate(
			w,
			"layout.html",
			templateData{links, config.HostName, limit, offset, total},
		)
	}
}

func RedirectHandler(service services.LinkService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		slug := r.PathValue("slug")
		link, err := service.VisitLink(r.Context(), slug, &r.RemoteAddr)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		http.Redirect(w, r, link.Address, http.StatusFound)
	}
}

func AddLinkHandler(service services.LinkService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		r.ParseForm()
		req := link.AddLinkRequest{
			Name:    r.FormValue("name"),
			Slug:    r.FormValue("slug"),
			Address: r.FormValue("address"),
		}
		if _, err := service.AddLink(r.Context(), req); err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		http.Redirect(w, r, "/", http.StatusFound)
	}
}
