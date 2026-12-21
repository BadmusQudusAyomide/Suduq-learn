package domain

import "testing"

func TestSharingPermissions(t *testing.T) {
	for _, tc := range []struct {
		role, action string
		want         bool
	}{{"owner", "invite", true}, {"editor", "invite", false}, {"editor", "upload_shared_material", true}, {"member", "upload_shared_material", false}, {"viewer", "view_shared_material", true}, {"member", "discussion", true}, {"viewer", "change_role", false}} {
		if got := CanRole(tc.role, tc.action); got != tc.want {
			t.Fatalf("%s %s: got %v want %v", tc.role, tc.action, got, tc.want)
		}
	}
}
