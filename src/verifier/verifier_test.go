package verifier

import (
	"context"
	"strings"
	"testing"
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
