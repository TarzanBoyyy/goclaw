package github

import "testing"

func TestParsePRURL(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr bool
		owner   string
		repo    string
		number  int
	}{
		{name: "valid", input: "https://github.com/octo/goclaw/pull/123", owner: "octo", repo: "goclaw", number: 123},
		{name: "valid_with_query", input: "https://github.com/octo/goclaw/pull/123?foo=bar", owner: "octo", repo: "goclaw", number: 123},
		{name: "invalid_host", input: "https://gitlab.com/octo/goclaw/pull/123", wantErr: true},
		{name: "invalid_path", input: "https://github.com/octo/goclaw/issues/123", wantErr: true},
		{name: "empty", input: "", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			owner, repo, number, err := ParsePRURL(tt.input)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error")
				}
				return
			}
			if err != nil {
				t.Fatalf("ParsePRURL error = %v", err)
			}
			if owner != tt.owner || repo != tt.repo || number != tt.number {
				t.Fatalf("got %s/%s #%d", owner, repo, number)
			}
		})
	}
}
