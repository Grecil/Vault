# Deploy on Railway

Create a project with four services. Give the backend, the frontend and MinIO a public domain. Browsers exchange files with MinIO directly, so it cannot stay private.

![Services](railway_architecture.png)

**PostgreSQL**: add it from Railway's database menu.

**minio**: image `cgr.dev/chainguard/minio:latest`, start command `minio server /data`, a volume at `/data`, and port 9000 for the public domain.

```
MINIO_ROOT_USER=<name>
MINIO_ROOT_PASSWORD=<long random password>
RAILWAY_RUN_UID=0
```

**backend**: this repository with root directory `/Backend` and `Dockerfile.railway`.

```
DATABASE_URL=${{Postgres.DATABASE_URL}}
CLERK_SECRET_KEY=sk_live_xxx
APP_URL=https://${{frontend.RAILWAY_PUBLIC_DOMAIN}}
CLIENT_IP_HEADER=X-Real-IP
MINIO_ENDPOINT=${{minio.RAILWAY_PRIVATE_DOMAIN}}:9000
MINIO_PUBLIC_URL=https://${{minio.RAILWAY_PUBLIC_DOMAIN}}
MINIO_ACCESS_KEY=${{minio.MINIO_ROOT_USER}}
MINIO_SECRET_KEY=${{minio.MINIO_ROOT_PASSWORD}}
```

[env.example](Backend/env.example) lists the optional settings. The backend creates the bucket and its rules when it starts.

**frontend**: this repository with root directory `/Frontend` and `Dockerfile.railway`. Both values are compiled into the bundle, so a change needs a new build.

```
VITE_API_URL=https://${{backend.RAILWAY_PUBLIC_DOMAIN}}/api/v1
VITE_CLERK_PUBLISHABLE_KEY=pk_live_xxx
```

Then open `https://<backend>/health`. It reports whether the database and the storage can be reached.

## Upgrading from version 1

The backend updates the database when it starts. Existing files and share links keep working. Back up the database first, because version 1 cannot run on it afterwards.

- Give MinIO a public domain and add `MINIO_PUBLIC_URL`, or uploads, downloads and previews fail.
- Add `APP_URL`, or old share links redirect to localhost.
- Add `CLIENT_IP_HEADER`, or all visitors share one rate limit.
- Raise `RATE_LIMIT_PER_SECOND` and `RATE_LIMIT_BURST_SIZE` if you had set the old defaults of 2 and 5.
- `SERVER_PORT`, `GIN_MODE`, `RATE_LIMIT_ENABLED` and `VITE_API_BASE_URL` no longer do anything.
- Deploy the backend and the frontend together, since the API has changed.
