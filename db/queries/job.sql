-- name: GetFreshJob :one
WITH candidate AS (
    SELECT id
    FROM "Job" AS job
    WHERE
        job.type = $1
        AND job.status = 'PENDING'
        AND job.attempts = 0
    ORDER BY job."createdAt" ASC
    LIMIT 1
    FOR UPDATE SKIP LOCKED
)
UPDATE "Job" AS j
SET
    status = 'PROCESSING',
    attempts = j.attempts + 1,
    "startedAt" = NOW(),
    "lockedAt" = NOW(),
    "heartbeatAt" = NOW(),
    "updatedAt" = NOW()
FROM candidate
WHERE j.id = candidate.id
RETURNING j.*;

-- name: GetAttemptedJob :one
WITH candidate AS (
    SELECT id
    FROM "Job" As job
    WHERE
        job.type = $1
        AND job.status = 'PENDING'
        AND job.attempts > 0
        AND attempts < job."maxAttempts"
        AND job."nextRetryAt" <= NOW()
    ORDER BY job."nextRetryAt" ASC
    LIMIT 1
    FOR UPDATE SKIP LOCKED
)
UPDATE "Job" AS j
SET
    status = 'PROCESSING',
    attempts = j.attempts + 1,
    "startedAt" = NOW(),
    "lockedAt" = NOW(),
    "heartbeatAt" = NOW(),
    "nextRetryAt" = NULL,
    "updatedAt" = NOW()
FROM candidate
WHERE j.id = candidate.id
RETURNING j.*;

-- name: GetAbandonedJob :one
WITH candidate AS (
    SELECT id
    FROM "Job" AS job
    WHERE
        job.type = $1
        AND job.status = 'PROCESSING'
        AND job."heartbeatAt" < NOW() - ($2 * INTERVAL '1 millisecond')
    ORDER BY job."heartbeatAt" ASC
    LIMIT 1
    FOR UPDATE SKIP LOCKED
)
UPDATE "Job" AS j
SET
    "startedAt" = NOW(),
    "lockedAt" = NOW(),
    "heartbeatAt" = NOW(),
    "updatedAt" = NOW()
FROM candidate
WHERE j.id = candidate.id
RETURNING j.*;

-- name: HeartBeat :exec
UPDATE "Job"
SET 
    "heartbeatAt" = NOW(),
    "updatedAt" = NOW()
WHERE id = $1;

-- name: CompletedJob :exec
UPDATE "Job"
SET
    "status" = "COMPLETED",
    "lockedAt" = NULL,
    "startedAt" = NULL,
    "nextRetryAt" = NULL,
    "heartbeatAt" = NULL,
    "completedAt" = NOW(),
    "updatedAt" = NOW()
WHERE id = $1;

-- name: FailedJob :exec
UPDATE "Job"
SET
    "status" = "FAILED",
    "error" = $2,
    "lockedAt" = NULL,
    "startedAt" = NULL,
    "nextRetryAt" = NULL,
    "heartbeatAt" = NULL,
    "updatedAt" = NOW()
WHERE id = $1;

-- name: NextAttempt :exec
UPDATE "Job"
SET
    "status" = "PENDING",
    "nextRetryAt" = NOW() + ($2 * INTERVAL '1 millisecond'),
    "lockedAt" = NULL,
    "startedAt" = NULL,
    "heartbeatAt" = NULL,
    "updatedAt" = NOW()
WHERE id = $1;