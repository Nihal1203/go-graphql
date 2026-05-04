package main

import (
	"fmt"
	"go-graphql/config"
	"go-graphql/graph"
	"log"
	"net/http"

	"github.com/99designs/gqlgen/graphql/handler"
)

func main() {
	config.ConnectDB()

	srv := handler.NewDefaultServer(
		graph.NewExecutableSchema(
			graph.Config{Resolvers: &graph.Resolver{}},
		),
	)

	http.Handle("/graphql", srv)
	fmt.Println("Starting Server")
	log.Fatal(http.ListenAndServe(":8086", nil))
}
