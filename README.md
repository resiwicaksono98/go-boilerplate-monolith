# Go Fiber Monolith Boilerplate

A production-ready monolith in Go + Fiber with a clean modular layout, validated configuration, structured logging, database transactions, and tooling via sqlc and dbmate.

## When to Use
- Small to medium backends that benefit from a single deployable unit
- Teams prioritizing simplicity over microservice overhead
- APIs with shared domain where in-process boundaries are sufficient
- Rapid iteration with clear, opinionated conventions
- Not ideal for highly distributed domains or complex cross-service orchestration

## What's Inside
- Lifecycle with graceful startup/shutdown
- Configuration: environment loader + safe defaults + validation
- Middleware: CORS, rate limiting, recovery, request ID, centralized error handler, ETag, Helmet, compression
- Request logging powered by zap
- Module pattern: handler → service → repository
- Database layer: context-aware operations and a transaction manager
- Healthcheck `GET /health`
- Migrations with dbmate; query code generation with sqlc
- Optional dev live reload via Air

## Getting Started
1. Set `DATABASE_URL` (see `.env.example`)
2. `make tidy`
3. `make run`

## Migrations & Codegen
- `make migrate-up`
- `make migrate-down`
- `make sqlc-generate`

