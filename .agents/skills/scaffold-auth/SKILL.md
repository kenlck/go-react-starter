---
name: scaffold-auth
description: Scaffold same-origin session login and backend permissions in a Go and React project when the user explicitly requests authentication scaffolding.
---

# Scaffold auth

1. Inspect the target's router, API registration, schema generator, database access, migration runner, frontend queries and build commands. Identify the resource and operation to protect. Use the requested role or ownership rule. Keep unrelated features and existing public routes intact unless the request changes their access.
2. Define an access matrix for anonymous, enrolled and privileged users. Choose an enrollment mechanism that gives the operator control over elevated privileges. For local bootstrap, read passwords privately or from standard input. Persist only adaptive password hashes. Return the same login error for unknown accounts and invalid passwords.
3. Add explicit up/down migrations for accounts and sessions. Issue a fresh cryptographically random session secret at login, store its digest, enforce expiry on every lookup and revoke on logout. Read current privileges from the server. Keep passwords, hashes and session secrets out of URLs, logs and API response bodies.
4. Use host-only HttpOnly cookies with a bounded lifetime, SameSite and Secure. Permit HTTP only for explicitly configured loopback development. Protect every unsafe browser operation including login and logout against CSRF. Check a configured trusted origin or validate a CSRF token. Keep Vite proxy requests same-origin.
5. Enforce the access matrix in the backend before reading protected data. Return 401 for missing, expired or revoked sessions and 403 for insufficient privileges. Register typed Huma operations with accurate cookie security and response contracts. Generate OpenAPI without a database, regenerate the React SDK and Query helpers, and use those outputs in the sign-in, session and protected views. Clear private cached data on identity changes.
6. Apply migrations to a disposable PostgreSQL database. Exercise enrollment, invalid and valid login, session renewal across a page reload, forbidden access, authorized access, expiry, logout and replay of the revoked cookie. Assert cookie flags, failed CSRF checks and backend status codes. Verify generation twice, strict types and the embedded executable. Run a real browser through sign-in and the protected view. Document exact commands, the permission rule and remaining deployment work.
