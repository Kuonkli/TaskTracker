package router

import "testing"

func TestBoardRoutePolicies(t *testing.T) {
	cases := []struct {
		method string
		path   string
		access AccessLevel
		role   ProjectRole
		ok     bool
	}{
		{"GET", "/api/projects/:project_id/board", AccessAuthenticated, RoleMember, true},
		{"GET", "/api/projects/:project_id/lanes", AccessAuthenticated, RoleMember, true},
		{"POST", "/api/projects/:project_id/lanes", AccessAuthenticated, RoleAdmin, true},
		{"PUT", "/api/projects/:project_id/lanes/:lane_id", AccessAuthenticated, RoleAdmin, true},
		{"DELETE", "/api/projects/:project_id/lanes/:lane_id", AccessAuthenticated, RoleAdmin, true},
		{"PUT", "/api/projects/:project_id/lanes/reorder", AccessAuthenticated, RoleAdmin, true},
		{"DELETE", "/api/projects/:project_id/columns/:column_id", AccessAuthenticated, RoleAdmin, true},
		{"DELETE", "/api/projects/:project_id/columns", AccessAuthenticated, RoleNone, false}, // stale route must not have a policy
		{"PUT", "/api/projects/:project_id/columns/reorder", AccessAuthenticated, RoleAdmin, true},
		{"DELETE", "/api/projects/:project_id/columns/:column_id", AccessAuthenticated, RoleAdmin, true},
		{"DELETE", "/api/projects/:project_id/columns", AccessAuthenticated, RoleNone, false}, // stale route must not have a policy
	}
	for _, tc := range cases {
		p, exists := routePolicies[RouteKey{Method: tc.method, Path: tc.path}]
		if exists != tc.ok {
			t.Fatalf("%s %s exists=%v want %v", tc.method, tc.path, exists, tc.ok)
		}
		if !exists {
			continue
		}
		if p.Access != tc.access || p.ProjectRole != tc.role {
			t.Fatalf("%s %s policy=%+v want access=%v role=%v", tc.method, tc.path, p, tc.access, tc.role)
		}
	}
}
