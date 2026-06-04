package cli

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/KnowOneActual/go-mxcheck/src/verifier"
)

// Run parses command line arguments and executes the requested actions.
func Run(args []string) int {
	flags := flag.NewFlagSet("go-mxcheck", flag.ExitOnError)

	var (
		bulkInput   = flags.String("bulk", "", "Path to input CSV file for bulk verification")
		outputPath  = flags.String("out", "", "Path to output file (if empty, writes to stdout)")
		workers     = flags.Int("workers", 10, "Number of concurrent workers for bulk verification")
		timeout     = flags.Duration("timeout", 5*time.Second, "Timeout for each email verification check")
		sender      = flags.String("sender", "verifier@example.com", "Sender email address for SMTP handshake")
		hello       = flags.String("hello", "localhost", "HELO/EHLO domain used for SMTP handshake")
		format      = flags.String("format", "csv", "Output format for bulk verify results (csv, json)")
	)

	// Parse flags ignoring the program name in args[0]
	if err := flags.Parse(args[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "Error parsing flags: %v\n", err)
		return 1
	}

	cfg := verifier.Config{
		SenderEmail: *sender,
		HelloHost:   *hello,
		Timeout:     *timeout,
	}
	v := verifier.NewVerifier(cfg)

	// If a bulk input file is provided
	if *bulkInput != "" {
		return runBulk(v, *bulkInput, *outputPath, *workers, *format)
	}

	// Otherwise, check if we have a positional argument for a single email
	remaining := flags.Args()
	if len(remaining) == 0 {
		fmt.Fprintln(os.Stderr, "Usage of go-mxcheck:")
		fmt.Fprintln(os.Stderr, "  go-mxcheck [flags] <email-address>")
		flags.PrintDefaults()
		return 1
	}

	email := remaining[0]
	return runSingle(v, email)
}

func runSingle(v *verifier.Verifier, email string) int {
	fmt.Fprintf(os.Stderr, "Verifying %s...\n", email)
	ctx := context.Background()
	res := v.Verify(ctx, email)

	// Output format for single is a clean JSON
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(res); err != nil {
		fmt.Fprintf(os.Stderr, "Error encoding result: %v\n", err)
		return 1
	}

	if !res.IsValid {
		return 2 // Non-zero exit code if invalid
	}
	return 0
}

type job struct {
	email string
}

func runBulk(v *verifier.Verifier, inputPath, outputPath string, numWorkers int, format string) int {
	inFile, err := os.Open(inputPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error opening input file: %v\n", err)
		return 1
	}
	defer inFile.Close()

	var outFile io.WriteCloser = os.Stdout
	if outputPath != "" {
		f, err := os.Create(outputPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error creating output file: %v\n", err)
			return 1
		}
		outFile = f
		defer outFile.Close()
	}

	// Read emails from CSV
	reader := csv.NewReader(inFile)
	records, err := reader.ReadAll()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading CSV file: %v\n", err)
		return 1
	}

	if len(records) == 0 {
		fmt.Fprintln(os.Stderr, "Input CSV is empty")
		return 1
	}

	// Determine email column
	// We'll search for a column named "email" (case-insensitive) in the header.
	// If no header, or not found, we use the first column.
	emailCol := 0
	headerParsed := false
	if len(records) > 0 {
		for i, col := range records[0] {
			cleaned := strings.ToLower(strings.TrimSpace(col))
			if cleaned == "email" || cleaned == "email_address" || cleaned == "mailbox" {
				emailCol = i
				headerParsed = true
				break
			}
		}
	}

	var emails []string
	startIndex := 0
	if headerParsed {
		startIndex = 1
	}
	for i := startIndex; i < len(records); i++ {
		if len(records[i]) > emailCol {
			email := strings.TrimSpace(records[i][emailCol])
			if email != "" {
				emails = append(emails, email)
			}
		}
	}

	if len(emails) == 0 {
		fmt.Fprintln(os.Stderr, "No emails found in input CSV")
		return 1
	}

	fmt.Fprintf(os.Stderr, "Starting bulk verification of %d emails using %d workers...\n", len(emails), numWorkers)

	jobsChan := make(chan job, len(emails))
	resultsChan := make(chan verifier.Result, len(emails))

	// Queue up all jobs
	for _, email := range emails {
		jobsChan <- job{email: email}
	}
	close(jobsChan)

	// Start worker pool
	var wg sync.WaitGroup
	ctx := context.Background()
	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range jobsChan {
				res := v.Verify(ctx, j.email)
				resultsChan <- res
			}
		}()
	}

	// Close results channel once all workers are done
	go func() {
		wg.Wait()
		close(resultsChan)
	}()

	// Write results as they arrive
	total := len(emails)
	processed := 0
	validCount := 0

	if format == "json" {
		var results []verifier.Result
		for res := range resultsChan {
			processed++
			if res.IsValid {
				validCount++
			}
			results = append(results, res)
			fmt.Fprintf(os.Stderr, "\rProgress: %d/%d (Valid: %d)", processed, total, validCount)
		}
		fmt.Fprintln(os.Stderr) // Move to next line after progress is complete

		enc := json.NewEncoder(outFile)
		enc.SetIndent("", "  ")
		if err := enc.Encode(results); err != nil {
			fmt.Fprintf(os.Stderr, "Error writing JSON output: %v\n", err)
			return 1
		}
	} else {
		// Default to CSV
		writer := csv.NewWriter(outFile)
		defer writer.Flush()

		// Write header
		header := []string{"email", "is_valid", "syntax_passed", "has_mx", "smtp_deliverable", "error", "duration_ms"}
		if err := writer.Write(header); err != nil {
			fmt.Fprintf(os.Stderr, "Error writing CSV header: %v\n", err)
			return 1
		}

		for res := range resultsChan {
			processed++
			if res.IsValid {
				validCount++
			}
			row := []string{
				res.Email,
				fmt.Sprintf("%t", res.IsValid),
				fmt.Sprintf("%t", res.SyntaxPassed),
				fmt.Sprintf("%t", res.HasMX),
				fmt.Sprintf("%t", res.SMTPDeliverable),
				res.Error,
				fmt.Sprintf("%d", res.Duration.Milliseconds()),
			}
			if err := writer.Write(row); err != nil {
				fmt.Fprintf(os.Stderr, "Error writing CSV row: %v\n", err)
				return 1
			}
			fmt.Fprintf(os.Stderr, "\rProgress: %d/%d (Valid: %d)", processed, total, validCount)
		}
		fmt.Fprintln(os.Stderr) // Move to next line after progress is complete
	}

	fmt.Fprintf(os.Stderr, "Bulk verification completed. Valid: %d/%d\n", validCount, total)
	return 0
}
