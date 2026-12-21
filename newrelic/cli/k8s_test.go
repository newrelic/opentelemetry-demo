package main

import (
	"testing"

	"github.com/spf13/cobra"
)

func TestOpenShiftFlagAndEnv(t *testing.T) {
	cases := []struct {
		name string
		flag string
		env  string
		want bool
	}{
		{"flag true", "true", "", true},
		{"flag false wins over env", "false", "true", false},
		{"env yes", "", "yes", true},
		{"env 0", "", "0", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			clearNREnv(t)
			t.Setenv("IS_OPENSHIFT_CLUSTER", tc.env)
			cmd := &cobra.Command{Use: "k8s"}
			addFlags(cmd, openShiftSetting)
			if tc.flag != "" {
				if err := cmd.Flags().Set("openshift", tc.flag); err != nil {
					t.Fatal(err)
				}
			}
			if got := openShift(newTestSession(t, cmd)); got != tc.want {
				t.Errorf("openShift() = %v, want %v", got, tc.want)
			}
		})
	}
}
