package simulator

import "time"

// HumanAgent ficha de um usuário humano simulado contra o solpraia-rust.
// Campos espelham o que o simulador pode enviar à API (register, login, settings, billing).
type HumanAgent struct {
	Meta        AgentMeta       `json:"meta"`
	Personality Personality     `json:"personality"`
	Identity    Identity        `json:"identity"`
	Credentials Credentials     `json:"credentials"`
	Contact     Contact         `json:"contact"`
	Client      ClientProfile   `json:"client"`
	Locale     LocaleProfile   `json:"locale"`
	AuthPath   AuthPath        `json:"auth_path"` // register_new | login_existing
	Security   SecurityProfile `json:"security"`
	Billing    BillingIntent   `json:"billing"`
	Behavior   Behavior        `json:"behavior"`
	Scenario   Scenario        `json:"scenario"`
}

// AgentMeta identifica o agente na execução (lote gerado em runtime).
type AgentMeta struct {
	AgentID             string    `json:"agent_id"`
	BatchID             string    `json:"batch_id,omitempty"`
	Index               int       `json:"index,omitempty"`
	IdentityMode        string    `json:"identity_mode"` // indexed | random
	PersonalityRNGSeed  int64     `json:"personality_rng_seed"`
	Replayable          bool      `json:"replayable"` // true se -seed foi passado no CLI
	CreatedAt           time.Time `json:"created_at"`
}

// Identity dados de exibição (register name, perfil futuro).
type Identity struct {
	DisplayName string `json:"display_name"`
	GivenName   string `json:"given_name"`
	FamilyName  string `json:"family_name"`
	Nickname    string `json:"nickname,omitempty"`
}

// Credentials autenticação — únicos por agente gerado.
type Credentials struct {
	Email                string `json:"email"`
	Password             string `json:"password"`
	PasswordConfirmation string `json:"password_confirmation"`
}

// Contact telefone (formato BR na UI; E.164 na API após normalização).
type Contact struct {
	PhoneDisplay string `json:"phone_display"`
	PhoneE164    string `json:"phone_e164"`
}

// AuthMode como o agente fala com a API no simulador.
type AuthMode string

const (
	AuthModeSessionCookie AuthMode = "session_cookie"
	AuthModeBearerToken   AuthMode = "bearer_token"
)

// ClientProfile dispositivo / cliente HTTP.
type ClientProfile struct {
	DeviceName    string   `json:"device_name"`
	AuthMode      AuthMode `json:"auth_mode"`
	RememberLogin bool     `json:"remember_login"`
}

// LocaleProfile preferências de idioma (updateUserLocale, Accept-Language futuro).
type LocaleProfile struct {
	UILocale string `json:"ui_locale"`
}

// AuthPath entrada no funil.
type AuthPath string

const (
	AuthPathRegisterNew    AuthPath = "register_new"
	AuthPathLoginExisting  AuthPath = "login_existing"
)

// SecurityProfile capacidades de segurança (cenários futuros).
type SecurityProfile struct {
	TwoFactorEnabled bool   `json:"two_factor_enabled"`
	TOTPSecret       string `json:"totp_secret,omitempty"`
	PasskeyCapable   bool   `json:"passkey_capable"`
}

// BillingIntent intenção antes do onboarding de plano (stage/select/confirm).
type BillingIntent struct {
	PlanIntent          string `json:"plan_intent"`
	PaymentMethodIntent string `json:"payment_method_intent"`
}

// Behavior pausas amostradas no spawn + tolerância OTP (valores do human-template.json).
type Behavior struct {
	AuthThinkMS             int  `json:"auth_think_ms"`
	ThinkDelayMS            int  `json:"think_delay_ms"`
	OTPRetryMax             int  `json:"otp_retry_max"`
	ResendCooldownRespect   bool `json:"resend_cooldown_respect"`
	ResendCooldownEmailSec  int  `json:"resend_cooldown_email_sec"`
	ResendCooldownPhoneSec  int  `json:"resend_cooldown_phone_sec"`
}

// Scenario objetivo do run (até onde o simulador deve ir).
type Scenario struct {
	Goal      string `json:"goal"`
	StopAfter string `json:"stop_after,omitempty"`
}