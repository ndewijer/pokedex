package main

import "testing"

func TestCleanInput(t *testing.T) {
	cases := []struct {
		name     string
		input    string
		expected []string
	}{
		{
			name:     "trim whitespace and lowercase",
			input:    "       Hello, World!      ",
			expected: []string{"hello,", "world!"},
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			result := cleanInput(c.input)
			if len(result) != len(c.expected) {
				t.Errorf("CleanInput(%q) = %v; want %v", c.input, result, c.expected)
				return
			}

			for i := range result {
				if result[i] != c.expected[i] {
					t.Errorf("CleanInput(%q)[%d] = %q; want %q", c.input, i, result[i], c.expected[i])
				}
			}
		})
	}

}
