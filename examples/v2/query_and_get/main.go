package main

import (
	"context"
	"log"

	v2 "github.com/amikos-tech/chroma-go/pkg/api/v2"
)

func main() {
	client, err := v2.NewHTTPClient()
	if err != nil {
		log.Fatalf("Error creating client: %v", err)
	}
	defer client.Close()

	ctx := context.Background()

	collection, err := client.GetOrCreateCollection(ctx, "my_collection")
	if err != nil {
		log.Fatalf("Error getting or creatingcollection: %v", err)
	}

	// Query with text - Chroma embeds the query for you
	results, err := collection.Query(ctx,
		v2.WithQueryTexts("thus spake zarathustra", "the oracle speaks"),
	)
	if err != nil {
		log.Fatalf("Error querying: %v", err)
	}

	// Results are indexed by query
	// results.GetIDsGroups()[0] contains IDs for first query
	// results.GetIDsGroups()[1] contains IDs for second query
	log.Printf("Query 1 IDs: %v", results.GetIDGroups()[0])
	log.Printf("Query 2 IDs: %v", results.GetIDGroups()[1])
}
