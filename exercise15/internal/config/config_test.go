package config

import (
	"testing"
	"time"
)

func env(vals map[string]string) func(string) string {
	return func(k string) string { return vals[k] }
}

func TestValidate(t *testing.T) {
	tests := []struct {
		name    string
		cfg     Config
		wantErr bool
	}{
		{"valid", Config{PolicyPath: "p.json", PolicyTTL: time.Second}, false},
		{"missing policy path", Config{PolicyTTL: time.Second}, true},
		{"zero ttl", Config{PolicyPath: "p.json"}, true},
		{"negative ttl", Config{PolicyPath: "p.json", PolicyTTL: -time.Second}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.cfg.Validate(); (err != nil) != tt.wantErr {
				t.Fatalf("Validate() err = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestParseRejectsBadTTL(t *testing.T) {
	_, err := parse(env(map[string]string{EnvPolicyTTL: "two seconds"}))
	if err == nil {
		t.Fatal("expected an error for an unparseable TTL")
	}
}
