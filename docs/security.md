# Security Notes

## JWT Whitelist

JWTs include `jti`, user identity, authority, and expiry. Login stores the active token id in Redis under `admin:token:access:{jti}` and links it to the user under `admin:user:tokens:{userId}`.

Logout removes the current token whitelist entry. Password change, user disable, user delete, and role changes invalidate that user's active token set.

## Passwords

Passwords are hashed with bcrypt before storage. Plaintext passwords are accepted only at API boundaries for login, creation, and password reset flows.

## Authorization

Casbin policies use authority id, request path, and HTTP method. Super admin authority `888` is treated as fully privileged. Other authorities must have explicit policy rows for protected APIs.

## JWT Blacklist

The project uses a Redis whitelist rather than a blacklist. This makes logout and account-level invalidation immediate without waiting for JWT expiry.

## Production Requirements

- Replace development JWT secrets before deployment.
- Keep database and Redis passwords out of Git.
- Serve over HTTPS behind a trusted reverse proxy.
- Restrict upload size and allowed file types for production workloads.
- Store uploaded files outside the executable tree when using persistent infrastructure.

