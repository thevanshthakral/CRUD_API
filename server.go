package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"CRUD_API/ent"
	"CRUD_API/graph"
	"CRUD_API/middleware"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/extension"
	"github.com/99designs/gqlgen/graphql/handler/lru"
	"github.com/99designs/gqlgen/graphql/handler/transport"
	"github.com/99designs/gqlgen/graphql/playground"
	"github.com/joho/godotenv"
	"github.com/vektah/gqlparser/v2/ast"
	_ "github.com/lib/pq"
)

const defaultPort = "8081"

func main() {
	// Load environment variables from .env
	err := godotenv.Load(".env")
	if err != nil {
		log.Fatalf("Error loading .env file: %s", err)
	}

	// Get Database URL
	databaseURL := os.Getenv("Database_URL")
	if databaseURL == "" {
		log.Fatal("Database_URL environment variable is not set")
	}

	// Connect to PostgreSQL using Ent
	client, err := ent.Open("postgres", databaseURL)
	if err != nil {
		log.Fatalf("failed opening connection to postgres: %v", err)
	}
	defer client.Close()

	// Create schema if it doesn't exist
	if err := client.Schema.Create(context.Background()); err != nil {
		log.Fatalf("failed creating schema resources: %v", err)
	}

	// Set GraphQL server port
	port := os.Getenv("PORT")
	if port == "" {
		port = defaultPort
	}

	// Setup GraphQL server
	srv := handler.New(graph.NewExecutableSchema(graph.Config{Resolvers: &graph.Resolver{
		Client: client,
	}}))

	// Add supported GraphQL transports
	srv.AddTransport(transport.Options{})
	srv.AddTransport(transport.GET{})
	srv.AddTransport(transport.POST{})

	// ✅ Fix: Explicitly specify generic types for LRU caches
	srv.SetQueryCache(lru.New[*ast.QueryDocument](200)) // cache for parsed queries
	srv.Use(extension.Introspection{})
	srv.Use(extension.AutomaticPersistedQuery{
		Cache: lru.New[string](200), // cache for persisted query hashes (strings)
	})

	// Setup HTTP handlers
	http.Handle("/", playground.Handler("GraphQL playground", "/query"))
	http.Handle("/query", middleware.AuthMiddleware(srv))

	log.Printf("connect to http://localhost:%s/ for GraphQL playground", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}