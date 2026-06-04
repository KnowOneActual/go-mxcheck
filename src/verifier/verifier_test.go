package verifier

import (
	"context"
	"net"
	"strings"
	"testing"
	"time"
)

func TestVerifySyntax(t *testing.T) {
	tests := []struct {
		email   string
		isValid bool
	}{
		{"test@example.com", true},
		{"user.name+tag@domain.co.uk", true},
		{"invalid-email", false},
		{"@domain.com", false},
		{"user@", false},
		{"user@.com", false},
	}

	cfg := DefaultConfig()
	v := NewVerifier(cfg)

	for _, tc := range tests {
		t.Run(tc.email, func(t *testing.T) {
			res := v.Verify(context.Background(), tc.email)
			if res.SyntaxPassed != tc.isValid {
				t.Errorf("expected syntax check for %s to be %v, got %v", tc.email, tc.isValid, res.SyntaxPassed)
			}
			if !tc.isValid && res.IsValid {
				t.Errorf("email %s should be invalid overall", tc.email)
			}
		})
	}
}

func TestVerifyInvalidMX(t *testing.T) {
	cfg := DefaultConfig()
	v := NewVerifier(cfg)

	// Using a domain that is guaranteed not to exist/have MX records
	res := v.Verify(context.Background(), "test@thisdomaindoesnotexistatall12345.xyz")
	if res.SyntaxPassed == false {
		t.Error("expected syntax to pass for a formatted email")
	}
	if res.HasMX {
		t.Error("expected MX resolution to fail for non-existent domain")
	}
	if res.IsValid {
		t.Error("expected verification to fail overall")
	}
	if !strings.Contains(res.Error, "failed to resolve MX records") && !strings.Contains(res.Error, "no MX records found") {
		t.Errorf("expected MX lookup error, got: %s", res.Error)
	}
}

func TestCheckSMTPTimeout(t *testing.T) {
	// Start a local TCP listener to act as a mock SMTP server that hangs
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("failed to start local listener: %v", err)
	}
	defer listener.Close()

	// Accept connections in a background goroutine and keep them open without responding
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			// Keep connection open but don't write anything
			defer conn.Close()
		}
	}()

	addr := listener.Addr().String()

	// Configure verifier with a very short timeout (e.g. 50ms)
	cfg := Config{
		SenderEmail: "verifier@example.com",
		HelloHost:   "localhost",
		Timeout:     50 * time.Millisecond,
	}
	v := NewVerifier(cfg)

	// Call checkSMTP on our local hanging listener
	err = v.checkSMTP(context.Background(), addr, "test@example.com")
	if err == nil {
		t.Fatal("expected an error due to timeout, got nil")
	}

	if !strings.Contains(err.Error(), "context deadline exceeded") && !strings.Contains(err.Error(), "deadline exceeded") {
		t.Errorf("expected context deadline exceeded error, got: %v", err)
	}
}
