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
func composeEnv(licenseKey, otlpEndpoint string) []string {
	if licenseKey == "" {
		licenseKey = "unused"
	}
	return overrideEnv(map[string]string{"NEW_RELIC_LICENSE_KEY": licenseKey, "NEW_RELIC_OTLP_ENDPOINT": otlpEndpoint})
}

var otlpEndpoints = map[string]string{
	"US": "https://otlp.nr-data.net:4318",
	"EU": "https://otlp.eu01.nr-data.net:4318",
	"JP": "https://otlp.jp.nr-data.net:4318",
}

func installDocker(s *session) error {
	if err := checkTools("docker"); err != nil {
		return err
	}
	licenseKey, err := s.require(licenseKeySetting)
	if err != nil {
		return err
	}
	region, err := s.region()
	if err != nil {
		return err
	}
	step("Starting the OpenTelemetry Demo with Docker Compose. Pulling the images can take a few minutes.")
	args := composeArgs(s, "up", "--pull", "always", "--force-recreate", "--remove-orphans", "--detach")
	if err := s.run.Run("docker", args, composeEnv(licenseKey, otlpEndpoints[region])); err != nil {
		return err
	}
	step("Done. It can take 2-5 minutes for workloads to start running with data arriving in New Relic.")
	fmt.Println("Open the store at http://localhost:8080")
	return nil
}

func uninstallDocker(s *session) error {
	c := &cleanup{}
	if c.check("check for docker", checkTools("docker")) {
		c.check("stop and remove the Docker Compose deployment", s.run.Run("docker", composeArgs(s, "down", "-v"), composeEnv("", "")))
	}
	return c.err()
}
