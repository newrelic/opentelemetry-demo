package main

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

func TestValidateRegion(t *testing.T) {
	cases := []struct {
		name    string
		value   string
		wantErr bool
	}{
		{"US", "US", false},
		{"lower-case eu", "eu", false},
		{"mixed-case jp", "Jp", false},
		{"empty", "", true},
		{"unknown", "APAC", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := validateRegion(tc.value); (err != nil) != tc.wantErr {
				t.Errorf("validateRegion(%q) error = %v, wantErr %v", tc.value, err, tc.wantErr)
			}
		})
	}
}

func TestValidateLicenseKey(t *testing.T) {
	cases := []struct {
		name    string
		value   string
		wantErr bool
	}{
		{"valid", testLicenseKey(), false},
		{"too short", strings.Repeat("a", 35) + "NRAL", true},
		{"too long", strings.Repeat("a", 37) + "NRAL", true},
		{"wrong suffix", strings.Repeat("a", 36) + "NRAX", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := validateLicenseKey(tc.value); (err != nil) != tc.wantErr {
				t.Errorf("validateLicenseKey() error = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}

func TestParseBool(t *testing.T) {
	cases := []struct {
		value string
		want  bool
	}{
		{"true", true},
		{" TRUE ", true},
		{"y", true},
		{"yes", true},
		{"1", true},
		{"false", false},
		{"no", false},
		{"0", false},
		{"on", false},
		{"", false},
	}
	for _, tc := range cases {
		if got := parseBool(tc.value); got != tc.want {
			t.Errorf("parseBool(%q) = %v, want %v", tc.value, got, tc.want)
		}
	}
}

func TestLookupPrecedence(t *testing.T) {
	cases := []struct {
		name       string
		flag       string
		env        string
		saved      string
		want       string
		wantSource string
	}{
		{"flag beats env and saved", "eu", "JP", "US", "eu", "--region"},
		{"blank flag is unset", "  ", "JP", "US", "JP", regionSetting.Env},
		{"env beats saved", "", "JP", "US", "JP", regionSetting.Env},
		{"blank env is unset", "", "  ", "US", "US", regionSetting.Env + " in " + savedConfigFile},
		{"saved is used when nothing else is set", "", "", "EU", "EU", regionSetting.Env + " in " + savedConfigFile},
		{"nothing set", "", "", "", "", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			clearNREnv(t)
			t.Setenv(regionSetting.Env, tc.env)
			cmd := newTestCmd(regionSetting)
			if tc.flag != "" {
				if err := cmd.Flags().Set(regionSetting.Flag, tc.flag); err != nil {
					t.Fatal(err)
				}
			}
			s := newTestSession(t, cmd)
			if tc.saved != "" {
				s.saved[regionSetting.Env] = tc.saved
			}
			got, source := s.lookup(regionSetting)
			if got != tc.want || source != tc.wantSource {
				t.Errorf("lookup() = (%q, %q), want (%q, %q)", got, source, tc.want, tc.wantSource)
			}
		})
	}
}

func TestRegion(t *testing.T) {
	cases := []struct {
		name    string
		flag    string
		env     string
		want    string
		wantErr bool
	}{
		{"defaults to US", "", "", "US", false},
		{"flag is upper-cased", "eu", "", "EU", false},
		{"env is used when flag is unset", "", "jp", "JP", false},
		{"invalid flag fails", "APAC", "", "", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			clearNREnv(t)
			t.Setenv(regionSetting.Env, tc.env)
			cmd := newTestCmd(regionSetting)
			if tc.flag != "" {
				if err := cmd.Flags().Set(regionSetting.Flag, tc.flag); err != nil {
					t.Fatal(err)
				}
			}
			got, err := newTestSession(t, cmd).region()
			if (err != nil) != tc.wantErr {
				t.Fatalf("region() error = %v, wantErr %v", err, tc.wantErr)
			}
			if got != tc.want {
				t.Errorf("region() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestRequire(t *testing.T) {
	cases := []struct {
		name    string
		env     string
		wantErr string
		want    string
	}{
		{"missing when not interactive", "", "missing --license-key (or the NEW_RELIC_LICENSE_KEY environment variable)", ""},
		{"invalid value from env", "short", "invalid NEW_RELIC_LICENSE_KEY", ""},
		{"valid value from env", testLicenseKey(), "", testLicenseKey()},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			clearNREnv(t)
			t.Setenv(licenseKeySetting.Env, tc.env)
			s := newTestSession(t, newTestCmd(licenseKeySetting))
			got, err := s.require(licenseKeySetting)
			if tc.wantErr == "" {
				if err != nil {
					t.Fatalf("require() error = %v", err)
				}
				if got != tc.want {
					t.Errorf("require() = %q, want %q", got, tc.want)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Errorf("require() error = %v, want it to contain %q", err, tc.wantErr)
			}
		})
	}
}

func TestLoadSavedConfigMissingFile(t *testing.T) {
	got, err := loadSavedConfig(filepath.Join(t.TempDir(), savedConfigFile))
	if err != nil {
		t.Fatal(err)
	}
	if got == nil || len(got) != 0 {
		t.Errorf("loadSavedConfig() = %v, want an empty map", got)
	}
}

func TestLoadSavedConfigParsesLines(t *testing.T) {
	path := filepath.Join(t.TempDir(), savedConfigFile)
	content := "# saved by the CLI\n\nNEW_RELIC_REGION = eu \nNEW_RELIC_LICENSE_KEY=a=b\nnot a pair\n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := loadSavedConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"NEW_RELIC_REGION": "eu", "NEW_RELIC_LICENSE_KEY": "a=b"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("loadSavedConfig() = %v, want %v", got, want)
	}
}

func TestSaveWritesSortedOwnerOnlyFile(t *testing.T) {
	s := newTestSession(t, newTestCmd())
	s.saved = map[string]string{"NEW_RELIC_REGION": "EU", "NEW_RELIC_LICENSE_KEY": testLicenseKey(), "EMPTY": ""}
	if err := s.save(); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(s.savedConfigPath())
	if err != nil {
		t.Fatal(err)
	}
	want := "NEW_RELIC_LICENSE_KEY=" + testLicenseKey() + "\nNEW_RELIC_REGION=EU\n"
	if string(data) != want {
		t.Errorf("saved file = %q, want %q", data, want)
	}
	assertMode(t, s.savedConfigPath(), 0o600)
}

func TestSaveTightensExistingFileMode(t *testing.T) {
	s := newTestSession(t, newTestCmd())
	s.saved = map[string]string{"NEW_RELIC_REGION": "US"}
	if err := os.WriteFile(s.savedConfigPath(), []byte("old\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := s.save(); err != nil {
		t.Fatal(err)
	}
	assertMode(t, s.savedConfigPath(), 0o600)
}

func TestSaveDryRunWritesNothing(t *testing.T) {
	s := newTestSession(t, newTestCmd())
	s.run.DryRun = true
	s.saved = map[string]string{"NEW_RELIC_REGION": "US"}
	if err := s.save(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(s.savedConfigPath()); !os.IsNotExist(err) {
		t.Errorf("dry-run save created %s: %v", s.savedConfigPath(), err)
	}
}

func TestSaveRoundTrip(t *testing.T) {
	s := newTestSession(t, newTestCmd())
	s.saved = map[string]string{"NEW_RELIC_REGION": "JP", "NEW_RELIC_LICENSE_KEY": testLicenseKey(), "EMPTY": ""}
	if err := s.save(); err != nil {
		t.Fatal(err)
	}
	got, err := loadSavedConfig(s.savedConfigPath())
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"NEW_RELIC_REGION": "JP", "NEW_RELIC_LICENSE_KEY": testLicenseKey()}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("round trip = %v, want %v", got, want)
	}
}

func TestRememberAndForget(t *testing.T) {
	s := newTestSession(t, newTestCmd())
	s.remember("A", "")
	s.remember("A", "x")
	s.remember("B", "y")
	s.forget("A")
	if want := map[string]string{"B": "y"}; !reflect.DeepEqual(s.saved, want) {
		t.Errorf("saved = %v, want %v", s.saved, want)
	}
}

func TestConfirmTerraform(t *testing.T) {
	cases := []struct {
		name        string
		autoApprove bool
		interactive bool
		dryRun      bool
		wantErr     bool
	}{
		{"auto-approve", true, false, false, false},
		{"interactive", false, true, false, false},
		{"dry-run", false, false, true, false},
		{"neither", false, false, false, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := newTestSession(t, newTestCmd())
			s.autoApprove = tc.autoApprove
			s.interactive = tc.interactive
			s.run.DryRun = tc.dryRun
			if err := s.confirmTerraform(); (err != nil) != tc.wantErr {
				t.Errorf("confirmTerraform() error = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}

func TestNewSessionReadsRepoAndSavedConfig(t *testing.T) {
	clearNREnv(t)
	dir := t.TempDir()
	writeChartVersions(t, dir, "otelDemoChartVersion: 1.0.0\nnrK8sChartVersion: 2.0.0\n")
	if err := os.WriteFile(filepath.Join(dir, savedConfigFile), []byte("NEW_RELIC_REGION=EU\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	cmd := &cobra.Command{Use: "test"}
	cmd.Flags().String("working-dir", "", "")
	if err := cmd.Flags().Set("working-dir", dir); err != nil {
		t.Fatal(err)
	}
	s, err := newSession(cmd)
	if err != nil {
		t.Fatal(err)
	}
	if s.repo.Root != dir {
		t.Errorf("repo root = %q, want %q", s.repo.Root, dir)
	}
	if got := s.get(regionSetting); got != "EU" {
		t.Errorf("saved region = %q, want EU", got)
	}
}

func TestNewSessionRejectsNonRepoDirectory(t *testing.T) {
	cmd := &cobra.Command{Use: "test"}
	cmd.Flags().String("working-dir", "", "")
	if err := cmd.Flags().Set("working-dir", t.TempDir()); err != nil {
		t.Fatal(err)
	}
	if _, err := newSession(cmd); err == nil {
		t.Error("newSession() succeeded outside a newrelic/ directory")
	}
}

func TestValidateUserAPIKey(t *testing.T) {
	cases := []struct {
		name    string
		value   string
		wantErr bool
	}{
		{"valid", "NRAK-" + strings.Repeat("A", 27), false},
		{"too short", "NRAK-" + strings.Repeat("A", 26), true},
		{"too long", "NRAK-" + strings.Repeat("A", 28), true},
		{"wrong prefix", "NRAX-" + strings.Repeat("A", 27), true},
		{"a license key", testLicenseKey(), true},
		{"empty", "", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := validateUserAPIKey(tc.value); (err != nil) != tc.wantErr {
				t.Errorf("validateUserAPIKey() error = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}

func TestValidateNumber(t *testing.T) {
	for value, wantErr := range map[string]bool{"1234567": false, "0": false, "": true, "12a": true, "-1": true, "1.5": true} {
		if err := validateNumber(value); (err != nil) != wantErr {
			t.Errorf("validateNumber(%q) error = %v, wantErr %v", value, err, wantErr)
		}
	}
}

func TestRequireValidateSettings(t *testing.T) {
	validKey := "NRAK-" + strings.Repeat("A", 27)
	cases := []struct {
		name    string
		setting setting
		env     string
		wantErr string
		want    string
	}{
		{"API key missing", apiKeySetting, "", "missing --api-key (or the NEW_RELIC_API_KEY environment variable)", ""},
		{"API key invalid", apiKeySetting, "nope", "invalid NEW_RELIC_API_KEY", ""},
		{"API key valid", apiKeySetting, validKey, "", validKey},
		{"account ID missing", accountIDSetting, "", "missing --account-id (or the NEW_RELIC_ACCOUNT_ID environment variable)", ""},
		{"account ID invalid", accountIDSetting, "abc", "invalid NEW_RELIC_ACCOUNT_ID", ""},
		{"account ID valid", accountIDSetting, "1234567", "", "1234567"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			clearNREnv(t)
			t.Setenv(tc.setting.Env, tc.env)
			s := newTestSession(t, newTestCmd(tc.setting))
			got, err := s.require(tc.setting)
			if tc.wantErr == "" {
				if err != nil || got != tc.want {
					t.Errorf("require() = %q, %v, want %q", got, err, tc.want)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Errorf("require() error = %v, want it to contain %q", err, tc.wantErr)
			}
		})
	}
}
