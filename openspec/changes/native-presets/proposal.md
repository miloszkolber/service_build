# Native inference presets

## Why
Generating configuration and using passthrough for chat prevents operators from using native request filters.

## What Changes
Mount scheduler YAML directly and discover aliases from the private scheduler. Keep only the Docker roster and public listener assignments in the adapter catalog.

## Impact
Deployments must mount both files before upgrading. Existing client IDs remain available.
