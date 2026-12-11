package router

import "testing"

func TestPolicyTypes(t *testing.T) {
	tests := []struct {
		name   string
		policy Policy
		access AccessLevel
		role   ProjectRole
	}{
		{
			name:   "public route",
			policy: Policy{Access: AccessPublic, ProjectRole: RoleNone},
			access: AccessPublic,
			role:   RoleNone,
		},
		{
			name:   "authenticated route",
			policy: Policy{Access: AccessAuthenticated, ProjectRole: RoleNone},
			access: AccessAuthenticated,
			role:   RoleNone,
		},
		{
			name:   "project admin route",
			policy: Policy{Access: AccessAuthenticated, ProjectRole: RoleAdmin},
			access: AccessAuthenticated,
			role:   RoleAdmin,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.policy.Access != tt.access {
				t.Errorf("expected access %v, got %v", tt.access, tt.policy.Access)
			}

			if tt.policy.ProjectRole != tt.role {
				t.Errorf("expected role %v, got %v", tt.role, tt.policy.ProjectRole)
			}
		})
	}
}
