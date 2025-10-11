package server

import (
	"log"
	"net/http"
	"time"

	"github.com/MutantNinjaTurtle/go_my_final_project/pkg/api"
)

const (
	webDir = "./web"
)

type Server struct {
	Logger *log.Logger
	Server *http.Server
}

func StartServer(logger *log.Logger) *Server {
	//webDir := "./web"
	mux := http.NewServeMux()
	//mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
	//	http.ServeFile(w, r, filepath.Join(webDir, "index.html"))
	//})
	api.Init(mux)
	mux.Handle("/", http.FileServer(http.Dir(webDir)))

	server := &http.Server{
		Addr:         ":7540",
		Handler:      mux,
		ErrorLog:     logger,
		ReadTimeout:  5 * time.Millisecond,
		WriteTimeout: 10 * time.Millisecond,
		IdleTimeout:  15 * time.Millisecond,
	}
	return &Server{
		Logger: logger,
		Server: server,
	}
}
