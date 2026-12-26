package funnel

import (
	"encoding/json"
	"fmt"
	"strings"
)

// Bootstrap espelha data.* de resolveAuthBootstrap (solpraia-rust).
type Bootstrap struct {
	AuthState           string `json:"auth_state"`
	NextAction          string `json:"next_action"`
	Redirect            string `json:"redirect"`
	RegistrationEnabled bool   `json:"registration_enabled"`
	TwoFactor           bool   `json:"two_factor"`
	PhoneOTPRequired    bool   `json:"phone_otp_required"`
	Billing             *Billing `json:"billing"`
	User                *struct {
		ID              int64   `json:"id"`
		Name            string  `json:"name"`
		Email           string  `json:"email"`
		Phone           string  `json:"phone"`
		EmailVerifiedAt *string `json:"email_verified_at"`
		PhoneVerifiedAt *string `json:"phone_verified_at"`
	} `json:"user"`
}

type bootstrapEnvelope struct {
	Data Bootstrap `json:"data"`
}

// ParseBootstrap decodifica corpo JSON 200 do orchestrator.
func ParseBootstrap(body []byte) (*Bootstrap, error) {
	body = []byte(strings.TrimSpace(string(body)))
	if len(body) == 0 {
		return nil, fmt.Errorf("corpo bootstrap vazio")
	}
	var env bootstrapEnvelope
	if err := json.Unmarshal(body, &env); err != nil {
		return nil, fmt.Errorf("JSON bootstrap: %w", err)
	}
	if strings.TrimSpace(env.Data.NextAction) == "" {
		return nil, fmt.Errorf("bootstrap sem data.next_action")
	}
	return &env.Data, nil
}