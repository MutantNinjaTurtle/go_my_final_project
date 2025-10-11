package main

import (
	"log"
	"os"

	"github.com/MutantNinjaTurtle/go_my_final_project/pkg/db"
	"github.com/MutantNinjaTurtle/go_my_final_project/pkg/server"
)

func main() {

	Logger := log.New(os.Stdout, "", log.LstdFlags)
	err := db.Init("scheduler.db")

	if err != nil {
		Logger.Fatal("BD not init")
	}
	defer db.Close()
	srv := server.StartServer(Logger)
	if err := srv.Server.ListenAndServe(); err != nil {
		Logger.Fatal("Server startup error, lsof -i :7540", err)
	}

}
