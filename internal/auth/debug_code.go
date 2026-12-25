package auth

import "encoding/json"

type debugCodeEnvelope struct {
	Data struct {
		DebugCode string `json:"debug_code"`
	} `json:"data"`
}

// ParseDebugCode reads data.debug_code from a solpraia-rust API response (OTP reveal).
func ParseDebugCode(body []byte) (string, bool) {
	var env debugCodeEnvelope
	if err := json.Unmarshal(body, &env); err != nil {
		return "", false
	}
	code := env.Data.DebugCode
	if len(code) != 6 {
		return "", false
	}
	for _, r := range code {
		if r < '0' || r > '9' {
			return "", false
		}
	}
	return code, true
}