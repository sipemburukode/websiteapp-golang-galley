package main

import (
	"net/http"
	"www-web-golang/db"
	"www-web-golang/handlers"
)

func main() {
	db.InitDB()

	// Routing
	http.Handle("/public/", http.StripPrefix("/public/", http.FileServer(http.Dir("public"))))
	http.HandleFunc("/", handlers.Index)
	http.HandleFunc("/create", handlers.Create)
	http.HandleFunc("/store", handlers.Store)
	http.HandleFunc("/edit", handlers.Edit)
	http.HandleFunc("/update", handlers.Update)
	http.HandleFunc("/delete", handlers.Delete)

	println("Running at http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
