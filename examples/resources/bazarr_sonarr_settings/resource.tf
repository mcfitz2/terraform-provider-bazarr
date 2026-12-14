resource "bazarr_sonarr_settings" "this" {
  enabled  = true
  ip       = "sonarr.sonarr.svc.cluster.local"
  port     = 8989
  base_url = ""
  ssl      = false
  api_key  = var.sonarr_api_key

  path_mappings = [
    { from = "/tv", to = "/tv" },
  ]
}
