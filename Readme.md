# RAG Programming Tutor

A Retrieval-Augmented Generation (RAG) system built in Go that ingests programming documentation, embeds it into a vector database, and enables semantic search — laying the foundation for a context-aware programming tutor.

## What This Project Does

Traditional search matches keywords. This system understands meaning. It takes programming documentation written in Markdown, breaks it into logical sections, converts each section into a vector embedding using a local embedding model (Ollama), and stores those vectors in PostgreSQL with the `pgvector` extension. At query time, a user's question is embedded the same way and the most semantically relevant chunks are retrieved — giving an LLM precise, grounded context to answer programming questions accurately.

## Architecture

```
Markdown file
     │
     ▼
  Chunker          Splits content at Markdown headings into discrete sections
     │
     ▼
  Ollama           Converts each chunk into a 768-dimensional float32 vector
  (nomic-embed-text)
     │
     ▼
  PostgreSQL       Stores documents and chunks with pgvector for similarity search
  + pgvector
```

### Key Components

| Path | Responsibility |
|---|---|
| `logic/file.go` | Reads a Markdown file from disk |
| `logic/chunking.go` | Splits content into chunks at `#` headings |
| `logic/voyage.go` | Ollama client — embeds text via `POST /api/embeddings` |
| `db/db.go` | PostgreSQL connection pool + `Store` interface + `PgStore` implementation |
| `main.go` | Orchestrates ingestion: read → chunk → embed → store |

## Database Schema

```sql
CREATE TABLE documents (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    source_url  TEXT NOT NULL,
    title       TEXT,
    created_at  TIMESTAMPTZ DEFAULT now()
);

CREATE TABLE chunks (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    document_id  UUID REFERENCES documents(id) ON DELETE CASCADE,
    content      TEXT NOT NULL,
    chunk_index  INTEGER NOT NULL,
    token_count  INTEGER,
    metadata     JSONB DEFAULT '{}',
    embedding    VECTOR(768),   -- nomic-embed-text output dimension
    created_at   TIMESTAMPTZ DEFAULT now()
);
```

## Prerequisites

- [Go 1.24+](https://golang.org/dl/)
- [PostgreSQL](https://www.postgresql.org/) with the [`pgvector`](https://github.com/pgvector/pgvector) extension enabled
- [Ollama](https://ollama.com/) running locally with the embedding model pulled

```bash
ollama pull nomic-embed-text
```

## Setup

1. Clone the repository and install dependencies:

```bash
go mod download
```

2. Create a `.env` file in the project root:

```env
DATABASE_URL=postgres://user:password@localhost:5432/yourdb
```

3. Enable `pgvector` and run the schema in your database:

```sql
CREATE EXTENSION IF NOT EXISTS vector;
-- then run the CREATE TABLE statements above
```

4. Start Ollama (it must be running on `http://localhost:11434`):

```bash
ollama serve
```

5. Run the ingestion pipeline:

```bash
go run main.go
```

## test.md — The Sample Corpus

`test.md` is a small Markdown document used to exercise the full ingestion pipeline during development. It contains short programming notes about Go arrays and slices, structured with Markdown headings so the chunker has meaningful boundaries to split on.

It is intentionally minimal — its purpose is to verify that:

- The chunker correctly splits content at `#` headings
- Each chunk is successfully embedded by Ollama
- Embeddings are stored in the database without error

In production, replace `test.md` with real documentation: language references, API docs, tutorials, or any Markdown-formatted programming content you want the tutor to draw from.

## How Chunking Works

The chunker splits the document at every line beginning with `#`. Each heading starts a new chunk that includes the heading and all following content until the next heading. This maps naturally to how programming documentation is organized — by topic — making each chunk semantically coherent and self-contained.

## Roadmap

- [ ] Semantic search query endpoint
- [ ] LLM integration for answer generation with retrieved context
- [ ] Support for ingesting multiple files or directories
- [ ] HTTP API for querying the tutor
