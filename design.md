# Design

```
            session token
 Browser ───────────────────► Go API ───► PostgreSQL   users, files, links, uploads
    │                            │
    │  signed URLs               └──────► MinIO        checks, copies and deletes objects
    └───────────────────────────────────► MinIO        file content, both ways
```

The API never handles file content. It decides who may do what and signs short-lived URLs, and the browser exchanges the bytes with storage directly. The API therefore stays small, and large files cost it nothing.

## Data

| Table | Holds |
|---|---|
| `users` | Clerk user id, role, quota |
| `file_hashes` | One row per stored object: SHA-256, size, object key |
| `user_files` | A user's file: name, folder, type, and the hash it points to |
| `share_links` | At most one link per file, with password hash, expiry and download count |
| `uploads` | Uploads in progress, which also reserve their size against the quota |

Used storage and the number of references to an object are always computed from `user_files`. Stored counters would be faster to read, but they drift as soon as one code path forgets them.

## Upload

1. The browser hashes the file and calls `POST /uploads`.
2. The API checks the quota, records the upload, and signs a `PUT` to `staging/<upload id>`. The signature covers the SHA-256 checksum and the length.
3. The browser sends the content. Storage hashes it and rejects anything that does not match.
4. `POST /uploads/:id/complete` copies the object to `blobs/<hash>` and creates the file.

**The hash is never taken on trust.** Object keys come from hashes, so a false hash would let one user replace another user's content. Making storage verify it costs the API nothing.

**Two locations.** The signed URL stays valid for 15 minutes. It only reaches the staging key, so it cannot change a file that is already complete. Abandoned objects are removed by a bucket lifecycle rule.

**Deduplication across users, shortcut only for yourself.** Content is stored once for everybody. But the upload is skipped only if you already own that content. If knowing a hash were enough, it would work as a download link for other people's files.

**Completing is idempotent.** The file takes over the upload's id. A repeated request finds that file and returns it.

## Concurrency

| Race | Solution |
|---|---|
| Last copy is deleted while the same content is uploaded | Both take a Postgres advisory lock on the hash. A row lock would not work, because the row may not exist yet. |
| Parallel uploads pass the quota check together | Row lock on the user, and pending uploads count as used |
| Several first requests create the same user | `INSERT … ON CONFLICT DO NOTHING`, then read |
| Downloads beyond the limit of a link | Check and increment in one `UPDATE` |
| Two instances migrate at once | Advisory lock around the migration |

When the last reference goes, the object is deleted before the transaction commits. If the commit then fails, the file is still listed and can be deleted again. The other order could leave objects that nothing refers to.

## Sharing

A link is a random 128-bit id that opens a page with the file's name and size. Downloading checks the expiry, password and limit, then returns a URL signed for five minutes. Nothing in the bucket is public, so removing a link works at once, apart from URLs signed in the last five minutes.

Every download carries the user's own file name. Only types that cannot run scripts open in the browser. HTML and SVG are always sent as downloads.

## Listing

Lists use keyset pagination: the cursor holds the sort value and id of the last row. Deep pages stay fast, and new uploads do not shift rows between pages. Search and sorting run in the database, because the browser only has part of the list. `ILIKE '%…%'` reads all files of one user, which is fine for thousands of files. Beyond that, a trigram index is the next step.

## Trash

Deleting hides a file and pauses its link. An hourly job deletes files after 30 days in the trash. Until then they count against the quota. The job is safe to run on several instances at once.

## Limits

- Requests pass a token bucket per user, or per address on public routes. Password attempts have a slower one.
- Forwarding headers are ignored unless `CLIENT_IP_HEADER` names the one your proxy sets, because clients can forge them.
- Buckets are kept in memory, so each instance counts for itself. More than one instance needs a shared store such as Redis.
- Session tokens are verified locally with Clerk's public keys, which are cached for an hour.
- Files are limited to `MAX_FILE_SIZE_MB`. The browser reads a whole file to hash it, so files of several hundred MB would need multipart uploads with a checksum per part.
