# Roadmap: Deep Email Verifier (go-mxcheck)

This roadmap outlines the development plan and future milestones for the Deep Email Verifier (`go-mxcheck`). It covers core engine capabilities, CLI enhancements, microservice features, robustness, and production deployment.

---

## Milestone 1: Core Verification Engine (Phase 1)
Implement the fundamental active network lookup stages for verifying single email addresses without sending actual emails.
- [x] **Syntax Validation**: Validate email format against RFC 5322 regex.
- [x] **DNS MX Lookup**: Resolve MX records using standard Go resolver (`net.LookupMX`), sorted by preference.
- [x] **SMTP Handshake & Check**: Dial mail server on port 25, issue `HELO`/`EHLO`, `MAIL FROM`, and check `RCPT TO` response (expecting `250 OK`, detecting `550 NoSuchUser` or other rejections).
- [ ] **Configurable TCP/SMTP Timeouts**: Prevent hanging checks.
- [ ] **Unit Tests**: Unit tests with mock SMTP/MX handlers.

## Milestone 2: Concurrency & CLI Interface (Phase 2)
Provide a feature-rich Command Line Interface (CLI) capable of bulk email verification with high performance.
- [ ] **CLI Commands**:
  - `verify <email>`: Instantly check a single email address with detailed step-by-step console logs.
  - `bulk -i <input.csv> -o <output.csv>`: Bulk verify lists.
- [ ] **Worker Pool Concurrency**: Goroutine-based pool to verify hundreds of emails concurrently with safe shared state.
- [ ] **Format Exporters**: Output results in CSV, JSON, or plain text formats.
- [ ] **Graceful Shutdown**: Handle OS signals (SIGINT/SIGTERM) to clean up connections and flush output.

## Milestone 3: Robustness & Anti-Greylisting (Phase 3)
Add resilience to handle real-world mail server quirks, rate limits, and network volatility.
- [ ] **Retries with Exponential Backoff**: Retry on transient network drops or temporary SMTP errors (4xx codes).
- [ ] **Custom DNS Resolvers**: Support overriding system DNS to query public/private DNS directly (e.g., 8.8.8.8, 1.1.1.1) to avoid local caching issues.
- [ ] **Greylisting & Blocklist Mitigation**:
  - Detect and report greylisting (typical 4xx deferments).
  - Configurable `MAIL FROM` envelope sender (essential since some servers reject checks from empty/generic senders).
- [ ] **Cache Layer**: Optional in-memory cache for domain MX lookups to reduce DNS queries during bulk runs.

## Milestone 4: Containerized HTTP API / Microservice (Phase 4)
Expose the verifier as a lightweight, scalable REST microservice for backend integrations.
- [ ] **JSON HTTP API**:
  - `POST /v1/verify`: JSON payload returns detailed breakdown of syntax, MX, and SMTP steps.
  - `POST /v1/verify/bulk`: Start background bulk jobs returning a job ID to poll status.
- [ ] **Health & Readiness Endpoints**: `/healthz` and `/readyz` for Kubernetes probes.
- [ ] **Rate Limiting**: IP-based or API-token-based rate limiting.
- [ ] **Structured Logging**: Structured JSON logs using `slog` for cloud logging solutions.
- [ ] **Prometheus Metrics**: Expose metrics like request count, latencies, MX failures, and SMTP timeouts.

## Milestone 5: Deployment & DevOps (Phase 5)
Simplify production deployments and continuous delivery pipelines.
- [ ] **Docker Packaging**: Multi-stage lightweight scratch/alpine-based Docker image.
- [ ] **Docker Compose**: Set up api, cache, and logging sidecars.
- [ ] **GitHub Actions**: CI pipeline for linting, testing, and automated Docker image builds.
- [ ] **Kubernetes Deployment Manifests**: Sample manifests including ConfigMaps, Secrets, and horizontal pod autoscalers.
