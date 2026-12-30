# Native runtime ownership

## Why
Clients can share one inference endpoint and no longer require a legacy unload API. Native commands can own ephemeral Docker containers.

## What Changes
Remove the adapter and catalog, package the pinned scheduler with Docker CLI, and reconcile only explicitly labelled containers on startup.

## Impact
The deployment owner must replace the configuration, restrict public routes to inference and retire pre-created containers together. No backward compatibility with adapter configuration.
