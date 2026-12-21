package main

import (
	"reflect"
	"strings"
	"testing"
)

func TestAccountVars(t *testing.T) {
	cases := []struct {
		name    string
		flags   map[string]string
		env     map[string]string
		want    map[string]string
		wantErr string
	}{
		{name: "nothing set leaves Terraform to its defaults", want: map[string]string{}},
		{name: "region flag is passed as an upper-case default", flags: map[string]string{"region": "eu"},
			want: map[string]string{"newrelic_region": "EU"}},
		{name: "region already set for Terraform is left alone", flags: map[string]string{"region": "EU"},
			env: map[string]string{"TF_VAR_newrelic_region": "eu"}, want: map[string]string{}},
		{name: "conflicting region fails", flags: map[string]string{"region": "EU"},
			env: map[string]string{"TF_VAR_newrelic_region": "JP"}, wantErr: "are both set"},
		{name: "api key flag is passed", flags: map[string]string{"api-key": testUserAPIKey()},
			want: map[string]string{"newrelic_api_key": testUserAPIKey()}},
		{name: "invalid api key fails", flags: map[string]string{"api-key": "bad"}, wantErr: "invalid --api-key"},
		{name: "conflicting api key fails", flags: map[string]string{"api-key": testUserAPIKey()},
			env: map[string]string{"TF_VAR_newrelic_api_key": "NRAK-" + strings.Repeat("B", 27)}, wantErr: "are both set"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			clearNREnv(t)
			for k, v := range tc.env {
				t.Setenv(k, v)
			}
			cmd := newTestCmd(regionSetting, apiKeySetting)
			for k, v := range tc.flags {
				if err := cmd.Flags().Set(k, v); err != nil {
					t.Fatal(err)
				}
			}
			vars, err := accountVars(newTestSession(t, cmd))
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("accountVars() error = %v, want it to contain %q", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(vars, tc.want) {
				t.Errorf("accountVars() = %v, want %v", vars, tc.want)
			}
		})
	}
}
