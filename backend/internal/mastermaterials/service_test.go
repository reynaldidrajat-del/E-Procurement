package mastermaterials

import "testing"

func TestNormalizeSearchTermsExpandsIndonesianMaterialAliases(t *testing.T) {
	tests := []struct {
		name            string
		search          string
		expectedBroad   []string
		expectedAliases []string
	}{
		{
			name:            "cement alias",
			search:          "semen",
			expectedBroad:   []string{"semen"},
			expectedAliases: []string{"cement", "cementitious"},
		},
		{
			name:            "multi word aliases",
			search:          "besi beton",
			expectedBroad:   []string{"besi beton"},
			expectedAliases: []string{"rebar", "steel", "reinforcement", "concrete"},
		},
		{
			name:            "empty search",
			search:          "   ",
			expectedBroad:   []string{},
			expectedAliases: []string{},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			actual := normalizeSearchTerms(test.search)
			assertStringSlicesEqual(t, test.expectedBroad, actual.broad)
			assertStringSlicesEqual(t, test.expectedAliases, actual.aliases)
		})
	}
}

func assertStringSlicesEqual(t *testing.T, expected []string, actual []string) {
	t.Helper()

	if len(expected) != len(actual) {
		t.Fatalf("expected %d terms, got %d: %#v", len(expected), len(actual), actual)
	}

	for index := range expected {
		if expected[index] != actual[index] {
			t.Fatalf("term %d mismatch: expected %q, got %q; all terms: %#v", index, expected[index], actual[index], actual)
		}
	}
}
