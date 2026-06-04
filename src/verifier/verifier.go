package verifier

import (
	"context"
	"fmt"
	"net"
	"net/smtp"
	"regexp"
	"strings"
	"time"
)

// Email regex pattern (RFC 5322 compliant syntax validation)
var emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)

// Result contains the breakdown of the email verification process.
type Result struct {
	Email           string        `json:"email"`
	IsValid         bool          `json:"is_valid"`
	SyntaxPassed    bool          `json:"syntax_passed"`
	HasMX           bool          `json:"has_mx"`
	MXRecords       []string      `json:"mx_records,omitempty"`
	SMTPDeliverable bool          `json:"smtp_deliverable"`
	Error           string        `json:"error,omitempty"`
	Duration        time.Duration `json:"duration"`
}

// Config holds options for the verification process.
type Config struct {
	SenderEmail string        // The email address used in the MAIL FROM command.
	HelloHost   string        // The host identifier used in HELO/EHLO commands.
	Timeout     time.Duration // General timeout for DNS and TCP connections.
}

// DefaultConfig returns a configuration with sensible default values.
func DefaultConfig() Config {
	return Config{
		SenderEmail: "verifier@example.com",
		HelloHost:   "localhost",
		Timeout:     5 * time.Second,
	}
}

// Verifier handles the active network verification steps.
type Verifier struct {
	config Config
}

// NewVerifier creates a new Verifier instance with configuration.
func NewVerifier(config Config) *Verifier {
	if config.SenderEmail == "" {
		config.SenderEmail = "verifier@example.com"
	}
	if config.HelloHost == "" {
		config.HelloHost = "localhost"
	}
	if config.Timeout <= 0 {
		config.Timeout = 5 * time.Second
	}
	return &Verifier{config: config}
}

// Verify performs syntax check, DNS MX lookup, and active SMTP verification.
func (v *Verifier) Verify(ctx context.Context, email string) Result {
	startTime := time.Now()
	result := Result{
		Email: email,
	}

	// 1. Syntax Validation
	if !emailRegex.MatchString(email) {
		result.SyntaxPassed = false
		result.Error = "invalid syntax format"
		result.Duration = time.Since(startTime)
		return result
	}
	result.SyntaxPassed = true

	// Parse domain from email
	parts := strings.Split(email, "@")
	if len(parts) != 2 {
		result.Error = "invalid email structure after regex match"
		result.Duration = time.Since(startTime)
		return result
	}
	domain := parts[1]

	// 2. DNS MX Record Lookup
	resolver := &net.Resolver{}
	dnsCtx, dnsCancel := context.WithTimeout(ctx, v.config.Timeout)
	defer dnsCancel()

	mxRecords, err := resolver.LookupMX(dnsCtx, domain)
	if err != nil {
		result.HasMX = false
		result.Error = fmt.Sprintf("failed to resolve MX records: %v", err)
		result.Duration = time.Since(startTime)
		return result
	}

	if len(mxRecords) == 0 {
		result.HasMX = false
		result.Error = "no MX records found for domain"
		result.Duration = time.Since(startTime)
		return result
	}

	result.HasMX = true
	result.MXRecords = make([]string, len(mxRecords))
	for i, mx := range mxRecords {
		result.MXRecords[i] = strings.TrimSuffix(mx.Host, ".")
	}

	// 3. SMTP Dial & RCPT TO Check
	// Attempt to check SMTP delivery using the primary MX record (lowest preference number is preferred by LookUpMX).
	smtpErr := v.checkSMTP(ctx, result.MXRecords[0], email)
	if smtpErr != nil {
		result.SMTPDeliverable = false
		result.Error = fmt.Sprintf("SMTP check failed on %s: %v", result.MXRecords[0], smtpErr)
	} else {
		result.SMTPDeliverable = true
		result.IsValid = true // Valid only if it passes SMTP RCPT TO
	}

	result.Duration = time.Since(startTime)
	return result
}

// checkSMTP establishes a TCP connection to the mail server on port 25, initiates the SMTP handshake, and checks RCPT TO.
func (v *Verifier) checkSMTP(ctx context.Context, mxHost string, targetEmail string) error {
	smtpCtx, cancel := context.WithTimeout(ctx, v.config.Timeout)
	defer cancel()

	dialer := &net.Dialer{
		Timeout: v.config.Timeout,
	}

	address := mxHost
	if !strings.Contains(mxHost, ":") {
		address = net.JoinHostPort(mxHost, "25")
	}

	conn, err := dialer.DialContext(smtpCtx, "tcp", address)
	if err != nil {
		return fmt.Errorf("tcp dial error: %w (port 25 might be blocked by your network provider)", err)
	}
	defer conn.Close()

	// Background goroutine to handle context cancellation/timeout
	done := make(chan struct{})
	defer close(done)

	go func() {
		select {
		case <-smtpCtx.Done():
			conn.Close()
		case <-done:
		}
	}()

	// Create SMTP Client
	client, err := smtp.NewClient(conn, mxHost)
	if err != nil {
		if smtpCtx.Err() != nil {
			return smtpCtx.Err()
		}
		return fmt.Errorf("failed to create smtp client: %w", err)
	}
	defer client.Close()

	// Issue Hello command
	if err := client.Hello(v.config.HelloHost); err != nil {
		if smtpCtx.Err() != nil {
			return smtpCtx.Err()
		}
		return fmt.Errorf("smtp hello command failed: %w", err)
	}

	// Declare Envelope Sender
	if err := client.Mail(v.config.SenderEmail); err != nil {
		if smtpCtx.Err() != nil {
			return smtpCtx.Err()
		}
		return fmt.Errorf("smtp mail from failed: %w", err)
	}

	// Verify Target Recipient
	if err := client.Rcpt(targetEmail); err != nil {
		if smtpCtx.Err() != nil {
			return smtpCtx.Err()
		}
		// If the recipient is rejected (e.g. 550 User Not Found), client.Rcpt returns an error.
		// We want to differentiate between a hard rejection (mailbox does not exist) and temporary errors or server drops.
		return fmt.Errorf("smtp rcpt to rejected: %w", err)
	}

	return nil
}
