# terraform-provider-bazarr

An OpenTofu (and Terraform-compatible) provider for the connection settings of a
[Bazarr](https://github.com/morpheus65535/bazarr) instance. It talks to Bazarr's
`/api/system/settings` API with the `X-API-KEY` header.

Tested against Bazarr v1.6.0 with Sonarr 4.0.19 and Radarr 6.3.0.

## Resources

All three are singletons: Bazarr has one of each.

| Resource | Bazarr settings | Import ID |
|---|---|---|
| `bazarr_sonarr_settings` | `general.use_sonarr`, `sonarr.*`, `general.path_mappings` | `sonarr` |
| `bazarr_radarr_settings` | `general.use_radarr`, `radarr.*`, `general.path_mappings_movie` | `radarr` |
| `bazarr_plex_settings` | `general.use_plex`, `plex.*` (no credentials) | `plex` |

## Example

```hcl
terraform {
  required_providers {
    bazarr = {
      source = "mcfitz2/bazarr"
    }
  }
}

provider "bazarr" {
  url     = "http://bazarr.bazarr.svc.cluster.local:6767" # or BAZARR_URL
  api_key = var.bazarr_api_key                            # or BAZARR_API_KEY
}

resource "bazarr_sonarr_settings" "this" {
  enabled = true
  ip      = "sonarr.sonarr.svc.cluster.local"
  port    = 8989
  api_key = var.sonarr_api_key

  path_mappings = [
    { from = "/tv", to = "/tv" },
  ]
}

resource "bazarr_radarr_settings" "this" {
  enabled = true
  ip      = "radarr.radarr.svc.cluster.local"
  port    = 7878
  api_key = var.radarr_api_key
}

resource "bazarr_plex_settings" "this" {
  enabled        = true
  ip             = "192.168.1.136"
  port           = 32400
  movie_library  = ["Movies"]
  series_library = ["TV Shows"]
}

# Adopt existing settings without changing them:
import {
  to = bazarr_sonarr_settings.this
  id = "sonarr"
}
```

Full attribute reference: [docs/](docs/).

## Behavior

- **Only managed keys are sent.** Bazarr's settings POST changes only the keys it
  receives, so other settings (providers, languages, scheduler) are left alone.
- **Optional attributes keep what Bazarr has.** Every optional attribute is also
  computed. Leave it out and the provider records Bazarr's current value, so importing a
  live instance gives an empty plan. Removing an attribute from the configuration later
  does not reset it.
- **Destroy only forgets.** Bazarr has no "unset" for settings. Set `enabled = false` to
  turn an integration off.
- **A connection change waits for SignalR.** When a save touches `enabled`, `ip`, `port`,
  `base_url`, `ssl` or `api_key` of Sonarr or Radarr, Bazarr answers only after its
  SignalR client has connected to the new address. Apply after the target is reachable.
  If it is not, the apply times out after 60 seconds; Bazarr has already written the change,
  and the next plan shows no diff.

## Not covered

- Plex credentials (`plex.apikey`, OAuth token): Bazarr encrypts them, and they are set by
  signing in to Plex in the UI.
- Subtitle providers, languages and language profiles, notifications, scheduler and
  other general settings. They do not point at other services.
- Values Bazarr would read as numbers: Bazarr casts any all-digit form value to an
  integer, so an API key made of digits only would be stored as a number. Sonarr and
  Radarr keys are hex, so this does not happen in practice.
- Path mappings whose paths contain a comma (Bazarr stores a mapping as `from,to`).

## Development

```sh
go build ./...
go test ./...                    # unit tests
TF_ACC=1 go test ./internal/...  # acceptance tests
go generate ./...                # regenerate docs/
```

The acceptance tests start throwaway Bazarr, Sonarr and Radarr containers on one Docker
network with [testcontainers-go](https://golang.testcontainers.org/) (override the images
with `BAZARR_IMAGE`, `SONARR_IMAGE`, `RADARR_IMAGE`). Sonarr and Radarr answer to their
short names and to `<app>.<app>.svc.cluster.local`, so the tests exercise the same host
change as a namespace split. They never touch a real instance unless you set `BAZARR_URL`
yourself.

## Releases

Published on the [OpenTofu Registry](https://search.opentofu.org/provider/mcfitz2/bazarr) only, as
`mcfitz2/bazarr`. It is not on the Terraform Registry; Terraform users can point a
`provider_installation` mirror at the GitHub release assets.

Tag `vX.Y.Z` and push the tag. The `Release` workflow builds the archives with GoReleaser and
signs the checksums with the key in the `GPG_PRIVATE_KEY` repository secret
(`39EC6B65884722F2CE54C08793E8686D01C20787`, registered for the `mcfitz2` namespace on the
OpenTofu Registry). The registry picks up new GitHub releases by itself, usually within an hour.
