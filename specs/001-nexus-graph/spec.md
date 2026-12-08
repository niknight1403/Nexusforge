# WP-01: Revision-bound repository graph

An operator supplies named local Git checkouts or pre-fetched GitHub snapshots.
The scanner writes a private, versioned inventory derived only from tracked
files at HEAD. It records stack, known entrypoint names, allowlisted dependency
signals and hygiene findings. A file or dependency is evidence of presence,
never verified functionality. No source project is executed or modified.
