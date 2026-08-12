// Package domain holds the plain data types the clustering package operates
// on. This is a trimmed stand-in for a larger domain package in the source
// project — only the fields the clustering logic actually touches are kept.
package domain

import (
	"errors"
	"time"
)

// ErrNotFound is returned by ClusteringStore lookups that find no row.
// In the source project this role is played by pgx.ErrNoRows; it's
// replaced here with a plain sentinel so this snippet has no database
// driver dependency.
var ErrNotFound = errors.New("domain: not found")

type EmbeddingStatus string

const (
	EmbeddingStatusPending    EmbeddingStatus = "pending"
	EmbeddingStatusProcessing EmbeddingStatus = "processing"
	EmbeddingStatusReady      EmbeddingStatus = "ready"
	EmbeddingStatusFailed     EmbeddingStatus = "failed"
)

// Article is a single ingested news item, after normalization,
// classification, and embedding.
type Article struct {
	ID              int64
	SourceID        int64
	Title           string
	NormalizedTitle string
	Snippet         string
	Topic           string
	PublishedAt     *time.Time
	FetchedAt       time.Time
	EmbeddingStatus EmbeddingStatus
	Embedding       []float32
}

// Cluster groups articles that report on the same story.
type Cluster struct {
	ID             int64
	Headline       string
	DisplayTitle   string
	Summary        string
	Topic          string
	Score          float64
	CreatedAt      time.Time
	UpdatedAt      time.Time
	LastSeenAt     time.Time
	ArticleCount   int
	SourceCount    int
	ArticlesLast6h int
}

// ClusterNeighbor is a candidate cluster returned by an ANN similarity
// search, paired with its similarity score against the query embedding.
type ClusterNeighbor struct {
	ClusterID  int64
	Similarity float64
}

// ArticleEmbedding pairs an article ID with its embedding vector.
type ArticleEmbedding struct {
	ID        int64
	Embedding []float32
}
