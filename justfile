# MORGIANA — custom observability spike (PAUSED; live obs is /data/observability)
# `just` with no args lists recipes.

_default:
    @just --list

dev:
    bun --watch src/index.ts

start:
    bun run src/index.ts

typecheck:
    bunx tsc --noEmit

# containerized run
up:
    docker compose up -d --build

down:
    docker compose down
