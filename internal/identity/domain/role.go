package domain

import "slices"

// Role represents a canonical staff authorization role.
type Role string

const (
	RoleAdministrator Role = "administrator"
	RoleManager       Role = "manager"
	RoleReceptionist  Role = "receptionist"
	RoleHousekeeping  Role = "housekeeping"
)

var validRoles = []Role{
	RoleAdministrator,
	RoleManager,
	RoleReceptionist,
	RoleHousekeeping,
}

// IsValid reports whether r is a supported canonical role.
func (r Role) IsValid() bool {
	return slices.Contains(validRoles, r)
}

// ValidateRoles verifies that at least one valid role is provided and deduplicates them.
func ValidateRoles(roles []Role) ([]Role, error) {
	if len(roles) == 0 {
		return nil, ErrInvalidRole
	}
	seen := make(map[Role]struct{}, len(roles))
	result := make([]Role, 0, len(roles))
	for _, role := range roles {
		if !role.IsValid() {
			return nil, ErrInvalidRole
		}
		if _, ok := seen[role]; !ok {
			seen[role] = struct{}{}
			result = append(result, role)
		}
	}
	return result, nil
}

// HasAnyRole reports whether assigned contains at least one role in required.
func HasAnyRole(assigned []Role, required ...Role) bool {
	for _, r := range assigned {
		if slices.Contains(required, r) {
			return true
		}
	}
	return false
}
