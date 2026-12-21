package main

import "fmt"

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
// warns about it. The Browser application, if any, is passed on to the
// frontend by docker-compose-browser.yaml.
func composeEnv(licenseKey, otlpEndpoint string, app browserApp) []string {
	if licenseKey == "" {
		licenseKey = "unused"
	}
	env := map[string]string{"NEW_RELIC_LICENSE_KEY": licenseKey, "NEW_RELIC_OTLP_ENDPOINT": otlpEndpoint}
	for k, v := range app {
		env[k] = v
	}
	return overrideEnv(env)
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
	app, err := prepareBrowser(s)
	if err != nil {
		return err
	}

	step("Starting the OpenTelemetry Demo with Docker Compose. Pulling the images can take a few minutes.")
	args := composeArgs(s, app != nil, "up", "--pull", "always", "--force-recreate", "--remove-orphans", "--detach")
	if err := s.run.Run("docker", args, composeEnv(licenseKey, otlpEndpoints[region], app)); err != nil {
		return err
	}
	step("Done. It can take 2-5 minutes for workloads to start running with data arriving in New Relic.")
	fmt.Println("Open the store at http://localhost:8080")
	return nil
}

func uninstallDocker(s *session) error {
	c := &cleanup{}
	if c.check("check for docker", checkTools("docker")) {
		c.check("stop and remove the Docker Compose deployment", s.run.Run("docker", composeArgs(s, false, "down", "-v"), composeEnv("", "", nil)))
	}
	return c.err()
}
