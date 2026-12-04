package postgresconn

import (
	"strings"
	"testing"
)

func TestRequireServerVersion(t *testing.T) {
	cases := []struct {
		setting string
		want    string
	}{
		{setting: "160000"},
		{setting: "160004"},
		{setting: "170002\n"},
		{setting: "150008", want: "PostgreSQL 15 is older than the required 16"},
		{setting: "90624", want: "PostgreSQL 9.6 is older than the required 16"},
		{setting: "", want: "unrecognized server_version_num"},
		{setting: "16.4", want: "unrecognized server_version_num"},
		{setting: "-1", want: "unrecognized server_version_num"},
	}
	for _, tc := range cases {
		err := RequireServerVersion(tc.setting)
		if tc.want == "" && err != nil || tc.want != "" && (err == nil || !strings.Contains(err.Error(), tc.want)) {
			t.Fatalf("RequireServerVersion(%q) = %v, want %q", tc.setting, err, tc.want)
		}
	}
}
