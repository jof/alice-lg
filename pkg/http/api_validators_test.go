package http

import "testing"

func TestValidateNeighborID(t *testing.T) {
	valid := []string{
		"AS42_1",
		"R194_42",
		"206.197.187.18",
		"2001:504:30::ba00:42:1",
		"::1",
	}
	for _, id := range valid {
		if _, err := validateNeighborID(id); err != nil {
			t.Errorf("expected %q to be valid, got: %v", id, err)
		}
	}

	invalid := []string{
		"",
		"..",
		"AS42_1?foo=bar",
		"AS42_1#x",
		"AS42_1&x=1",
		"../status",
		"206.197.187.18?x",
		"fe80::1%eth0",
		"fe80::1%25?x",
		"1.2.3",
	}
	for _, id := range invalid {
		if _, err := validateNeighborID(id); err == nil {
			t.Errorf("expected %q to be rejected", id)
		}
	}
}
