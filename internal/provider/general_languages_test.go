package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccGeneralSettings(t *testing.T) {
	cfg := func(score, providers string) string {
		return `
resource "bazarr_general_settings" "this" {
  enabled_providers  = ` + providers + `
  minimum_score      = ` + score + `
  upgrade_subs       = true
  subfolder          = "current"
  chmod              = "0640"
  adaptive_searching_delay = "3w"
}
`
	}
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: cfg("90", `["embeddedsubtitles", "yifysubtitles"]`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("bazarr_general_settings.this", "id", "general"),
					resource.TestCheckResourceAttr("bazarr_general_settings.this", "minimum_score", "90"),
					resource.TestCheckResourceAttr("bazarr_general_settings.this", "enabled_providers.#", "2"),
					resource.TestCheckResourceAttr("bazarr_general_settings.this", "chmod", "0640"),
					resource.TestCheckResourceAttrSet("bazarr_general_settings.this", "minimum_score_movie"),
				),
			},
			{
				Config: cfg("80", `[]`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("bazarr_general_settings.this", "minimum_score", "80"),
					resource.TestCheckResourceAttr("bazarr_general_settings.this", "enabled_providers.#", "0"),
				),
			},
			{
				ResourceName:      "bazarr_general_settings.this",
				ImportState:       true,
				ImportStateId:     "general",
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccLanguages(t *testing.T) {
	two := `
resource "bazarr_languages" "this" {
  enabled_languages = ["en", "fr"]
  profiles = [
    {
      profile_id = 1
      name       = "English"
      items      = [{ id = 1, language = "en" }]
    },
    {
      profile_id   = 2
      name         = "English + French"
      cutoff       = 65535
      must_contain = ["WEB"]
      items = [
        { id = 1, language = "en", hi = true },
        { id = 2, language = "fr", forced = true },
      ]
    },
  ]
}
`
	one := `
resource "bazarr_languages" "this" {
  enabled_languages = ["en"]
  profiles = [
    {
      profile_id = 1
      name       = "English only"
      items      = [{ id = 1, language = "en" }]
    },
  ]
}
`
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: two,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("bazarr_languages.this", "id", "languages"),
					resource.TestCheckResourceAttr("bazarr_languages.this", "enabled_languages.#", "2"),
					resource.TestCheckResourceAttr("bazarr_languages.this", "profiles.#", "2"),
					resource.TestCheckResourceAttr("bazarr_languages.this", "profiles.1.cutoff", "65535"),
					resource.TestCheckResourceAttr("bazarr_languages.this", "profiles.1.must_contain.0", "WEB"),
					resource.TestCheckResourceAttr("bazarr_languages.this", "profiles.1.items.0.hi", "true"),
					resource.TestCheckResourceAttr("bazarr_languages.this", "profiles.1.items.1.forced", "true"),
					resource.TestCheckNoResourceAttr("bazarr_languages.this", "profiles.0.cutoff"),
				),
			},
			{
				// Dropping a profile deletes it from Bazarr.
				Config: one,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("bazarr_languages.this", "profiles.#", "1"),
					resource.TestCheckResourceAttr("bazarr_languages.this", "profiles.0.name", "English only"),
					resource.TestCheckResourceAttr("bazarr_languages.this", "enabled_languages.#", "1"),
				),
			},
			{
				ResourceName:      "bazarr_languages.this",
				ImportState:       true,
				ImportStateId:     "languages",
				ImportStateVerify: true,
			},
		},
	})
}
