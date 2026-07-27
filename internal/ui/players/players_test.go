package players

import "testing"

func TestCoordValidation(t *testing.T) {
	valid := []string{"10", "-5", "0", "~", "~3", "^2", "3.5", "-2.5", "~-1.5"}
	for _, c := range valid {
		if !coord.MatchString(c) {
			t.Errorf("expected %q to be a valid coordinate", c)
		}
	}
	invalid := []string{"abc", "1 2", "1;op me", "10\nop me", "x10", "1,2"}
	for _, c := range invalid {
		if coord.MatchString(c) {
			t.Errorf("expected %q to be rejected", c)
		}
	}
}
