package middleware

import "testing"

func TestRoleInheritance(t *testing.T) {
	if !hasAccessLevel("owner", "admin") {
		t.Fatalf("owner should satisfy admin")
	}
	if !hasAccessLevel("owner", "member") {
		t.Fatalf("owner should satisfy member")
	}
	if !hasAccessLevel("admin", "member") {
		t.Fatalf("admin should satisfy member")
	}
	if hasAccessLevel("member", "admin") {
		t.Fatalf("member must not satisfy admin")
	}
	if hasAccessLevel("member", "owner") {
		t.Fatalf("member must not satisfy owner")
	}
	if hasAccessLevel("admin", "owner") {
		t.Fatalf("admin must not satisfy owner")
	}
	if !hasAccessLevel("member", "member") {
		t.Fatalf("member should satisfy member")
	}
	if !hasAccessLevel("", "") {
		t.Fatalf("empty required should pass")
	}
}

func TestMaxRole(t *testing.T) {
	cases := []struct{ a, b, w string }{
		{"", "member", "member"},
		{"member", "", "member"},
		{"member", "admin", "admin"},
		{"admin", "member", "admin"},
		{"owner", "admin", "owner"},
		{"admin", "owner", "owner"},
	}
	for _, c := range cases {
		if got := maxRole(c.a, c.b); got != c.w {
			t.Fatalf("maxRole(%q,%q)=%q want %q", c.a, c.b, got, c.w)
		}
	}
}
