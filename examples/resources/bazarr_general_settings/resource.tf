resource "bazarr_general_settings" "this" {
  enabled_providers    = ["embeddedsubtitles", "gestdown", "yifysubtitles"]
  minimum_score        = 90
  minimum_score_movie  = 70
  upgrade_subs         = true
  days_to_upgrade_subs = 7
  use_embedded_subs    = true
  subfolder            = "current"

  serie_default_enabled = true
  serie_default_profile = 1
  movie_default_enabled = true
  movie_default_profile = 1
}
