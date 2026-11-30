package logging

import "testing"

func TestNamespaceSelection(t *testing.T) {
	for _, test := range []struct {
		debug, runner, namespace string
		enabled                  bool
	}{
		{"", "", "cao:cli", false},
		{"cao:*", "", "cao:cli", true},
		{"cao:*,-cao:gh", "", "cao:gh", false},
		{"cao:cli", "", "cao:gh", false},
		{"", "true", "cao:gh", true},
		{"cao:cli", "true", "cao:gh", false},
	} {
		t.Run(test.debug+"/"+test.runner+"/"+test.namespace, func(t *testing.T) {
			t.Setenv("DEBUG", test.debug)
			t.Setenv("ACTIONS_RUNNER_DEBUG", test.runner)
			if got := New(test.namespace).enabled; got != test.enabled {
				t.Fatalf("enabled = %v, want %v", got, test.enabled)
			}
		})
	}
}
