package provider

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccSonarrSettings(t *testing.T) {
	cfg := func(ip string) string {
		return fmt.Sprintf(`
resource "bazarr_sonarr_settings" "this" {
  enabled  = true
  ip       = %q
  port     = 8989
  base_url = ""
  api_key  = %q
  excluded_tags = ["skip-subs"]
  path_mappings = [
    { from = "/tv", to = "/media/tv" },
  ]
}
`, ip, accSonarrKey)
	}
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: cfg("sonarr"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("bazarr_sonarr_settings.this", "id", "sonarr"),
					resource.TestCheckResourceAttr("bazarr_sonarr_settings.this", "enabled", "true"),
					resource.TestCheckResourceAttr("bazarr_sonarr_settings.this", "ip", "sonarr"),
					resource.TestCheckResourceAttr("bazarr_sonarr_settings.this", "port", "8989"),
					resource.TestCheckResourceAttr("bazarr_sonarr_settings.this", "ssl", "false"),
					resource.TestCheckResourceAttr("bazarr_sonarr_settings.this", "http_timeout", "60"),
					resource.TestCheckResourceAttr("bazarr_sonarr_settings.this", "excluded_tags.0", "skip-subs"),
					resource.TestCheckResourceAttr("bazarr_sonarr_settings.this", "path_mappings.0.to", "/media/tv"),
				),
			},
			{
				// The media namespace split: only the host changes. Clearing
				// a list must also work.
				Config: fmt.Sprintf(`
resource "bazarr_sonarr_settings" "this" {
  enabled       = true
  ip            = %q
  port          = 8989
  base_url      = ""
  api_key       = %q
  excluded_tags = []
  path_mappings = []
}
`, "sonarr.sonarr.svc.cluster.local", accSonarrKey),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("bazarr_sonarr_settings.this", "ip", "sonarr.sonarr.svc.cluster.local"),
					resource.TestCheckResourceAttr("bazarr_sonarr_settings.this", "excluded_tags.#", "0"),
					resource.TestCheckResourceAttr("bazarr_sonarr_settings.this", "path_mappings.#", "0"),
				),
			},
			{
				ResourceName:      "bazarr_sonarr_settings.this",
				ImportState:       true,
				ImportStateId:     "sonarr",
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccRadarrSettings(t *testing.T) {
	cfg := func(ip string) string {
		return fmt.Sprintf(`
resource "bazarr_radarr_settings" "this" {
  enabled = true
  ip      = %q
  port    = 7878
  ssl     = false
  api_key = %q
}
`, ip, accRadarrKey)
	}
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: cfg("radarr"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("bazarr_radarr_settings.this", "enabled", "true"),
					resource.TestCheckResourceAttr("bazarr_radarr_settings.this", "ip", "radarr"),
					resource.TestCheckResourceAttr("bazarr_radarr_settings.this", "path_mappings.#", "0"),
				),
			},
			{
				Config: cfg("radarr.radarr.svc.cluster.local"),
				Check:  resource.TestCheckResourceAttr("bazarr_radarr_settings.this", "ip", "radarr.radarr.svc.cluster.local"),
			},
			{
				ResourceName:      "bazarr_radarr_settings.this",
				ImportState:       true,
				ImportStateId:     "radarr",
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccPlexSettings(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: `
resource "bazarr_plex_settings" "this" {
  enabled        = false
  ip             = "192.0.2.10"
  port           = 32400
  movie_library  = ["Movies"]
  series_library = ["TV Shows", "Anime"]
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("bazarr_plex_settings.this", "ip", "192.0.2.10"),
					resource.TestCheckResourceAttr("bazarr_plex_settings.this", "series_library.#", "2"),
				),
			},
			{
				ResourceName:      "bazarr_plex_settings.this",
				ImportState:       true,
				ImportStateId:     "plex",
				ImportStateVerify: true,
			},
		},
	})
}
