package simulator

// SubstVars mapeia a ficha para placeholders do apitest/envsubst (${EMAIL}, etc.).
func (a *HumanAgent) SubstVars() map[string]string {
	if a == nil {
		return nil
	}
	return map[string]string{
		"EMAIL":    a.Credentials.Email,
		"PASSWORD": a.Credentials.Password,
		"PHONE":    a.Contact.PhoneDisplay,
		"NAME":     a.Identity.DisplayName,
		"agent_id": a.Meta.AgentID,
		"locale":   a.Locale.UILocale,
		"device":   a.Client.DeviceName,
	}
}

// RegisterBody corpo registerAccount.
func (a *HumanAgent) RegisterBody() map[string]any {
	return map[string]any{
		"name":                  a.Identity.DisplayName,
		"email":                 a.Credentials.Email,
		"phone":                 a.Contact.PhoneDisplay,
		"password":              a.Credentials.Password,
		"password_confirmation": a.Credentials.PasswordConfirmation,
	}
}

// LoginBody corpo loginWithPassword.
func (a *HumanAgent) LoginBody() map[string]any {
	return map[string]any{
		"email":    a.Credentials.Email,
		"password": a.Credentials.Password,
		"remember": a.Client.RememberLogin,
	}
}

// IssueTokenBody corpo issueAuthToken (auth_mode bearer).
func (a *HumanAgent) IssueTokenBody() map[string]any {
	return map[string]any{
		"email":       a.Credentials.Email,
		"password":    a.Credentials.Password,
		"device_name": a.Client.DeviceName,
	}
}