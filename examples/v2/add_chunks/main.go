package main

import (
	"context"
	"encoding/json"
	"io"
	"log"
	"os"

	v2 "github.com/amikos-tech/chroma-go/pkg/api/v2"
)

func main() {
	if len(os.Args) < 3 {
		log.Fatal("Usage: go run . <collection-name> <input-file>")
	}

	client, err := v2.NewHTTPClient()
	if err != nil {
		log.Fatalf("Error creating client: %v", err)
	}
	defer client.Close()

	ctx := context.Background()

	collection, err := client.GetOrCreateCollection(ctx, os.Args[1])
	if err != nil {
		log.Fatalf("Error getting collection: %v", err)
	}

	inputFile, err := os.Open(os.Args[2])
	if err != nil {
		log.Fatalf("Error opening input file: %v", err)
	}
	defer inputFile.Close()

	type chunkRecord struct {
		ID   string `json:"id"`
		Text string `json:"text"`
	}

	decoder := json.NewDecoder(inputFile)
	recordCount := 0
	for {
		var record chunkRecord
		if err := decoder.Decode(&record); err != nil {
			if err == io.EOF {
				break
			}
			log.Fatalf("Error reading input file: %v", err)
		}

		if err := collection.Add(ctx, v2.WithIDs(v2.DocumentID(record.ID)), v2.WithTexts(record.Text)); err != nil {
			log.Fatalf("Error adding chunk %q: %v", record.ID, err)
		}
		recordCount++
	}

	log.Printf("%d records added successfully", recordCount)
}
