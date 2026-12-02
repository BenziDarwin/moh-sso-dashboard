# Backend 1.14.0

<!-- scoped-source-changes -->
### Source changes

Changes since `backend/v1.13.0`.

- Fall back to Go when the weekly status SQL fails (`2024fdac`)
- Compute weekly disease status from facility facts (`18690d5e`)
- Regenerate sqlc models for the source-row ledger (`9a9d7928`)
- Import the data and eidsr tables automatically (`5939cdb2`)
- Pin the Observatory connection to the surveillance schema (`69c77af8`)
