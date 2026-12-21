# Media processing

The worker verifies the uploaded size, SHA-256 and content type while streaming the original to ClamAV. A scanner error leaves the upload in verification for River to retry. A detected infection rejects the upload. The verified media record and its processing job are committed together.

Install FFmpeg with libx264, ffprobe, libvips tools and a maintained ClamAV daemon on worker hosts. Set FENLOW_CLAMD_SOCKET to the daemon's private Unix socket when storage is enabled. Configure and monitor signature updates, StreamMaxLength, MaxFileSize and MaxScanSize for the supported upload sizes. Enable AlertExceedsMax so a scan exceeding configured limits is rejected. ClamAV has engine limits that may preclude scanning very large originals. Establish a supported size policy before release.

The worker streams originals to a temporary directory, generates a JPEG thumbnail and an eight-second silent video preview for MP4 files, and records dimensions and available duration. Original objects remain unchanged. Derivatives are private objects in the same provider and bucket. Authorized workspace members receive short-lived signed URLs. System-generated previews are excluded from customer original-file quota accounting.

Provide bounded temporary disk space, CPU and memory, and isolate media tools from network access and application secrets. Monitor failed River jobs and clean orphaned derivative objects when removing media. Existing uploads require a backfill before previews are available.

The hosted CI media job exercises actual image/video tools and a ClamAV daemon with a synthetic test signature. Production signatures and provider integrations require staging verification.
