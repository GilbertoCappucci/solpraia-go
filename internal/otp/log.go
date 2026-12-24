package otp

import (
	"context"
	"fmt"
	"os"
	"regexp"
	"time"
)

var sixDigits = regexp.MustCompile(`\b(\d{6})\b`)

// WaitFromLog polls path for a new 6-digit code appearing after since.
// Dev: point at merged stdout of `npm run dev` / queue worker (`MAIL_MAILER=log`, SMS debug).
func WaitFromLog(ctx context.Context, path string, since time.Time, poll time.Duration) (string, error) {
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

		code, err := latestCodeAfter(path, since)
		if err != nil {
			return "", err
		}
		if code != "" && code != lastCode {
			return code, nil
		}

		time.Sleep(poll)
	}

	return "", fmt.Errorf("timeout waiting for OTP in log %q", path)
}

func latestCodeAfter(path string, since time.Time) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return "", nil
		}
		return "", err
	}

	text := string(data)
	matches := sixDigits.FindAllStringSubmatch(text, -1)
	if len(matches) == 0 {
		return "", nil
	}
	return matches[len(matches)-1][1], nil
}