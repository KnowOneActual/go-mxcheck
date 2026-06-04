# Changelog
All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added
- Core verifier engine package (`src/verifier`) implementing RFC 5322 syntax validation, DNS MX resolution, and SMTP port 25 checks (`RCPT TO`).
- Unit tests for syntax and DNS failure modes in `src/verifier/verifier_test.go`.
- CLI framework in `src/cli` supporting:
  - Single email lookup outputting JSON.
  - Concurrently processed bulk CSV email verification using a configurable worker pool.
- HTTP microservice in `src/api` with `/healthz` and `/v1/verify` POST endpoint.
- Multi-stage `Dockerfile` targeting a secure, minimal Alpine runner.
- Comprehensive project roadmap in `ROADMAP.md` and updated `README.md`.