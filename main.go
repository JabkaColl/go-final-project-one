package main

import (
	"net/http"
	"go_final_project/pkg/db"
	"go_final_project/pkg/api"
)

func main() {
	err := db.Init("scheduler.db")
	if err != nil {
		panic(err)
	}
	defer db.DB.Close()

	api.Init()

	webDir := "./web"
	port := "7540"

	http.Handle("/", http.FileServer(http.Dir(webDir)))
	
	err = http.ListenAndServe(":"+port, nil)
	if err != nil {
		panic(err)
	}
}
