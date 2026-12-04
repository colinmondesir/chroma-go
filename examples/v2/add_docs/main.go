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
		log.Fatalf("Error getting collection: %v", err)
	}

	// Add documents with IDs
	err = collection.Add(ctx,
		v2.WithIDs("id1", "id2"),
		v2.WithTexts(
			"This is a document about pineapple",
			"This is a document about oranges",
		),
	)
	if err != nil {
		log.Fatalf("Error adding documents: %v", err)
	}

	log.Println("Documents added successfully")
}
