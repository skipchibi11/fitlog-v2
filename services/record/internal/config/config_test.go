package config

import "testing"

func TestLoad(t *testing.T) {
	const url = "postgres://localhost/test"
	tests := map[string]struct {
		env      map[string]string
		wantPort string
		wantErr  bool
	}{
		"default port":     {map[string]string{"DATABASE_URL": url}, "8080", false},
		"custom port":      {map[string]string{"DATABASE_URL": url, "PORT": "9000"}, "9000", false},
		"missing database": {map[string]string{}, "", true},
		"non-numeric port": {map[string]string{"DATABASE_URL": url, "PORT": "abc"}, "", true},
		"port too large":   {map[string]string{"DATABASE_URL": url, "PORT": "65536"}, "", true},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := Load(func(k string) string { return tt.env[k] })
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr = %v", err, tt.wantErr)
			}
			if got.Port != tt.wantPort {
				t.Errorf("Port = %q, want %q", got.Port, tt.wantPort)
			}
		})
	}
}
