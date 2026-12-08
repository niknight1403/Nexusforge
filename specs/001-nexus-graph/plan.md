# Plan

Use Git commit/tree/blob plumbing with context and output bounds. Reuse
the existing Go package manifest analyzer, preserve all HTTP contracts and
separate the standalone graph from runtime storage. Publish complete graphs
by atomic rename. Failure preserves the existing graph. API/UI integration,
new network ingestion and learned matching are outside this first change.
