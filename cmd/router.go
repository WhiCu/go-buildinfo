package main

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/whicu/buildinfo/internal/buildinfo"
)

func newRouter() http.Handler {
	info := buildinfo.Collect()

	router := chi.NewRouter()
	router.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Version", info.Version)
			next.ServeHTTP(w, r)
		})
	})

	router.Get("/", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, info)
	})

	router.Get("/version", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, map[string]string{
			"version": info.Version,
		})
	})

	router.Get("/commit", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, map[string]string{
			"commit": info.Commit,
		})
	})

	router.Get("/build-date", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, map[string]string{
			"build_date": info.BuildDate,
		})
	})

	router.Get("/go/version", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, map[string]string{
			"go_version": info.GoVersion,
		})
	})

	router.Get("/vcs/modified", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, map[string]bool{
			"vcs_modified": info.VCSModified,
		})
	})

	router.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	return router
}

func writeJSON(w http.ResponseWriter, value any) {
	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(value); err != nil {
		http.Error(w, "failed to encode response", http.StatusInternalServerError)
	}
}
