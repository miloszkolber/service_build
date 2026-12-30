# Keep inference streams intact

## Why
Upstream explicit unload stops in-flight work, unlike a capacity eviction. Serving before the scheduler socket exists also causes startup proxy errors.

## What Changes
Protect each listener's models independently, wait for scheduler readiness and turn off unused private monitoring and capability probes.

## Impact
The compatibility endpoint returns a retryable conflict instead of interrupting busy models.
