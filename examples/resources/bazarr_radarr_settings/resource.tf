resource "bazarr_radarr_settings" "this" {
  enabled = true
  ip      = "radarr.radarr.svc.cluster.local"
  port    = 7878
  ssl     = false
  api_key = var.radarr_api_key
}
