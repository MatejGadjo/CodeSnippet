package clustering

import (
	"context"
	"time"

	"clusteringsnippet/domain"
)

// Logger is the small logging surface ClusteringService needs. In the
// source project this is a *zap.SugaredLogger wrapper; it's narrowed to an
// interface here so this snippet has no logging library dependency.
type Logger interface {
	Warnw(msg string, keysAndValues ...any)
	Errorw(msg string, keysAndValues ...any)
}

// ClusteringStore is the persistence surface ClusteringService needs. It's
// intentionally narrow (interface segregation) — this is the exact set of
// queries clustering requires, not the full storage layer. In the source
// project it's backed by Postgres + pgvector; a fake/in-memory
// implementation is enough to unit-test ClusteringService against it.
type ClusteringStore interface {
	// read
	GetArticleByID(ctx context.Context, id int64) (domain.Article, error)
	GetArticleEmbedding(ctx context.Context, id int64) ([]float32, error)
	GetClusterIDForArticle(ctx context.Context, articleID int64) (int64, error)
	FindSimilarClusterNeighbors(ctx context.Context, embedding []float32, hours, maxNeighbors, maxAgeHours int) ([]domain.ClusterNeighbor, error)
	FindNearestArticleSimilarityInClusters(ctx context.Context, embedding []float32, clusterIDs []int64) ([]domain.ClusterNeighbor, error)
	GetClusterByID(ctx context.Context, id int64) (domain.Cluster, error)
	GetRecentArticleCount(ctx context.Context, clusterID int64) (int64, error)
	GetArticlesInCluster(ctx context.Context, clusterID int64) ([]domain.Article, error)
	GetArticleEmbeddingsByIDs(ctx context.Context, ids []int64) ([]domain.ArticleEmbedding, error)

	// write
	CreateCluster(ctx context.Context, headline, summary, displayTitle, topic string, lastSeenAt time.Time) (int64, error)
	InsertClusterSource(ctx context.Context, clusterID, sourceID int64) error
	AttachArticleToCluster(ctx context.Context, clusterID, articleID int64) error
	InsertClusterVector(ctx context.Context, clusterID int64, vector []float32, articleCount int) error
	UpdateClusterScoreValue(ctx context.Context, id int64, score float64) error
	UpdateClusterDisplayTitle(ctx context.Context, id int64, displayTitle string) error

	// transactional
	AttachAndUpdateVector(ctx context.Context, clusterID, articleID, sourceID int64, lastSeenAt time.Time, embedding []float32) (bool, error)
}
