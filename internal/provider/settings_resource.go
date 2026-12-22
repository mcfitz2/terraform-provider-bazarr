package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/mcfitz2/terraform-provider-bazarr/internal/client"
)

var sonarrFields = []field{
	{Attr: "enabled", Setting: "general.use_sonarr", Kind: kBool, Desc: "Use Sonarr (general.use_sonarr)."},
	{Attr: "ip", Setting: "sonarr.ip", Kind: kString, Required: true, Desc: "Sonarr hostname or IP."},
	{Attr: "port", Setting: "sonarr.port", Kind: kInt, Required: true, Desc: "Sonarr port."},
	{Attr: "base_url", Setting: "sonarr.base_url", Kind: kString, Desc: "Sonarr URL base, for example /sonarr. Empty for none."},
	{Attr: "ssl", Setting: "sonarr.ssl", Kind: kBool, Desc: "Connect with HTTPS."},
	{Attr: "api_key", Setting: "sonarr.apikey", Kind: kString, Required: true, Sensitive: true, Desc: "Sonarr API key."},
	{Attr: "http_timeout", Setting: "sonarr.http_timeout", Kind: kInt, Desc: "HTTP timeout in seconds (60, 120, 180, 240 or 300)."},
	{Attr: "only_monitored", Setting: "sonarr.only_monitored", Kind: kBool, Desc: "Search subtitles only for monitored episodes."},
	{Attr: "series_sync", Setting: "sonarr.series_sync", Kind: kInt, Desc: "Series sync interval in minutes."},
	{Attr: "series_sync_on_live", Setting: "sonarr.series_sync_on_live", Kind: kBool, Desc: "Sync series from Sonarr's SignalR feed."},
	{Attr: "sync_only_monitored_series", Setting: "sonarr.sync_only_monitored_series", Kind: kBool, Desc: "Sync only monitored series."},
	{Attr: "sync_only_monitored_episodes", Setting: "sonarr.sync_only_monitored_episodes", Kind: kBool, Desc: "Sync only monitored episodes."},
	{Attr: "full_update", Setting: "sonarr.full_update", Kind: kString, Desc: "Full update frequency: Manually, Daily or Weekly."},
	{Attr: "full_update_day", Setting: "sonarr.full_update_day", Kind: kInt, Desc: "Day of week for a weekly full update (0-6)."},
	{Attr: "full_update_hour", Setting: "sonarr.full_update_hour", Kind: kInt, Desc: "Hour for the full update (0-23)."},
	{Attr: "excluded_tags", Setting: "sonarr.excluded_tags", Kind: kStringList, Desc: "Sonarr tags to ignore."},
	{Attr: "excluded_series_types", Setting: "sonarr.excluded_series_types", Kind: kStringList, Desc: "Series types to ignore (standard, anime, daily)."},
	{Attr: "exclude_season_zero", Setting: "sonarr.exclude_season_zero", Kind: kBool, Desc: "Ignore season 0 (specials)."},
	{Attr: "defer_search_signalr", Setting: "sonarr.defer_search_signalr", Kind: kBool, Desc: "Defer searching for SignalR events to the scheduled search."},
	{Attr: "use_ffprobe_cache", Setting: "sonarr.use_ffprobe_cache", Kind: kBool, Desc: "Cache ffprobe results."},
	{Attr: "path_mappings", Setting: "general.path_mappings", Kind: kPathMappings, Desc: "Path mappings for series (general.path_mappings)."},
}

var radarrFields = []field{
	{Attr: "enabled", Setting: "general.use_radarr", Kind: kBool, Desc: "Use Radarr (general.use_radarr)."},
	{Attr: "ip", Setting: "radarr.ip", Kind: kString, Required: true, Desc: "Radarr hostname or IP."},
	{Attr: "port", Setting: "radarr.port", Kind: kInt, Required: true, Desc: "Radarr port."},
	{Attr: "base_url", Setting: "radarr.base_url", Kind: kString, Desc: "Radarr URL base, for example /radarr. Empty for none."},
	{Attr: "ssl", Setting: "radarr.ssl", Kind: kBool, Desc: "Connect with HTTPS."},
	{Attr: "api_key", Setting: "radarr.apikey", Kind: kString, Required: true, Sensitive: true, Desc: "Radarr API key."},
	{Attr: "http_timeout", Setting: "radarr.http_timeout", Kind: kInt, Desc: "HTTP timeout in seconds (60, 120, 180, 240 or 300)."},
	{Attr: "only_monitored", Setting: "radarr.only_monitored", Kind: kBool, Desc: "Search subtitles only for monitored movies."},
	{Attr: "movies_sync", Setting: "radarr.movies_sync", Kind: kInt, Desc: "Movie sync interval in minutes."},
	{Attr: "movies_sync_on_live", Setting: "radarr.movies_sync_on_live", Kind: kBool, Desc: "Sync movies from Radarr's SignalR feed."},
	{Attr: "sync_only_monitored_movies", Setting: "radarr.sync_only_monitored_movies", Kind: kBool, Desc: "Sync only monitored movies."},
	{Attr: "full_update", Setting: "radarr.full_update", Kind: kString, Desc: "Full update frequency: Manually, Daily or Weekly."},
	{Attr: "full_update_day", Setting: "radarr.full_update_day", Kind: kInt, Desc: "Day of week for a weekly full update (0-6)."},
	{Attr: "full_update_hour", Setting: "radarr.full_update_hour", Kind: kInt, Desc: "Hour for the full update (0-23)."},
	{Attr: "excluded_tags", Setting: "radarr.excluded_tags", Kind: kStringList, Desc: "Radarr tags to ignore."},
	{Attr: "defer_search_signalr", Setting: "radarr.defer_search_signalr", Kind: kBool, Desc: "Defer searching for SignalR events to the scheduled search."},
	{Attr: "use_ffprobe_cache", Setting: "radarr.use_ffprobe_cache", Kind: kBool, Desc: "Cache ffprobe results."},
	{Attr: "path_mappings", Setting: "general.path_mappings_movie", Kind: kPathMappings, Desc: "Path mappings for movies (general.path_mappings_movie)."},
}

var plexFields = []field{
	{Attr: "enabled", Setting: "general.use_plex", Kind: kBool, Desc: "Use the Plex integration (general.use_plex)."},
	{Attr: "ip", Setting: "plex.ip", Kind: kString, Required: true, Desc: "Plex hostname or IP."},
	{Attr: "port", Setting: "plex.port", Kind: kInt, Required: true, Desc: "Plex port, normally 32400."},
	{Attr: "ssl", Setting: "plex.ssl", Kind: kBool, Desc: "Connect with HTTPS."},
	{Attr: "movie_library", Setting: "plex.movie_library", Kind: kStringList, Desc: "Plex movie library names to refresh."},
	{Attr: "series_library", Setting: "plex.series_library", Kind: kStringList, Desc: "Plex series library names to refresh."},
	{Attr: "update_movie_library", Setting: "plex.update_movie_library", Kind: kBool, Desc: "Refresh the movie library after a subtitle download."},
	{Attr: "update_series_library", Setting: "plex.update_series_library", Kind: kBool, Desc: "Refresh the series library after a subtitle download."},
	{Attr: "set_movie_added", Setting: "plex.set_movie_added", Kind: kBool, Desc: "Bump the movie's added date in Plex."},
	{Attr: "set_episode_added", Setting: "plex.set_episode_added", Kind: kBool, Desc: "Bump the episode's added date in Plex."},
}

// settingsResource manages one group of Bazarr settings. Bazarr has exactly
// one of each group, so the resource is a singleton: create and update both
// POST the configured keys, and destroy only forgets the resource (Bazarr has
// no "unset" for settings).
type settingsResource struct {
	client *client.Client
	name   string // sonarr, radarr, plex
	label  string
	extra  string
	desc   string // replaces the default description when set
	fields []field
}

var (
	_ resource.Resource                = &settingsResource{}
	_ resource.ResourceWithConfigure   = &settingsResource{}
	_ resource.ResourceWithImportState = &settingsResource{}
)

const signalrNote = " When a save changes the connection, Bazarr answers only after its SignalR client has connected to the new address, so the target must be reachable at apply time; otherwise the apply times out after 60 seconds (Bazarr has still saved the change, and the next plan shows no diff)."

func newSonarrSettingsResource() resource.Resource {
	return &settingsResource{name: "sonarr", label: "Sonarr", fields: sonarrFields, extra: signalrNote}
}

func newRadarrSettingsResource() resource.Resource {
	return &settingsResource{name: "radarr", label: "Radarr", fields: radarrFields, extra: signalrNote}
}

func newPlexSettingsResource() resource.Resource {
	return &settingsResource{name: "plex", label: "Plex", fields: plexFields,
		extra: " Plex authentication (API key or OAuth token) is not managed: Bazarr encrypts it and it is set through the Plex sign-in in the UI."}
}

func newGeneralSettingsResource() resource.Resource {
	return &settingsResource{name: "general", label: "General", fields: generalFields,
		desc: "Bazarr's subtitle-handling settings from its general section (Settings > Subtitles, Providers, Scheduler and General): " +
			"enabled providers, scores, upgrades, embedded subtitles, file placement, defaults for new series and movies, post-processing and updates. " +
			"Singleton. Optional attributes left out of the configuration keep the value Bazarr already has. Destroying this resource only removes it from state. " +
			"Not covered: host settings, the Sonarr/Radarr/Plex connections (their own resources), provider accounts and the external webhook."}
}

func (r *settingsResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_" + r.name + "_settings"
}

func (r *settingsResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	attrs := buildAttributes(r.fields)
	attrs["id"] = schema.StringAttribute{
		Computed:      true,
		Description:   fmt.Sprintf("Always %q.", r.name),
		PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
	}
	desc := r.desc
	if desc == "" {
		desc = fmt.Sprintf("Bazarr's %s connection settings (Settings > %s). Singleton. Optional attributes left out of the configuration keep the value Bazarr already has. "+
			"Destroying this resource only removes it from state.%s", r.label, r.label, r.extra)
	}
	resp.Schema = schema.Schema{
		Description: desc,
		Attributes:  attrs,
	}
}

func (r *settingsResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	c, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected provider data", fmt.Sprintf("got %T", req.ProviderData))
		return
	}
	r.client = c
}

func (r *settingsResource) write(ctx context.Context, plan attrGetter, state attrSetter) error {
	form, diags := planToForm(ctx, plan, r.fields)
	if diags.HasError() {
		return fmt.Errorf("%v", diags)
	}
	if err := r.client.PostSettings(ctx, form); err != nil {
		return err
	}
	return r.read(ctx, state)
}

func (r *settingsResource) read(ctx context.Context, state attrSetter) error {
	s, err := r.client.GetSettings(ctx)
	if err != nil {
		return err
	}
	if d := state.SetAttribute(ctx, path.Root("id"), types.StringValue(r.name)); d.HasError() {
		return fmt.Errorf("%v", d)
	}
	if d := settingsToState(ctx, state, r.fields, s); d.HasError() {
		return fmt.Errorf("%v", d)
	}
	return nil
}

func (r *settingsResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	if err := r.write(ctx, req.Plan, &resp.State); err != nil {
		resp.Diagnostics.AddError("Write "+r.label+" settings failed", err.Error())
	}
}

func (r *settingsResource) Read(ctx context.Context, _ resource.ReadRequest, resp *resource.ReadResponse) {
	if err := r.read(ctx, &resp.State); err != nil {
		resp.Diagnostics.AddError("Read "+r.label+" settings failed", err.Error())
	}
}

func (r *settingsResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	if err := r.write(ctx, req.Plan, &resp.State); err != nil {
		resp.Diagnostics.AddError("Write "+r.label+" settings failed", err.Error())
	}
}

func (r *settingsResource) Delete(_ context.Context, _ resource.DeleteRequest, _ *resource.DeleteResponse) {
}

func (r *settingsResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	if req.ID != r.name {
		resp.Diagnostics.AddError("Invalid import ID", fmt.Sprintf("use %q", r.name))
		return
	}
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
