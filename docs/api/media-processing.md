# Media processing API

All endpoints require a customer session or bearer token and workspace membership.

- `GET /v1/workspaces/{id}/media/{file}/preview/{kind}` returns a short-lived signed URL for `thumbnail` or `video_preview`. A preview may be unavailable while its job is pending.
- `POST /v1/workspaces/{id}/media/archives` accepts a JSON object with a `fileIds` array and returns an archive ID. Requests are limited to 100 files and 10 GB in total.
- `GET /v1/workspaces/{id}/media/archives/{archive}` returns `queued`, `ready`, `failed` or `expired`. A ready result includes a short-lived download URL.

The original download endpoint remains available independently of preview and archive generation.
