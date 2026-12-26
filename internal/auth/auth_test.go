package auth

import "testing"

func TestCheckPasswordHash(t *testing.T) {
	password := "s3cr3t-pass"
	hash, err := HashPassword(password)
	if err != nil {
		t.Fatalf("HashPassword() unexpected error: %v", err)
	}

	tests := []struct {
		name      string
		password  string
		hash      string
		wantMatch bool
	}{
		{
			name:      "correct password",
			password:  password,
			hash:      hash,
			wantMatch: true,
		},
		{
			name:      "wrong password",
			password:  "wrong-pass",
			hash:      hash,
			wantMatch: false,
		},
		{
			name:      "empty password",
			password:  "",
			hash:      hash,
			wantMatch: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := CheckPasswordHash(tc.password, tc.hash)
			if err != nil {
				t.Fatalf("CheckPasswordHash() unexpected error: %v", err)
			}
			if got != tc.wantMatch {
				t.Errorf("got %v, want %v", got, tc.wantMatch)
			}
		})
	}
}
