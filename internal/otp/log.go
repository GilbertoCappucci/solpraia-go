package otp

import (
	"context"
	"fmt"
	"os"
	"regexp"
	"strings"
	"time"
	"unicode"
)

var (
	sixDigits    = regexp.MustCompile(`\b(\d{6})\b`)
	spacedSix    = regexp.MustCompile(`\d(?:\s+\d){5}`)
)

// Kind selects which log records to match.
type Kind int

const (
	KindAny Kind = iota
	KindEmailMail
	KindSMS
)

// WaitOptions configures OTP polling from a shared dev log file.
type WaitOptions struct {
	SinceOffset int64
	Email       string
	Phone       string
	Kind        Kind
}

// FileOffset returns the current byte length of path (0 if missing).
func FileOffset(path string) int64 {
	fi, err := os.Stat(path)
	if err != nil {
		return 0
	}
	return fi.Size()
}

// WaitFromLog polls path for a 6-digit code after SinceOffset, correlated to Email or Phone.
func WaitFromLog(ctx context.Context, path string, opts WaitOptions, poll time.Duration) (string, error) {
	if path == "" {
		return "", fmt.Errorf("SOLPRAIA_OTP_LOG_PATH is required to complete email/SMS verification in dev")
	}
	if poll <= 0 {
		poll = 400 * time.Millisecond
	}

	deadline, ok := ctx.Deadline()
	if !ok {
		deadline = time.Now().Add(90 * time.Second)
	}

	var lastCode string
	for time.Now().Before(deadline) {
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		default:
		}

		chunk, err := readFromOffset(path, opts.SinceOffset)
		if err != nil {
			return "", err
		}
		code := findCodeInChunk(chunk, opts)
		if code != "" && code != lastCode {
			return code, nil
		}
		if code != "" {
			lastCode = code
		}

		time.Sleep(poll)
	}

	hint := opts.Email
	if hint == "" {
		hint = opts.Phone
	}
	if hint != "" {
		return "", fmt.Errorf("timeout waiting for OTP for %q in log %q", hint, path)
	}
	return "", fmt.Errorf("timeout waiting for OTP in log %q", path)
}

func readFromOffset(path string, offset int64) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return "", nil
		}
		return "", err
	}
	if offset < 0 || offset > int64(len(data)) {
		offset = 0
	}
	return string(data[offset:]), nil
}

func findCodeInChunk(chunk string, opts WaitOptions) string {
	if strings.TrimSpace(chunk) == "" {
		return ""
	}

	email := strings.TrimSpace(strings.ToLower(opts.Email))
	phoneDigits := normalizeDigits(opts.Phone)

	var last string

	if opts.Kind == KindEmailMail || opts.Kind == KindAny {
		last = lastEmailMailCode(chunk, email)
	}
	if last != "" {
		return last
	}
	if opts.Kind == KindSMS || opts.Kind == KindAny {
		last = lastSMSCode(chunk, phoneDigits)
	}
	if last != "" {
		return last
	}

	if email == "" && phoneDigits == "" {
		return lastSixDigitsInText(chunk)
	}
	return ""
}

func lastEmailMailCode(chunk, emailLower string) string {
	lines := strings.Split(chunk, "\n")
	var last string
	for i, line := range lines {
		if !strings.Contains(line, "Mail logged") || strings.Contains(line, "Mail logged HTML") {
			continue
		}
		if emailLower != "" && !lineContainsRecipient(line, emailLower, "") {
			continue
		}
		if c := extractOTPFromMailLine(line); c != "" {
			last = c
		}
		for j := i + 1; j < len(lines) && j <= i+4; j++ {
			if !strings.Contains(lines[j], "Mail logged HTML") {
				continue
			}
			if c := extractSixDigitsFromHTMLLine(lines[j]); c != "" {
				last = c
			}
			break
		}
	}
	return last
}

func lastSMSCode(chunk, phoneDigits string) string {
	lines := strings.Split(chunk, "\n")
	var last string
	for i, line := range lines {
		if !strings.Contains(line, "SMS logged") || strings.Contains(line, "SMS logged text") {
			continue
		}
		if phoneDigits != "" && !lineContainsRecipient(line, "", phoneDigits) {
			continue
		}
		for j := i; j < len(lines) && j <= i+3; j++ {
			sub := lines[j]
			if !strings.Contains(sub, "SMS logged text") && !strings.Contains(sub, "verification code") {
				continue
			}
			if c := extractSixDigits(sub); c != "" {
				last = c
			}
		}
	}
	return last
}

func lineContainsRecipient(line, emailLower, phoneDigits string) bool {
	lower := strings.ToLower(line)
	if emailLower != "" {
		return strings.Contains(lower, emailLower)
	}
	if phoneDigits != "" {
		lineDigits := normalizeDigits(line)
		if lineDigits == "" {
			return false
		}
		return strings.HasSuffix(lineDigits, phoneDigits) ||
			strings.HasSuffix(phoneDigits, lineDigits) ||
			strings.Contains(lineDigits, phoneDigits)
	}
	return true
}

func extractOTPFromMailLine(line string) string {
	body := mailTextField(line)
	if body == "" {
		body = line
	}
	if c := extractSpacedSixDigit(body); c != "" {
		return c
	}
	if c := extractSixDigits(body); c != "" {
		return c
	}
	return ""
}

func mailTextField(line string) string {
	const prefix = `text="`
	i := strings.Index(line, prefix)
	if i < 0 {
		return ""
	}
	rest := line[i+len(prefix):]
	if end := strings.Index(rest, `" attachments=`); end >= 0 {
		return rest[:end]
	}
	if end := strings.LastIndex(rest, `"`); end >= 0 {
		return rest[:end]
	}
	return rest
}

func extractSpacedSixDigit(s string) string {
	m := spacedSix.FindString(s)
	if m == "" {
		return ""
	}
	d := normalizeDigits(m)
	if len(d) == 6 {
		return d
	}
	return ""
}

func extractSixDigits(s string) string {
	m := sixDigits.FindStringSubmatch(s)
	if len(m) < 2 {
		return ""
	}
	return m[1]
}

// extractSixDigitsFromHTMLLine reads spaced monospace codes from Mail logged HTML lines.
func extractSixDigitsFromHTMLLine(s string) string {
	if idx := strings.Index(s, "html="); idx >= 0 {
		s = s[idx+5:]
	}
	return extractSixDigitsFromLoose(s)
}

// extractSixDigitsFromLoose pulls six digits from spaced HTML (e.g. "1 2 3 4 5 6") or dense text.
func extractSixDigitsFromLoose(s string) string {
	if c := extractSixDigits(s); c != "" {
		return c
	}
	var digits strings.Builder
	for _, r := range s {
		if unicode.IsDigit(r) {
			digits.WriteRune(r)
		}
	}
	d := digits.String()
	if len(d) >= 6 {
		return d[len(d)-6:]
	}
	return ""
}

func lastSixDigitsInText(text string) string {
	all := sixDigits.FindAllStringSubmatch(text, -1)
	if len(all) == 0 {
		return ""
	}
	return all[len(all)-1][1]
}

func normalizeDigits(s string) string {
	var b strings.Builder
	for _, r := range s {
		if unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}