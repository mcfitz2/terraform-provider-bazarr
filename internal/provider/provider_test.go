package provider

import (
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"regexp"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/testcontainers/testcontainers-go"
	tcexec "github.com/testcontainers/testcontainers-go/exec"
	"github.com/testcontainers/testcontainers-go/network"
	"github.com/testcontainers/testcontainers-go/wait"
)

const (
	defaultBazarrImage = "lscr.io/linuxserver/bazarr:v1.6.0-ls362"
	defaultSonarrImage = "lscr.io/linuxserver/sonarr:4.0.19.2979-ls321"
	defaultRadarrImage = "lscr.io/linuxserver/radarr:6.3.0.10514-ls313"

	// API keys of the throwaway Sonarr and Radarr containers.
	accSonarrKey = "0123456789abcdef0123456789abcdef"
	accRadarrKey = "fedcba9876543210fedcba9876543210"
)

func envOr(name, def string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return def
}

var testAccProtoV6ProviderFactories = map[string]func() (tfprotov6.ProviderServer, error){
	"bazarr": providerserver.NewProtocol6WithError(New("test")()),
}

// TestMain starts a throwaway Bazarr container for acceptance tests unless
// BAZARR_URL is already set. It never touches a real instance on its own.
func TestMain(m *testing.M) {
	if os.Getenv("TF_ACC") == "" || os.Getenv("BAZARR_URL") != "" {
		os.Exit(m.Run())
	}
	stop, err := startBazarr(context.Background())
	if err != nil {
		log.Fatalf("start bazarr container: %v", err)
	}
	code := m.Run()
	stop()
	os.Exit(code)
}

var apikeyRe = regexp.MustCompile(`(?m)^auth:\n(?:  .*\n)*?  apikey: ['"]?([0-9a-f]+)`)

// startBazarr starts Bazarr plus a real Sonarr and Radarr on one Docker
// network. Bazarr does not return from a settings save that touches the
// Sonarr or Radarr connection until its SignalR client has connected, so the
// tests need real servers to point at. Each *arr answers to its short name and
// to the per-namespace cluster name the tests switch to.
func startBazarr(ctx context.Context) (func(), error) {
	var cleanups []func()
	stop := func() {
		for i := len(cleanups) - 1; i >= 0; i-- {
			cleanups[i]()
		}
	}
	nw, err := network.New(ctx)
	if err != nil {
		return nil, err
	}
	cleanups = append(cleanups, func() { _ = nw.Remove(context.Background()) })

	arrs := []struct{ image, name, envKey, key, port string }{
		{envOr("SONARR_IMAGE", defaultSonarrImage), "sonarr", "SONARR__AUTH__APIKEY", accSonarrKey, "8989"},
		{envOr("RADARR_IMAGE", defaultRadarrImage), "radarr", "RADARR__AUTH__APIKEY", accRadarrKey, "7878"},
	}
	for _, a := range arrs {
		c, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
			ContainerRequest: testcontainers.ContainerRequest{
				Image:          a.image,
				Env:            map[string]string{"PUID": "1000", "PGID": "1000", "TZ": "Etc/UTC", a.envKey: a.key},
				ExposedPorts:   []string{a.port + "/tcp"},
				Networks:       []string{nw.Name},
				NetworkAliases: map[string][]string{nw.Name: {a.name, a.name + "." + a.name + ".svc.cluster.local"}},
				WaitingFor:     wait.ForHTTP("/ping").WithPort(a.port + "/tcp").WithStartupTimeout(3 * time.Minute),
			},
			Started: true,
		})
		if err != nil {
			stop()
			return nil, fmt.Errorf("start %s: %w", a.name, err)
		}
		cleanups = append(cleanups, func() { _ = c.Terminate(context.Background()) })
	}

	c, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: testcontainers.ContainerRequest{
			Image:        envOr("BAZARR_IMAGE", defaultBazarrImage),
			ExposedPorts: []string{"6767/tcp"},
			Env:          map[string]string{"PUID": "1000", "PGID": "1000", "TZ": "Etc/UTC"},
			Networks:     []string{nw.Name},
			WaitingFor:   wait.ForHTTP("/api/system/ping").WithPort("6767/tcp").WithStartupTimeout(3 * time.Minute),
		},
		Started: true,
	})
	if err != nil {
		stop()
		return nil, err
	}
	cleanups = append(cleanups, func() { _ = c.Terminate(context.Background()) })

	// Bazarr writes a random API key to config.yaml on first start.
	var key string
	for i := 0; i < 30 && key == ""; i++ {
		_, out, err := c.Exec(ctx, []string{"cat", "/config/config/config.yaml"}, tcexec.Multiplexed())
		if err == nil {
			b, _ := io.ReadAll(out)
			if m := apikeyRe.FindSubmatch(b); m != nil {
				key = string(m[1])
				break
			}
		}
		time.Sleep(time.Second)
	}
	if key == "" {
		stop()
		return nil, fmt.Errorf("no auth.apikey in config.yaml")
	}
	host, err := c.Host(ctx)
	if err != nil {
		stop()
		return nil, err
	}
	port, err := c.MappedPort(ctx, "6767/tcp")
	if err != nil {
		stop()
		return nil, err
	}
	os.Setenv("BAZARR_URL", fmt.Sprintf("http://%s:%s", host, port.Port()))
	os.Setenv("BAZARR_API_KEY", key)
	return stop, nil
}

func testAccPreCheck(t *testing.T) {
	t.Helper()
	if os.Getenv("BAZARR_URL") == "" || os.Getenv("BAZARR_API_KEY") == "" {
		t.Fatal("BAZARR_URL and BAZARR_API_KEY must be set for acceptance tests")
	}
}
