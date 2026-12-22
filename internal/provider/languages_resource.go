package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"sort"
	"strconv"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/mcfitz2/terraform-provider-bazarr/internal/client"
)

const languagesID = "languages"

// languagesResource manages Bazarr's enabled languages and its language
// profiles together (Settings > Languages). Bazarr saves both in one form,
// and a save replaces the whole profile list: a profile left out is deleted.
// So this is a singleton that owns every profile.
type languagesResource struct {
	client *client.Client
}

var (
	_ resource.Resource                = &languagesResource{}
	_ resource.ResourceWithConfigure   = &languagesResource{}
	_ resource.ResourceWithImportState = &languagesResource{}
)

func newLanguagesResource() resource.Resource { return &languagesResource{} }

type languagesModel struct {
	ID       types.String `tfsdk:"id"`
	Enabled  types.Set    `tfsdk:"enabled_languages"`
	Profiles []profileTF  `tfsdk:"profiles"`
}

type profileTF struct {
	ProfileID      types.Int64  `tfsdk:"profile_id"`
	Name           types.String `tfsdk:"name"`
	Cutoff         types.Int64  `tfsdk:"cutoff"`
	OriginalFormat types.Int64  `tfsdk:"original_format"`
	Tag            types.String `tfsdk:"tag"`
	MustContain    types.List   `tfsdk:"must_contain"`
	MustNotContain types.List   `tfsdk:"must_not_contain"`
	Items          []itemTF     `tfsdk:"items"`
}

type itemTF struct {
	ID               types.Int64  `tfsdk:"id"`
	Language         types.String `tfsdk:"language"`
	Forced           types.Bool   `tfsdk:"forced"`
	HI               types.Bool   `tfsdk:"hi"`
	AudioExclude     types.Bool   `tfsdk:"audio_exclude"`
	AudioOnlyInclude types.Bool   `tfsdk:"audio_only_include"`
}

// The API's shapes. Item flags travel as the strings "True" and "False".
type apiLanguage struct {
	Code2   string `json:"code2"`
	Enabled bool   `json:"enabled"`
}

type apiProfile struct {
	ProfileID      int64     `json:"profileId"`
	Name           string    `json:"name"`
	Cutoff         *int64    `json:"cutoff"`
	Items          []apiItem `json:"items"`
	MustContain    []string  `json:"mustContain"`
	MustNotContain []string  `json:"mustNotContain"`
	OriginalFormat *int64    `json:"originalFormat"`
	Tag            *string   `json:"tag"`
}

type apiItem struct {
	ID               int64  `json:"id"`
	Language         string `json:"language"`
	AudioExclude     string `json:"audio_exclude"`
	AudioOnlyInclude string `json:"audio_only_include"`
	HI               string `json:"hi"`
	Forced           string `json:"forced"`
}

func pyBool(b bool) string {
	if b {
		return "True"
	}
	return "False"
}

func parsePyBool(s string) bool {
	b, _ := strconv.ParseBool(strings.ToLower(s))
	return b
}

func (r *languagesResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_languages"
}

func (r *languagesResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	emptyList := listdefault.StaticValue(types.ListValueMust(types.StringType, []attr.Value{}))
	flag := func(desc string) schema.BoolAttribute {
		return schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(false), Description: desc}
	}
	resp.Schema = schema.Schema{
		Description: "Bazarr's enabled languages and language profiles (Settings > Languages). Singleton that owns every profile: " +
			"Bazarr replaces the whole profile list on each save, so a profile left out of `profiles` is deleted from Bazarr. " +
			"List profiles in profile_id order. Destroying this resource only removes it from state.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				Description:   "Always \"languages\".",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"enabled_languages": schema.SetAttribute{
				ElementType: types.StringType,
				Required:    true,
				Description: "Two-letter codes of the languages Bazarr offers in profiles, for example [\"en\"]. Must not be empty.",
			},
			"profiles": schema.ListNestedAttribute{
				Required:    true,
				Description: "Every language profile, in profile_id order.",
				NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
					"profile_id":      schema.Int64Attribute{Required: true, Description: "Profile id. Series and movies refer to profiles by this id."},
					"name":            schema.StringAttribute{Required: true, Description: "Profile name."},
					"cutoff":          schema.Int64Attribute{Optional: true, Description: "Item id after which Bazarr stops searching, or 65535 for any. Null for none."},
					"original_format": schema.Int64Attribute{Optional: true, Description: "1 to keep subtitles in their original format. Null for the default."},
					"tag":             schema.StringAttribute{Optional: true, Description: "Sonarr/Radarr tag that assigns this profile. Null for none."},
					"must_contain": schema.ListAttribute{ElementType: types.StringType, Optional: true, Computed: true, Default: emptyList,
						Description: "Words a subtitle release name must contain."},
					"must_not_contain": schema.ListAttribute{ElementType: types.StringType, Optional: true, Computed: true, Default: emptyList,
						Description: "Words a subtitle release name must not contain."},
					"items": schema.ListNestedAttribute{
						Required:    true,
						Description: "The languages wanted, in order.",
						NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
							"id":                 schema.Int64Attribute{Required: true, Description: "Item id, unique in the profile (1, 2, ...)."},
							"language":           schema.StringAttribute{Required: true, Description: "Two-letter language code."},
							"forced":             flag("Forced subtitles only."),
							"hi":                 flag("Hearing-impaired subtitles only."),
							"audio_exclude":      flag("Skip when the audio is already in this language."),
							"audio_only_include": flag("Only when the audio is in this language."),
						}},
					},
				}},
			},
		},
	}
}

func (r *languagesResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func int64Ptr(v types.Int64) *int64 {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}
	n := v.ValueInt64()
	return &n
}

func (r *languagesResource) write(ctx context.Context, m languagesModel) (languagesModel, error) {
	var codes []string
	if d := m.Enabled.ElementsAs(ctx, &codes, false); d.HasError() {
		return m, fmt.Errorf("%v", d)
	}
	if len(codes) == 0 {
		// Bazarr ignores an empty list instead of disabling everything.
		return m, fmt.Errorf("enabled_languages must not be empty")
	}
	sort.Strings(codes)
	profiles := make([]apiProfile, 0, len(m.Profiles))
	for _, p := range m.Profiles {
		ap := apiProfile{
			ProfileID:      p.ProfileID.ValueInt64(),
			Name:           p.Name.ValueString(),
			Cutoff:         int64Ptr(p.Cutoff),
			OriginalFormat: int64Ptr(p.OriginalFormat),
			MustContain:    []string{},
			MustNotContain: []string{},
		}
		if !p.Tag.IsNull() && !p.Tag.IsUnknown() {
			t := p.Tag.ValueString()
			ap.Tag = &t
		}
		if !p.MustContain.IsNull() && !p.MustContain.IsUnknown() {
			p.MustContain.ElementsAs(ctx, &ap.MustContain, false)
		}
		if !p.MustNotContain.IsNull() && !p.MustNotContain.IsUnknown() {
			p.MustNotContain.ElementsAs(ctx, &ap.MustNotContain, false)
		}
		for _, it := range p.Items {
			ap.Items = append(ap.Items, apiItem{
				ID:               it.ID.ValueInt64(),
				Language:         it.Language.ValueString(),
				Forced:           pyBool(it.Forced.ValueBool()),
				HI:               pyBool(it.HI.ValueBool()),
				AudioExclude:     pyBool(it.AudioExclude.ValueBool()),
				AudioOnlyInclude: pyBool(it.AudioOnlyInclude.ValueBool()),
			})
		}
		profiles = append(profiles, ap)
	}
	body, err := json.Marshal(profiles)
	if err != nil {
		return m, err
	}
	form := url.Values{"languages-enabled": codes, "languages-profiles": {string(body)}}
	if err := r.client.PostSettings(ctx, form); err != nil {
		return m, err
	}
	return r.read(ctx)
}

func (r *languagesResource) read(ctx context.Context) (languagesModel, error) {
	var out languagesModel
	var langs []apiLanguage
	if err := r.client.GetJSON(ctx, "/system/languages", &langs); err != nil {
		return out, err
	}
	var enabled []attr.Value
	for _, l := range langs {
		if l.Enabled {
			enabled = append(enabled, types.StringValue(l.Code2))
		}
	}
	set, d := types.SetValue(types.StringType, enabled)
	if d.HasError() {
		return out, fmt.Errorf("%v", d)
	}
	var profiles []apiProfile
	if err := r.client.GetJSON(ctx, "/system/languages/profiles", &profiles); err != nil {
		return out, err
	}
	sort.Slice(profiles, func(i, j int) bool { return profiles[i].ProfileID < profiles[j].ProfileID })
	out.ID = types.StringValue(languagesID)
	out.Enabled = set
	out.Profiles = []profileTF{}
	for _, p := range profiles {
		pt := profileTF{
			ProfileID:      types.Int64Value(p.ProfileID),
			Name:           types.StringValue(p.Name),
			Cutoff:         types.Int64PointerValue(p.Cutoff),
			OriginalFormat: types.Int64PointerValue(p.OriginalFormat),
			Tag:            types.StringPointerValue(p.Tag),
			MustContain:    stringList(p.MustContain),
			MustNotContain: stringList(p.MustNotContain),
			Items:          []itemTF{},
		}
		for _, it := range p.Items {
			pt.Items = append(pt.Items, itemTF{
				ID:               types.Int64Value(it.ID),
				Language:         types.StringValue(it.Language),
				Forced:           types.BoolValue(parsePyBool(it.Forced)),
				HI:               types.BoolValue(parsePyBool(it.HI)),
				AudioExclude:     types.BoolValue(parsePyBool(it.AudioExclude)),
				AudioOnlyInclude: types.BoolValue(parsePyBool(it.AudioOnlyInclude)),
			})
		}
		out.Profiles = append(out.Profiles, pt)
	}
	return out, nil
}

func stringList(items []string) types.List {
	elems := make([]attr.Value, 0, len(items))
	for _, s := range items {
		elems = append(elems, types.StringValue(s))
	}
	return types.ListValueMust(types.StringType, elems)
}

func (r *languagesResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var m languagesModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	out, err := r.write(ctx, m)
	if err != nil {
		resp.Diagnostics.AddError("Write Bazarr languages failed", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, out)...)
}

func (r *languagesResource) Read(ctx context.Context, _ resource.ReadRequest, resp *resource.ReadResponse) {
	out, err := r.read(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Read Bazarr languages failed", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, out)...)
}

func (r *languagesResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var m languagesModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	out, err := r.write(ctx, m)
	if err != nil {
		resp.Diagnostics.AddError("Write Bazarr languages failed", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, out)...)
}

func (r *languagesResource) Delete(_ context.Context, _ resource.DeleteRequest, _ *resource.DeleteResponse) {
}

func (r *languagesResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	if req.ID != languagesID {
		resp.Diagnostics.AddError("Invalid import ID", fmt.Sprintf("use %q", languagesID))
		return
	}
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
