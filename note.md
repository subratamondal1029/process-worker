# Note
```bash
ffmpeg -y -threads 1 -i /tmp/input.mp4 \
  -vf "scale='min(1920,iw)':'min(1080,ih)':force_original_aspect_ratio=decrease,scale=trunc(iw/2)*2:trunc(ih/2)*2" \
  -c:v libx264 -preset veryfast -crf 24 -rc-lookahead 10 -refs 1 \
  -pix_fmt yuv420p -movflags +faststart \
  -c:a aac -b:a 128k /tmp/output.mp4
```

```bash
cwebp -q 80 /tmp/input.jpg -o /tmp/output.webp
```

```Javascript
import sharp from 'sharp';

sharp.cache(false);
sharp.concurrency(1);

await sharp('/tmp/input-image')
  .rotate() // preserves EXIF orientation
  .webp({ quality: 80 })
  .toFile('/tmp/output.webp');

```

```sql
WITH next_job AS (
    SELECT id
    FROM media_jobs
    WHERE status = 'PENDING'
    ORDER BY created_at ASC
    LIMIT 1
    FOR UPDATE SKIP LOCKED
)
UPDATE media_jobs
SET status = 'PROCESSING',
    started_at = NOW(),
    attempts = attempts + 1
FROM next_job
WHERE media_jobs.id = next_job.id
RETURNING media_jobs.id, media_jobs.input_key, media_jobs.media_type;
```

```Dockerfile
FROM golang:1.23-bookworm AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o worker .

FROM debian:bookworm-slim
RUN apt-get update && apt-get install -y --no-install-recommends \
    ca-certificates ffmpeg webp \
    && rm -rf /var/lib/apt/lists/*
COPY --from=builder /app/worker /usr/local/bin/worker
ENV GOMEMLIMIT=60MiB
CMD ["worker"]
```