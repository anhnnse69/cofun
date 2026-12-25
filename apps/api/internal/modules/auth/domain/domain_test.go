package domain

import (
	"context"
	"testing"
)

/**
 * TestSystemRoleIsValidAndUserContext verifies role validation and request context user storage.
 */
func TestSystemRoleIsValidAndUserContext(t *testing.T) {
	for _, role := range []SystemRole{ROLE_USER, ROLE_SUPPORT, ROLE_MODERATOR, ROLE_SUPER_ADMIN} {
		if !role.IsValid() {
			t.Errorf("expected role %q to be valid", role)
		}
	}
	if SystemRole("invalid").IsValid() {
		t.Errorf("expected unknown role to be invalid")
	}
	if _, ok := ReadContextUser(context.Background()); ok {
		t.Errorf("expected no user in empty context")
	}
	ctx := SetContextUser(context.Background(), User{ID: "42", SystemRole: ROLE_USER})
	got, ok := ReadContextUser(ctx)
	if !ok || got.ID != "42" {
		t.Fatalf("expected user 42 from context, got %+v ok=%v", got, ok)
	}
}
