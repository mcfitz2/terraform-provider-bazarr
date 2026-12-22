resource "bazarr_languages" "this" {
  enabled_languages = ["en"]

  # Every profile Bazarr should have. A profile left out is deleted.
  profiles = [
    {
      profile_id = 1
      name       = "English"
      items = [
        { id = 1, language = "en" },
      ]
    },
  ]
}
