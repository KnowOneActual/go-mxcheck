# Deep Email Verifier (`go-mxcheck`)

> [!NOTE]
> **Learning Journey**: Go is a new programming language for me, and this project serves as a hands-on learning experience. Expect some bumps, refactoring, and experimental changes along the way! 😊

`go-mxcheck` is a high-performance, active network lookup tool written in Go to verify if an email mailbox actually exists on the remote mail server, without ever sending an actual email.

By performing syntax verification, DNS MX record resolution, and active SMTP handshakes, `go-mxcheck` ensures registration lists are clean, bounce rates are reduced, and deliverability is maximized.

---

## Key Features

- **Active SMTP Dial Check**: Connects to target mail servers via port 25 and simulates an SMTP conversation (`EHLO` -> `MAIL FROM` -> `RCPT TO`) to determine existence.
- **DNS MX Records Lookup**: Checks if the email domain has valid mail servers, ordered by priority.
- **Syntax Validation**: Filters out malformed email strings using RFC 5322 regex validation.
- **High Concurrency Worker Pool**: Built-in CLI concurrency support to verify lists of thousands of emails in seconds using Go channels.
- **REST Microservice**: Lightweight HTTP JSON API server ready for microservice architectures.
- **Production Ready**: Multi-stage Docker integration and minimal footprint.

---

## How It Works

The verifier executes a 3-step active verification sequence:

```mermaid
graph TD
    A(["Input Email"]) --> B{"1. Syntax Validation"}
    B -->|Passed| C{"2. DNS MX Record Lookup"}
    B -->|Failed| F["Result: Invalid Format"]
    C -->|Records Found| D{"3. SMTP Dial Check"}
    C -->|No Records| G["Result: Domain Not Found"]
    D -->|RCPT TO OK 250| H["Result: Mailbox Exists"]
    D -->|RCPT TO Failed 550| I["Result: Mailbox Not Found"]
    D -->|Network Blocked / Port 25| J["Result: SMTP Check Blocked"]
```

1. **Syntax Validation**: A local check verifies the email pattern matches standard RFC 5322 structure.
2. **DNS MX Record Lookup**: Queries domain name servers for configured mail exchanger (MX) records. If none exist, the domain cannot receive mail.
3. **SMTP Dial Check**: Establishes a TCP connection to the mail server on port 25, declares a sender envelope address, and issues a `RCPT TO:<target_email>` command. If the server replies with `250 OK`, the mailbox is verified. If it replies with `550 User Not Found` (or similar), it does not exist.

---

## Installation

### Prerequisites
- [Go 1.22+](https://golang.org/dl/) (if compiling locally)
- [Docker](https://www.docker.com/) (optional)

### Build from Source
```bash
git clone https://github.com/KnowOneActual/go-mxcheck.git
cd go-mxcheck
go build -o go-mxcheck main.go
```

---

## Usage

`go-mxcheck` operates in two modes: **CLI Mode** (default) and **Microservice Mode** (via the `serve` command).

### 1. CLI Mode

#### Single Email Verification
Run verification on a single email. The result is returned in detailed JSON format.
```bash
./go-mxcheck user@example.com
```

Example JSON response:
```json
{
  "email": "user@example.com",
  "is_valid": true,
  "syntax_passed": true,
  "has_mx": true,
  "mx_records": [
    "mail.example.com"
  ],
  "smtp_deliverable": true,
  "duration": 482910292
}
```

#### Bulk Verification (CSV)
Verify lists of emails concurrently using a worker pool.
```bash
# Verify input.csv using 20 concurrent worker routines, saving output to results.csv
./go-mxcheck -bulk input.csv -out results.csv -workers 20
```

Input CSV must contain an `email` header (case-insensitive) or put emails in the first column:
```csv
email,name
test@gmail.com,Test Account
nonexistent123@yahoo.com,Unknown
```

The tool generates a CSV output:
```csv
email,is_valid,syntax_passed,has_mx,smtp_deliverable,error,duration_ms
test@gmail.com,true,true,true,true,,245
nonexistent123@yahoo.com,false,true,true,false,SMTP check failed: smtp rcpt to rejected: 550...,210
```

### 2. Microservice Mode
Run the tool as an API endpoint inside your backend architecture.

Start the server:
```bash
./go-mxcheck serve 8080
```

#### Endpoint: `POST /v1/verify`
Validate an email via JSON POST payload:
```bash
curl -X POST http://localhost:8080/v1/verify \
  -H "Content-Type: application/json" \
  -d '{"email": "user@example.com"}'
```

Response:
```json
{
  "email": "user@example.com",
  "is_valid": true,
  "syntax_passed": true,
  "has_mx": true,
  "mx_records": [
    "mail.example.com"
  ],
  "smtp_deliverable": true,
  "duration": 450123000
}
```

#### Endpoint: `GET /healthz`
Returns `200 OK` when the service is healthy.

---

## Docker Deployment

You can build and deploy `go-mxcheck` as a lightweight container.

### Build Image
```bash
docker build -t go-mxcheck:latest .
```

### Run API Container
```bash
docker run -d -p 8080:8080 --name go-mxcheck go-mxcheck:latest
```

---

## 💡 Reality Check: SMTP Verification Caveats & Best Practices

Email verification via active SMTP dial is a powerful technique, but it is **not a silver bullet**. Because it simulates an email delivery check without sending an email, mail servers have built defenses against it. Here is what you need to know to keep `go-mxcheck` working reliably:

### 1. Outbound Port 25 Blocks (The most common issue)
* **Residential & Office ISPs**: Almost all consumer ISPs block outbound traffic on Port 25 (SMTP) to prevent spam. If you run `go-mxcheck` locally, you will likely see `tcp dial error: i/o timeout`.
* **Cloud Providers**: Providers like AWS, GCP, Azure, and DigitalOcean block Port 25 by default on new accounts. You must request a Port 25 unblock from your cloud provider's support team.

### 2. IP Reputation & Rate Limiting (Why it might "stop working")
* If you run bulk verifications from a brand new or unconfigured IP, target mail servers (especially Gmail, Yahoo, Outlook) will quickly classify your queries as spam or harvesting attempts.
* They might respond with `4xx` transient blocks (greylisting), slow down your requests, or completely block/blacklist your IP.
* **To fix this**: Ensure the server running `go-mxcheck` has a dedicated IP, a valid **Reverse DNS (rDNS)** pointer, and configure a real domain as the `SenderEmail` with proper **SPF** records.

### 3. Catch-All / Accept-All Domains
* Some mail servers (e.g., corporate Office365 domains or Yahoo) are configured as **Catch-Alls**. They will respond with `250 OK` for *every* recipient name, only to silently discard or bounce the email later.
* For these domains, `go-mxcheck` can only verify the domain has MX records and accepts mail—it cannot confirm if the specific mailbox exists.

### 4. Summary: Is it a permanent solution?
Because mail servers constantly update their anti-spam algorithms, self-hosted email verification is a continuous game of **IP reputation hygiene**. If your verification results start failing or timing out after a while, it's usually because your IP address has been flagged or rate-limited by target mail exchangers. Using multiple rotating proxy servers, configuring SPF/DKIM on your sender domain, and keeping request rates moderate are the keys to long-term success.

---


## Project Roadmap
To see the plan for future releases, check the [ROADMAP.md](file:///Users/userx/github_repo/01_ACTIVE/go-mxcheck/ROADMAP.md).