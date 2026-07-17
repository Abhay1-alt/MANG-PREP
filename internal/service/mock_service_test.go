package service

import (
	"testing"

	"github.com/mango-prep/mango-prep/internal/model"
)

func TestRolesCompatible(t *testing.T) {
	tests := []struct {
		a        model.PreferredRole
		b        model.PreferredRole
		expected bool
	}{
		{model.RoleAny, model.RoleAny, true},
		{model.RoleAny, model.RoleInterviewer, true},
		{model.RoleAny, model.RoleInterviewee, true},
		{model.RoleInterviewer, model.RoleAny, true},
		{model.RoleInterviewee, model.RoleAny, true},
		{model.RoleInterviewer, model.RoleInterviewee, true},
		{model.RoleInterviewee, model.RoleInterviewer, true},
		{model.RoleInterviewer, model.RoleInterviewer, false},
		{model.RoleInterviewee, model.RoleInterviewee, false},
	}

	for idx, tt := range tests {
		got := rolesCompatible(tt.a, tt.b)
		if got != tt.expected {
			t.Errorf("Test case %d: rolesCompatible(%s, %s) = %v; expected %v",
				idx, tt.a, tt.b, got, tt.expected)
		}
	}
}
