package main

import (
	"path/filepath"
	"slices"
	"testing"
)

func TestComposeArgs(t *testing.T) {
	s := &session{repo: &Repo{Root: filepath.Join("clone", "newrelic")}}
	got := composeArgs(s, false, "up", "--detach")
	want := []string{
		"compose",
		"--env-file", filepath.Join("clone", ".env"),
		"--env-file", filepath.Join("clone", ".env.override"),
		"-f", filepath.Join("clone", "newrelic", "docker", "docker-compose.yml"),
		"up", "--detach",
	}
	if !slices.Equal(got, want) {
		t.Errorf("composeArgs() = %v, want %v", got, want)
	}
}

func TestComposeEnv(t *testing.T) {
	env := composeEnv("KEY123", "https://otlp.example:4318", nil)
	if countEntry(env, "NEW_RELIC_LICENSE_KEY=KEY123") != 1 {
		t.Errorf("license key not set once")
	}
	if countEntry(env, "NEW_RELIC_OTLP_ENDPOINT=https://otlp.example:4318") != 1 {
		t.Errorf("endpoint not set once")
	}
	env = composeEnv("", "", nil)
	if countKey(env, "NEW_RELIC_LICENSE_KEY") != 1 || countEntry(env, "NEW_RELIC_LICENSE_KEY=unused") != 1 {
		t.Errorf("blank license key should fall back to unused")
	}
}

func TestOTLPEndpointSelection(t *testing.T) {
	cases := []struct {
		name    string
		flag    string
		want    string
		wantErr bool
	}{
		{"default is US", "", "https://otlp.nr-data.net:4318", false},
		{"EU", "eu", "https://otlp.eu01.nr-data.net:4318", false},
		{"JP", "JP", "https://otlp.jp.nr-data.net:4318", false},
		{"unknown region", "APAC", "", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			clearNREnv(t)
			cmd := newTestCmd(regionSetting)
			if tc.flag != "" {
				if err := cmd.Flags().Set(regionSetting.Flag, tc.flag); err != nil {
					t.Fatal(err)
				}
			}
			region, err := newTestSession(t, cmd).region()
			if (err != nil) != tc.wantErr {
				t.Fatalf("region() error = %v, wantErr %v", err, tc.wantErr)
			}
			if !tc.wantErr && otlpEndpoints[region] != tc.want {
				t.Errorf("endpoint for %s = %q, want %q", region, otlpEndpoints[region], tc.want)
			}
		})
	}
}
