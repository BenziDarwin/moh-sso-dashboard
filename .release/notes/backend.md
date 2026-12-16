# Backend 1.27.7

<!-- scoped-source-changes -->
### Source changes

Changes since `backend/v1.27.6`.

- Release backend/core v0.2.0 (`c362ee0b`)
- Docs: every flow core implements for connected applications (`f575d20c`)
- Docs: one start-here guide for building a connected application (`bec89dd3`)
- Core: sign-in gate and back-channel logout for connected applications (`4e3b3c5c`)
- Create missing Keycloak access roles on manifest import (`e1a6cd37`)
- Check access roles in Keycloak before validating an application (`c8a4ac66`)
- Log why client onboarding failed (`5ff6389a`)
- Verify onboarded clients' redirect URIs regardless of order (`b147ee51`)
- Give the development bypass user a UUID id (`38179463`)
- Serve document templates by id (`236054db`)
- Upload to plain-HTTP S3 endpoints with non-seekable bodies (`690eae67`)
- Read imported documents from their own storage location (`d6c2996b`)
