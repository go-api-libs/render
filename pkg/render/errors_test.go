package render

import "testing"

func TestErrors(t *testing.T) {
	for _, tc := range []struct {
		err  error
		want string
	}{
		{&APIError{Code: "not_found", Message: "service not found"}, "not_found: service not found"},
		{&APIError{Message: "service not found"}, "service not found"},
		{&ExposeSandboxPortConflict{PortLimitError: &PortLimitError{Code: "limit", Message: "too many", Usage: 3, Limit: 3}}, "limit: too many (3 of 3 ports exposed)"},
		{&ExposeSandboxPortConflict{APIError: &APIError{Code: "c", Message: "m"}}, "c: m"},
		{&ExposeSandboxPortConflict{}, "conflict"},
	} {
		if got := tc.err.Error(); got != tc.want {
			t.Errorf("got %q, want %q", got, tc.want)
		}
	}
}
