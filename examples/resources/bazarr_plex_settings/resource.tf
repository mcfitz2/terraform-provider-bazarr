resource "bazarr_plex_settings" "this" {
  enabled        = true
  ip             = "192.168.1.136"
  port           = 32400
  movie_library  = ["Movies"]
  series_library = ["TV Shows"]
}
