# Capacity-managed inference

## Why
Counting resident processes does not account for different GPU budgets.

## What Changes
Package stable llama-swap with a Docker lifecycle adapter and scoped HTTP listeners. Preserve Gate as a separate image.

## Impact
New swap-controller capability and independent tested-image publication. Deployment owns models and placement.
