# <img src="Frontend/public/vault.svg" width="32"> Vault

File storage and sharing, built with Go and React. Running at [vault.grecil.in](https://vault.grecil.in/).

- Upload by drag and drop, straight from the browser to object storage
- Folders, search, sorting, preview, rename, and a trash with restore
- Share links with an optional password, expiry date and download limit
- Identical content is stored once
- Storage quota and rate limit per user

## Run it

You need Docker and a free [Clerk](https://clerk.com) application.

```bash
cp Backend/env.example Backend/.env      # set CLERK_SECRET_KEY
cp Frontend/.env.example Frontend/.env   # set VITE_CLERK_PUBLISHABLE_KEY
docker compose up -d --build
```

Open http://localhost:3000.

## Develop

```bash
docker compose up -d postgres minio

cd Backend
go run ./cmd/server
go test ./...          # uses its own database and bucket

cd Frontend
bun install
bun dev --port 3000
bun run lint
bun test
```

## API

All paths start with `/api/v1`. Requests need `Authorization: Bearer <Clerk session token>`, except the two public share routes. Errors look like `{"code": "QUOTA_EXCEEDED", "error": "Not enough storage left"}`.

| Request | Purpose |
|---|---|
| `GET /me` | Role, storage used (total and per type), saved and allowed, folders |
| `POST /uploads` | Start an upload: `name`, `folder`, `size`, `mime_type`, `hash` |
| `POST /uploads/:id/complete` | Turn the uploaded object into a file |
| `DELETE /uploads/:id` | Cancel an upload |
| `GET /files` | List: `view` (`shared`, `trash`), `search`, `folder`, `sort` (`date`, `name`, `size`), `order`, `cursor` |
| `PATCH /files/:id` | Change `name` or `folder` |
| `GET /files/:id/download` | Signed download URL, `inline=true` for a preview |
| `DELETE /files/:id` | Move to the trash |
| `PUT /files/:id/share` | Create or change the link: `password`, `expires_at`, `max_downloads` |
| `DELETE /files/:id/share` | Remove the link |
| `POST /trash/:id/restore` | Restore a file |
| `DELETE /trash/:id`, `DELETE /trash` | Delete one file, or all of the trash, for good |
| `GET /shares/:id` | Public: name, size and type of a shared file |
| `POST /shares/:id/download` | Public: signed download URL, with `password` if there is one |
| `GET /admin/stats` | Totals for users, files and storage |
| `GET /admin/users` | List users, `page` |
| `PATCH /admin/users/:id` | Change `role` or `storage_quota` |
| `DELETE /admin/users/:id` | Delete a user and their files |

`GET /health` checks the database and the storage. The first admin is set in the database: `UPDATE users SET role = 'admin' WHERE id = '<Clerk user id>'`.

## More

- [Design](design.md): how it works and why
- [Deploy on Railway](RAILWAY_DEPLOYMENT.md)
