package simulator

// Role é o arquétipo no produto (paridade solpraia-load / config/agents.json).
type Role string

const (
	RoleAdmin    Role = "admin"
	RoleStaff    Role = "staff"
	RoleCustomer Role = "customer"
	RoleGuest    Role = "guest"
)

// RequiresAuth indica register/login (não guest).
func (r Role) RequiresAuth() bool {
	switch r {
	case RoleAdmin, RoleStaff, RoleCustomer:
	 return true
	default:
		return false
	}
}

func (r Role) emailNamePrefix() (emailPrefix, namePrefix string) {
	switch r {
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