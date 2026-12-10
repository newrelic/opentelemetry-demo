package main

import (
	"fmt"
	"strings"
	"time"
)

func composeArgs(s *session, browser bool, args ...string) []string {
	base := []string{"compose",
		"--env-file", s.repo.TopLevel(".env"),
		"--env-file", s.repo.TopLevel(".env.override"),
		"-f", s.repo.Path("docker", "docker-compose.yml")}
	if browser {
		base = append(base, "-f", s.repo.Path("docker", "docker-compose-browser.yaml"))
	}
	return append(base, args...)
}

// composeEnv sets the variables the compose files interpolate. Commands that
// don't start containers still need NEW_RELIC_LICENSE_KEY set, or compose
// warns about it.
func composeEnv(licenseKey string, app browserApp) []string {
	if licenseKey == "" {
		licenseKey = "unused"
	}
	env := map[string]string{"NEW_RELIC_LICENSE_KEY": licenseKey}
	for k, v := range app {
		env[k] = v
	}
	return overrideEnv(env)
}

func installDocker(s *session) error {
	if err := checkTools("docker"); err != nil {
		return err
	}
	licenseKey, err := s.require(licenseKeySetting)
	if err != nil {
		return err
	}
	ex, err := prepareExtras(s)
	if err != nil {
		return err
	}
	app := ex.browser

	step("Starting the OpenTelemetry Demo with Docker Compose. Pulling the images can take a few minutes.")
	args := composeArgs(s, app != nil, "up", "--pull", "always", "--force-recreate", "--remove-orphans", "--detach")
	if err := s.run.Run("docker", args, composeEnv(licenseKey, app)); err != nil {
		return err
	}
	if err := ex.finish(s); err != nil {
		return err
	}
	step("Done. It can take 2-5 minutes for workloads to start running with data arriving in New Relic.")
	fmt.Println("Open the store at http://localhost:8080")
	return nil
}

func uninstallDocker(s *session) error {
	c := &cleanup{}
	toolErr := checkTools("docker")
	removals := planRemovals(s, c)
	if c.check("remove the Docker Compose deployment", toolErr) {
		c.check("remove the Docker Compose deployment", s.run.Run("docker", composeArgs(s, false, "down", "-v"), composeEnv("", nil)))
	}
	afterUninstall(s, removals, c)
	return c.err()
}

func waitDocker(s *session) error {
	if err := checkTools("docker"); err != nil {
		return err
	}
	env := composeEnv("", nil)
	services, ok := s.run.Probe("docker", composeArgs(s, false, "config", "--services"), env)
	if !ok {
		return fmt.Errorf("could not list the Docker Compose services")
	}
	total := len(strings.Fields(services))

	step("Waiting up to a minute for all %d containers to be running", total)
	if s.run.DryRun {
		return nil
	}
	for attempt := 1; ; attempt++ {
		out, _ := s.run.Probe("docker", composeArgs(s, false, "ps", "--filter", "status=running", "-q"), env)
		running := len(strings.Fields(out))
		if running >= total {
			fmt.Println("All containers are running.")
			return nil
		}
		if attempt == 30 {
			return fmt.Errorf("timed out waiting for containers: %d of %d running", running, total)
		}
		fmt.Printf("%d of %d containers running...\n", running, total)
		time.Sleep(2 * time.Second)
	}
}
