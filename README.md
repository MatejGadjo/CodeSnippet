# Incremental Article Clustering

Go, no external dependencies beyond the standard library.

> **This is a code sample extracted from a production news aggregator**, not
> a standalone app. It's trimmed down to the clustering logic and its
> immediate dependencies so it reads and compiles on its own — it doesn't
> include the database layer, embedding model, HTTP API, or ingestion
> pipeline that make up the real service.
>
> A few pieces that live elsewhere in the source project are **stubbed here
> for portability**, noted inline where it matters:
> - `domain/` is a trimmed copy of the real domain package — only the fields
>   this code touches are kept.
> - `Logger` (in `clustering/dependency.go`) replaces a `zap`-based logger
>   wrapper with a two-method interface, so this snippet has no logging
>   library dependency.
> - `domain.ErrNotFound` replaces `pgx.ErrNoRows`, so this snippet has no
>   database driver dependency.
> - There's no concrete `ClusteringStore` implementation. In production it's
>   Postgres + `pgvector`; here it's left as an interface, which is also how
>   the real code keeps clustering logic unit-testable against a fake store.
>
> Everything else — the algorithm, the concurrency handling, the comments
> explaining *why* — is unmodified.

## What this does

Groups incoming news articles into story clusters using their embedding
vectors, so the aggregator can show "12 sources reporting on X" as one card
instead of 12 separate articles. New articles arrive continuously and must
be assigned to a cluster (or spawn a new one) in real time, concurrently,
without duplicate clusters forming for the same story.

## The interesting parts

**Two-stage nearest-neighbor search** (`clustering/incremental.go`,
`bestClusterByEmbedding`). Stage 1 does a cheap ANN lookup against cluster
*centroids* to narrow the field to a handful of plausible candidates. Stage
2 re-scores those candidates against each cluster's *single nearest member
article* rather than its centroid — a centroid drifts as a cluster grows,
and comparing against the blended average can pull in an article that no
individual member actually resembles. Comparing against the nearest real
member keeps a cluster honest about what it actually contains.

**Bounded cluster growth** (`MaxClusterAgeHours`). Without a cap, a
cluster's "last seen" timestamp keeps sliding forward on every new article,
so it never ages out of the matching window and can absorb unrelated
follow-up stories indefinitely (the comment in the code gives a concrete
example: a "wildfire" cluster merging fires from three different countries
over a week).

**Race-safe find-or-create** (`clustering/cluster_service.go`,
`AssignArticle`). Articles are clustered concurrently on a shared worker
pool. Without synchronization, a burst of articles about the same breaking
story can each see "no matching cluster yet" and each create their own,
fragmenting one story across several clusters. A mutex serializes just the
find-or-create decision (read candidates → decide → create/attach), with a
`defer`+`recover` around the critical section so a panic mid-transaction
can't leak the lock and deadlock every future assignment — which is a
failure mode the comment notes was observed in production.

**Embedding-aware display titles** (`deriveClusterDisplayTitleFromArticles`).
The headline shown for a cluster isn't just "the first article's title" —
each candidate title is scored on length/noise heuristics (penalizing
"BREAKING:", "WATCH:", etc.) and then boosted by its embedding similarity to
the cluster's centroid, so the article picked is both well-formed *and*
representative of what the cluster is actually about.

## Layout

```
domain/      trimmed data types (Article, Cluster, ClusterNeighbor, ...)
ranking/     ComputeClusterScore — pure function, cluster importance scoring
clustering/  the clustering service and algorithm
  dependency.go     ClusteringStore + Logger interfaces
  cluster_service.go  AssignArticle — the concurrency-safe entry point
  incremental.go      the matching/scoring/title-selection algorithm
```

`ranking` is included because cluster scores are recomputed as part of
assignment (`computeClusterScoreFromStats`); it's a separate package in the
source project too, since it's also used by the ranking/feed side of the
app independently of clustering.

## Running it

```
go build ./...
go test ./...
```

`go vet` and the `ranking` package's tests (which pin down expected scores
for a range of recency/diversity/velocity scenarios) both pass as-is. There
are no tests for `clustering/` in this snippet, since exercising
`AssignArticle` meaningfully needs a fake `ClusteringStore`.
