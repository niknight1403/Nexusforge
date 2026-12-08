# WP-04: Repository hygiene and contract ownership

Reject tracked local credentials and generated artifacts by path before
opening any file at the candidate tree. Check high-confidence literals in
remaining tracked text without ever displaying matches, paths or values.
On PRs and ordinary pushes, also check commits introduced by the change.
Separate service ownership from evidence and deployment status.
