package main

import (
	"context"
	"log"

	"github.com/Rishi-Mishra0704/rag-programming-tutor/db"
	"github.com/Rishi-Mishra0704/rag-programming-tutor/logic"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("no .env file found, using system env")
	}

	pool := db.Connect()
	defer pool.Close()

	store := db.NewPgStore(pool)
	ollamaClient := logic.NewOllamaClient()

	log.Println("rag system ready")

	content, err := logic.ReadFile("test.md")
	if err != nil {
		log.Fatal("couldn't open file: ", err)
	}

	ctx := context.Background()

	// Save the document
	docID, err := store.SaveDocument(ctx, "test.md", "test.md")
	if err != nil {
		log.Fatal("couldn't save document: ", err)
	}
	log.Printf("saved document %s", docID)

	// Chunk, embed, and store
	chunks := logic.MakeChunks(content)
	for i, chunk := range chunks {
		embedding, err := ollamaClient.EmbedDocument(chunk)
		if err != nil {
			log.Printf("couldn't embed chunk %d: %v", i, err)
			continue
		}

		if err := store.SaveChunk(ctx, docID, chunk, i, len(chunk), embedding); err != nil {
			log.Printf("couldn't save chunk %d: %v", i, err)
			continue
		}

		log.Printf("saved chunk %d (%d dims)", i, len(embedding))
	}
}
