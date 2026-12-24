package agent

// DefaultPrefixesForRole suggests e-mail/name prefixes per role (agents.json may override).
func DefaultPrefixesForRole(role Role) (emailPrefix, namePrefix string) {
	switch role {
	case RoleStaff:
		return "staff", "Staff"
	case RoleCustomer:
		return "customer", "Customer"
	case RoleGuest:
		return "", ""
	default:
		return "admin", "Admin"
	}
}

// ApplyRoleDefaults fills empty prefix fields from role.
func (cfg *IdentityConfig) ApplyRoleDefaults(role Role) {
	email, name := DefaultPrefixesForRole(role)
	if cfg.EmailPrefix == "" && email != "" {
		cfg.EmailPrefix = email
	}
	if cfg.NamePrefix == "" && name != "" {
		cfg.NamePrefix = name
	}
}