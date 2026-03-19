package db

import (
	"context"
	"log"
	"os"
	"strconv"

	"github.com/jackc/pgx/v5/pgxpool"
)

func Connect() *pgxpool.Pool {
	pool, err := pgxpool.New(context.Background(), os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatalf("unable to connect to database: %v", err)
	}

	if err := pool.Ping(context.Background()); err != nil {
		log.Fatalf("unable to ping database: %v", err)
	}

	log.Println("connected to database")
	return pool
}

// Store defines the interface for all database operations.
type Store interface {
	SaveDocument(ctx context.Context, sourceURL, title string) (string, error)
	SaveChunk(ctx context.Context, documentID, content string, chunkIndex int, tokenCount int, embedding []float32) error
}

// PgStore implements Store backed by PostgreSQL + pgvector.
type PgStore struct {
	pool *pgxpool.Pool
}

func NewPgStore(pool *pgxpool.Pool) *PgStore {
	return &PgStore{pool: pool}
}

// SaveDocument inserts a document row and returns its UUID.
func (s *PgStore) SaveDocument(ctx context.Context, sourceURL, title string) (string, error) {
	var id string
	err := s.pool.QueryRow(ctx,
		`INSERT INTO documents (source_url, title) VALUES ($1, $2) RETURNING id`,
		sourceURL, title,
	).Scan(&id)
	return id, err
}

// SaveChunk inserts a chunk with its embedding vector.
func (s *PgStore) SaveChunk(ctx context.Context, documentID, content string, chunkIndex int, tokenCount int, embedding []float32) error {
	_, err := s.pool.Exec(ctx,
		`INSERT INTO chunks (document_id, content, chunk_index, token_count, embedding)
		 VALUES ($1, $2, $3, $4, $5::vector)`,
		documentID, content, chunkIndex, tokenCount, pgvectorLiteral(embedding),
	)
	return err
}

// pgvectorLiteral formats []float32 as a pgvector string literal "[0.1,0.2,...]".
func pgvectorLiteral(v []float32) string {
	buf := make([]byte, 0, len(v)*8)
	buf = append(buf, '[')
	for i, f := range v {
		if i > 0 {
			buf = append(buf, ',')
		}
		buf = append(buf, []byte(formatFloat32(f))...)
	}
	buf = append(buf, ']')
	return string(buf)
}

func formatFloat32(f float32) string {
	return strconv.FormatFloat(float64(f), 'f', -1, 32)
}
