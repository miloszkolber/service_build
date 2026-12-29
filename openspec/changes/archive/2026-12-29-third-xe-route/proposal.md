## Why

A third independently managed xe-serve model needs the existing exclusive GPU policy and shared provider without replacing either existing route.

## What Changes

Extend Gate with an optional `XE_SERVE_3` route. Preserve the existing environment keys and handoff profile. Reject incomplete catalogs and refuse ambiguous multi-resident switches. Deployment remains consumer-owned.
