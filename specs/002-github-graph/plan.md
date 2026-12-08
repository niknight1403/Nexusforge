# Plan
Add an opt-in format to the authenticated scan endpoint without changing the
legacy contract. Resolve the visible repository and commit on every request.
Reuse WP-01 tree classification, read verified blobs for allowlisted
configs only and cache by repository, commit and parser version. Return
normalized fixed indicators, not text, unknown paths or credentials.
