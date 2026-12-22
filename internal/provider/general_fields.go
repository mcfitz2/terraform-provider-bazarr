package provider

// generalFields are the subtitle-handling settings in Bazarr's "general"
// section: which providers to search, scores, upgrades, embedded subtitles,
// file placement, post-processing and updates. Host settings (bind address,
// port, base URL, instance name), the Sonarr/Radarr/Plex switches (owned by
// their own resources) and the external webhook (it has a password) are not
// here.
var generalFields = []field{
	// Providers and search.
	{Attr: "enabled_providers", Setting: "general.enabled_providers", Kind: kStringList, Desc: "Subtitle providers to search, by Bazarr's provider name (for example opensubtitlescom, embeddedsubtitles). Providers that need an account also need their own settings, which this resource does not manage."},
	{Attr: "minimum_score", Setting: "general.minimum_score", Kind: kInt, Desc: "Minimum score for an episode subtitle, in percent."},
	{Attr: "minimum_score_movie", Setting: "general.minimum_score_movie", Kind: kInt, Desc: "Minimum score for a movie subtitle, in percent."},
	{Attr: "use_scenename", Setting: "general.use_scenename", Kind: kBool, Desc: "Use the scene name from Sonarr/Radarr when searching."},
	{Attr: "single_language", Setting: "general.single_language", Kind: kBool, Desc: "Save subtitles without a language code in the file name (only one language allowed)."},
	{Attr: "adaptive_searching", Setting: "general.adaptive_searching", Kind: kBool, Desc: "Search less often for items that keep failing."},
	{Attr: "adaptive_searching_delay", Setting: "general.adaptive_searching_delay", Kind: kString, Desc: "Time before adaptive searching starts, for example 3w."},
	{Attr: "adaptive_searching_delta", Setting: "general.adaptive_searching_delta", Kind: kString, Desc: "Time between adaptive searches, for example 1w."},
	{Attr: "wanted_search_frequency", Setting: "general.wanted_search_frequency", Kind: kInt, Desc: "Hours between searches for missing episode subtitles."},
	{Attr: "wanted_search_frequency_movie", Setting: "general.wanted_search_frequency_movie", Kind: kInt, Desc: "Hours between searches for missing movie subtitles."},
	{Attr: "concurrent_jobs", Setting: "general.concurrent_jobs", Kind: kInt, Desc: "Number of jobs Bazarr runs at once."},
	{Attr: "multithreading", Setting: "general.multithreading", Kind: kBool, Desc: "Search providers in parallel."},

	// Upgrades.
	{Attr: "upgrade_subs", Setting: "general.upgrade_subs", Kind: kBool, Desc: "Replace downloaded subtitles with better-scored ones."},
	{Attr: "days_to_upgrade_subs", Setting: "general.days_to_upgrade_subs", Kind: kInt, Desc: "How many days after download a subtitle may still be upgraded."},
	{Attr: "upgrade_frequency", Setting: "general.upgrade_frequency", Kind: kInt, Desc: "Hours between upgrade searches."},
	{Attr: "upgrade_manual", Setting: "general.upgrade_manual", Kind: kBool, Desc: "Also upgrade subtitles that were downloaded manually."},

	// Embedded subtitles and audio.
	{Attr: "use_embedded_subs", Setting: "general.use_embedded_subs", Kind: kBool, Desc: "Count subtitles embedded in the video file."},
	{Attr: "embedded_subs_show_desired", Setting: "general.embedded_subs_show_desired", Kind: kBool, Desc: "Show only the embedded subtitles that match a language profile."},
	{Attr: "embedded_subtitles_parser", Setting: "general.embedded_subtitles_parser", Kind: kString, Desc: "Tool that reads embedded tracks: ffprobe or mediainfo."},
	{Attr: "ignore_pgs_subs", Setting: "general.ignore_pgs_subs", Kind: kBool, Desc: "Ignore embedded PGS (image) subtitles."},
	{Attr: "ignore_vobsub_subs", Setting: "general.ignore_vobsub_subs", Kind: kBool, Desc: "Ignore embedded VobSub (image) subtitles."},
	{Attr: "ignore_ass_subs", Setting: "general.ignore_ass_subs", Kind: kBool, Desc: "Ignore embedded ASS subtitles."},
	{Attr: "parse_embedded_audio_track", Setting: "general.parse_embedded_audio_track", Kind: kBool, Desc: "Read the audio language from the file instead of Sonarr/Radarr."},
	{Attr: "default_und_audio_lang", Setting: "general.default_und_audio_lang", Kind: kString, Desc: "Language to assume for an audio track with no language. Empty for none."},
	{Attr: "default_und_embedded_subtitles_lang", Setting: "general.default_und_embedded_subtitles_lang", Kind: kString, Desc: "Language to assume for an embedded subtitle with no language. Empty for none."},

	// Files.
	{Attr: "subfolder", Setting: "general.subfolder", Kind: kString, Desc: "Where subtitles are saved: current, relative or absolute."},
	{Attr: "subfolder_custom", Setting: "general.subfolder_custom", Kind: kString, Desc: "Folder for the relative or absolute choice. Empty for none."},
	{Attr: "hi_extension", Setting: "general.hi_extension", Kind: kString, Desc: "File name tag for hearing-impaired subtitles: hi, cc or sdh."},
	{Attr: "utf8_encode", Setting: "general.utf8_encode", Kind: kBool, Desc: "Re-encode downloaded subtitles as UTF-8."},
	{Attr: "chmod_enabled", Setting: "general.chmod_enabled", Kind: kBool, Desc: "Set file permissions on downloaded subtitles."},
	{Attr: "chmod", Setting: "general.chmod", Kind: kString, Desc: "Permissions to set, in octal, for example 0640."},

	// Defaults for new series and movies.
	{Attr: "serie_default_enabled", Setting: "general.serie_default_enabled", Kind: kBool, Desc: "Give new series a language profile."},
	{Attr: "serie_default_profile", Setting: "general.serie_default_profile", Kind: kInt, Desc: "Language profile id for new series. Null when none is set."},
	{Attr: "movie_default_enabled", Setting: "general.movie_default_enabled", Kind: kBool, Desc: "Give new movies a language profile."},
	{Attr: "movie_default_profile", Setting: "general.movie_default_profile", Kind: kInt, Desc: "Language profile id for new movies. Null when none is set."},
	{Attr: "serie_tag_enabled", Setting: "general.serie_tag_enabled", Kind: kBool, Desc: "Pick the series' language profile from its Sonarr tags."},
	{Attr: "movie_tag_enabled", Setting: "general.movie_tag_enabled", Kind: kBool, Desc: "Pick the movie's language profile from its Radarr tags."},

	// Post-processing.
	{Attr: "use_postprocessing", Setting: "general.use_postprocessing", Kind: kBool, Desc: "Run a command after each subtitle download."},
	{Attr: "postprocessing_cmd", Setting: "general.postprocessing_cmd", Kind: kString, Desc: "The post-processing command. Empty for none."},
	{Attr: "use_postprocessing_threshold", Setting: "general.use_postprocessing_threshold", Kind: kBool, Desc: "Run the command only below a score, for episodes."},
	{Attr: "postprocessing_threshold", Setting: "general.postprocessing_threshold", Kind: kInt, Desc: "Score threshold for episodes."},
	{Attr: "use_postprocessing_threshold_movie", Setting: "general.use_postprocessing_threshold_movie", Kind: kBool, Desc: "Run the command only below a score, for movies."},
	{Attr: "postprocessing_threshold_movie", Setting: "general.postprocessing_threshold_movie", Kind: kInt, Desc: "Score threshold for movies."},

	// Updates and logging.
	{Attr: "auto_update", Setting: "general.auto_update", Kind: kBool, Desc: "Let Bazarr update itself. Has no effect in most container images."},
	{Attr: "branch", Setting: "general.branch", Kind: kString, Desc: "Update branch: master or development."},
	{Attr: "debug", Setting: "general.debug", Kind: kBool, Desc: "Debug logging."},
}
