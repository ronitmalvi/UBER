# user-auth

Sign-up and login for riders and drivers. Issues the JWT access tokens that
every other service (starting with `ride-service-go`) verifies.

Node 20+ · Express 5 · PostgreSQL (`pg`) · bcrypt · `jsonwebtoken` · zod

## Run

```bash
cp .env.example .env      # same DB and JWT_SECRET as the ride service
npm install
npm run dev               # or: npm start
```

Tables `app_users` and `refresh_tokens` are created on start.

## API  (`/api/v1/auth`)

| Method | Path | Body | Returns |
|---|---|---|---|
| POST | `/register` | `name, email, phone, password, role (RIDER/DRIVER)` | 201 user + tokens |
| POST | `/login` | `email, password` | user + tokens |
| POST | `/refresh` | `refresh_token` | new tokens (old refresh token is revoked) |
| POST | `/logout` | `refresh_token` | 204 |
| GET | `/me` | header `Authorization: Bearer <access_token>` | user |
| GET | `/health` (no prefix) | | |
| GET | `/metrics` (no prefix) | | Prometheus metrics (bearer token if `METRICS_TOKEN` is set) |

Token response:
```json
{ "token_type": "Bearer", "access_token": "...", "expires_in": 900, "refresh_token": "..." }
```

Access token (HS256, signed with `JWT_SECRET`): `sub` = user id, `role`, `name`,
`iss` = `uber-auth`, `aud` = `uber-api`, expires after `ACCESS_TOKEN_TTL` (15m).

Security notes:
- passwords hashed with bcrypt; login returns the same error for unknown email and wrong password
- refresh tokens are stored hashed and rotated on every use; reusing an old one logs the user out everywhere
- errors: 400 validation (with `details`), 401 auth, 409 email/phone taken

## Tests

```bash
npm test     # needs the database from .env; uses unique test emails and cleans up after itself
```
