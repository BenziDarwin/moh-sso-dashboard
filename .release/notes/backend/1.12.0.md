# Backend 1.12.0

<!-- scoped-source-changes -->
### Source changes

Changes since `backend/v1.11.0`.

- fix(platform): verify and harden external application email (`16be13f5`)
- Test the email outbox queries against PostgreSQL (`cad1b03e`)
- Send platform email through the Gmail SMTP account when it is configured (`89b85566`)
- Optionally delete sent outbox emails after a retention period (`41d71aba`)
- Retry only failed outbox emails, in place (`a7bce7ec`)
- Apply SMTP timeouts so a silent server cannot stall email sending (`741ca35e`)
- Release email outbox rows left PROCESSING by a stopped worker (`32ec598b`)
- Back off between email outbox retries and allow each email's max\_attempts (`48d36118`)
- Merge branch 'main' of https://github.com/akileng56/moh-sso-dashboard into fix/biostat-listing (`b64f4da8`)
- Fix group member lists returned (`0ee2fa46`)
- Add status, assignment filters & action unassigned issues (`ed622c0a`)
