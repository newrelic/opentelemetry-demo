package main

import "fmt"

func composeArgs(s *session, args ...string) []string {
	return append([]string{"compose",
		"--env-file", s.repo.TopLevel(".env"),
		"--env-file", s.repo.TopLevel(".env.override"),
		"-f", s.repo.Path("docker", "docker-compose.yml")}, args...)
}

// composeEnv sets the variables the compose files interpolate. Commands that
// don't start containers still need NEW_RELIC_LICENSE_KEY set, or compose
// warns about it.
func composeEnv(licenseKey string) []string {
	if licenseKey == "" {
		licenseKey = "unused"
	}
	return overrideEnv(map[string]string{"NEW_RELIC_LICENSE_KEY": licenseKey})
}

func installDocker(s *session) error {
	if err := checkTools("docker"); err != nil {
		return err
	}
	licenseKey, err := s.require(licenseKeySetting)
	if err != nil {
		return err
	}
	step("Starting the OpenTelemetry Demo with Docker Compose. Pulling the images can take a few minutes.")
	args := composeArgs(s, "up", "--pull", "always", "--force-recreate", "--remove-orphans", "--detach")
	if err := s.run.Run("docker", args, composeEnv(licenseKey)); err != nil {
		return err
	}
	step("Done. It can take 2-5 minutes for workloads to start running with data arriving in New Relic.")
	fmt.Println("Open the store at http://localhost:8080")
	return nil
}

func uninstallDocker(s *session) error {
	c := &cleanup{}
	if c.check("remove the Docker Compose deployment", checkTools("docker")) {
		c.check("remove the Docker Compose deployment", s.run.Run("docker", composeArgs(s, "down", "-v"), composeEnv("")))
	}
	return c.err()
}
