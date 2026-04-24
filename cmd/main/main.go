package main

import (
	"log"
	"net/http"

	"github.com/Satvik-Srivastava/go-bookstore/pkg/routes"
	"github.com/gorilla/mux"
	_ "github.com/jinzhu/gorm/dialects/mysql"
)

func main() {
	r := mux.NewRouter()
	routes.RegisterBookStoreRoutes(r) // we have made the func that take router in the routes file
	// now we are creating a server
	http.Handle("/", r)
	log.Fatal(http.ListenAndServe("localhost:9010", r))
}
