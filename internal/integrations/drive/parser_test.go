package drive

import "testing"

func TestParseDriveURL(t *testing.T) {
	tests := []struct {
		name    string
		url     string
		wantID  string
		wantErr bool
	}{
		{name: "docs document", url: "https://docs.google.com/document/d/1BxiMVs0JRAA0Z3I3PwC", wantID: "1BxiMVs0JRAA0Z3I3PwC"},
		{name: "docs spreadsheet", url: "https://docs.google.com/spreadsheets/d/2CxiMVs0JRAA0Z3I3PwD", wantID: "2CxiMVs0JRAA0Z3I3PwD"},
		{name: "docs presentation", url: "https://docs.google.com/presentation/d/3DxiMVs0JRAA0Z3I3PwE", wantID: "3DxiMVs0JRAA0Z3I3PwE"},
		{name: "drive file", url: "https://drive.google.com/file/d/4ExiMVs0JRAA0Z3I3PwF/view", wantID: "4ExiMVs0JRAA0Z3I3PwF"},
		{name: "malicious domain", url: "https://malicious.example.com/document/d/abc123", wantErr: true},
		{name: "http not https", url: "http://docs.google.com/document/d/abc123", wantErr: true},
		{name: "empty string", url: "", wantErr: true},
		{name: "no file id", url: "https://docs.google.com/", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseDriveURL(tt.url)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ParseDriveURL(%q) error = %v, wantErr %v", tt.url, err, tt.wantErr)
			}
			if got != tt.wantID {
				t.Fatalf("ParseDriveURL(%q) = %q, want %q", tt.url, got, tt.wantID)
			}
		})
	}
}
