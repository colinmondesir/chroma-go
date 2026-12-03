package main

import (
	"context"
	"fmt"
	"log"

	v2 "github.com/amikos-tech/chroma-go/pkg/api/v2"
)

func main() {
	// Connect to Chroma server
	client, err := v2.NewHTTPClient()
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	ctx := context.Background()

	// Create or get a collection
	collection, _ := client.GetOrCreateCollection(ctx, "my_collection")

	// Add documents
	collection.Add(ctx,
		v2.WithIDs("doc1", "doc2"),
		v2.WithTexts("Hello world", "Goodbye world"),
	)

	// Query
	results, _ := collection.Query(ctx,
		v2.WithQueryTexts("Hello"),
		v2.WithNResults(1),
	)

	// Iterate using Rows() for ergonomic access
	//

	fmt.Printf("Query result: %v\n", results.GetDocumentsGroups()[0][0])

	//for _, row := range results.Rows() {
	//	log.Printf("Found: %s", row.ID)
	//}
}
