package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/mcfitz2/terraform-provider-bazarr/internal/client"
)

type kind int

const (
	kString kind = iota
	kInt
	kBool
	kStringList
	kPathMappings
)

// field maps one Terraform attribute to one Bazarr setting, named
// "<section>.<key>" as in config.yaml. The form key Bazarr expects on POST is
// "settings-<section>-<key>".
//
// Fields are Required or Optional+Computed. An optional field left out of the
// configuration keeps whatever Bazarr has, so importing a live instance gives
// an empty plan.
type field struct {
	Attr      string
	Setting   string
	Kind      kind
	Required  bool
	Sensitive bool
	Desc      string
}

func (f field) section() string { return strings.SplitN(f.Setting, ".", 2)[0] }
func (f field) key() string     { return strings.SplitN(f.Setting, ".", 2)[1] }
func (f field) formKey() string { return "settings-" + f.section() + "-" + f.key() }

var pathMappingType = types.ObjectType{AttrTypes: map[string]attr.Type{
	"from": types.StringType,
	"to":   types.StringType,
}}

type pathMapping struct {
	From types.String `tfsdk:"from"`
	To   types.String `tfsdk:"to"`
}

func buildAttributes(fields []field) map[string]schema.Attribute {
	out := map[string]schema.Attribute{}
	for _, f := range fields {
		opt := !f.Required
		switch f.Kind {
		case kString:
			a := schema.StringAttribute{Required: f.Required, Optional: opt, Computed: opt, Sensitive: f.Sensitive, Description: f.Desc}
			if opt {
				a.PlanModifiers = []planmodifier.String{stringplanmodifier.UseStateForUnknown()}
			}
			out[f.Attr] = a
		case kInt:
			a := schema.Int64Attribute{Required: f.Required, Optional: opt, Computed: opt, Sensitive: f.Sensitive, Description: f.Desc}
			if opt {
				a.PlanModifiers = []planmodifier.Int64{int64planmodifier.UseStateForUnknown()}
			}
			out[f.Attr] = a
		case kBool:
			a := schema.BoolAttribute{Required: f.Required, Optional: opt, Computed: opt, Sensitive: f.Sensitive, Description: f.Desc}
			if opt {
				a.PlanModifiers = []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()}
			}
			out[f.Attr] = a
		case kStringList:
			a := schema.ListAttribute{ElementType: types.StringType, Required: f.Required, Optional: opt, Computed: opt, Description: f.Desc}
			if opt {
				a.PlanModifiers = []planmodifier.List{listplanmodifier.UseStateForUnknown()}
			}
			out[f.Attr] = a
		case kPathMappings:
			a := schema.ListNestedAttribute{
				Required: f.Required, Optional: opt, Computed: opt, Description: f.Desc,
				NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
					"from": schema.StringAttribute{Required: true, Description: "Path as the *arr app sees it."},
					"to":   schema.StringAttribute{Required: true, Description: "Path as Bazarr sees it."},
				}},
			}
			if opt {
				a.PlanModifiers = []planmodifier.List{listplanmodifier.UseStateForUnknown()}
			}
			out[f.Attr] = a
		}
	}
	return out
}

type attrGetter interface {
	GetAttribute(ctx context.Context, p path.Path, target interface{}) diag.Diagnostics
}

type attrSetter interface {
	SetAttribute(ctx context.Context, p path.Path, val interface{}) diag.Diagnostics
}

// planToForm encodes every field that is known and not null in the plan.
func planToForm(ctx context.Context, src attrGetter, fields []field) (url.Values, diag.Diagnostics) {
	var diags diag.Diagnostics
	form := url.Values{}
	for _, f := range fields {
		p := path.Root(f.Attr)
		switch f.Kind {
		case kString:
			var v types.String
			diags.Append(src.GetAttribute(ctx, p, &v)...)
			if !v.IsNull() && !v.IsUnknown() {
				form.Set(f.formKey(), v.ValueString())
			}
		case kInt:
			var v types.Int64
			diags.Append(src.GetAttribute(ctx, p, &v)...)
			if !v.IsNull() && !v.IsUnknown() {
				form.Set(f.formKey(), strconv.FormatInt(v.ValueInt64(), 10))
			}
		case kBool:
			var v types.Bool
			diags.Append(src.GetAttribute(ctx, p, &v)...)
			if !v.IsNull() && !v.IsUnknown() {
				form.Set(f.formKey(), strconv.FormatBool(v.ValueBool()))
			}
		case kStringList:
			var v types.List
			diags.Append(src.GetAttribute(ctx, p, &v)...)
			if !v.IsNull() && !v.IsUnknown() {
				var items []string
				diags.Append(v.ElementsAs(ctx, &items, false)...)
				setList(form, f.formKey(), items)
			}
		case kPathMappings:
			var v types.List
			diags.Append(src.GetAttribute(ctx, p, &v)...)
			if !v.IsNull() && !v.IsUnknown() {
				var items []pathMapping
				diags.Append(v.ElementsAs(ctx, &items, false)...)
				pairs := make([]string, 0, len(items))
				for _, m := range items {
					if strings.Contains(m.From.ValueString(), ",") || strings.Contains(m.To.ValueString(), ",") {
						diags.AddAttributeError(p, "Unsupported path", "Bazarr stores a path mapping as \"from,to\", so a path cannot contain a comma.")
						continue
					}
					pairs = append(pairs, m.From.ValueString()+","+m.To.ValueString())
				}
				setList(form, f.formKey(), pairs)
			}
		}
	}
	return form, diags
}

// setList sends a list as repeated form values. Bazarr reads a single empty
// value as an empty list.
func setList(form url.Values, key string, items []string) {
	if len(items) == 0 {
		form[key] = []string{""}
		return
	}
	form[key] = items
}

// settingsToState writes every field from the Bazarr settings into dst.
func settingsToState(ctx context.Context, dst attrSetter, fields []field, s client.Settings) diag.Diagnostics {
	var diags diag.Diagnostics
	for _, f := range fields {
		p := path.Root(f.Attr)
		raw, present := s[f.section()][f.key()]
		if !present || raw == nil {
			diags.Append(setNull(ctx, dst, f)...)
			continue
		}
		switch f.Kind {
		case kString:
			str, ok := raw.(string)
			if !ok {
				str = fmt.Sprint(raw)
			}
			diags.Append(dst.SetAttribute(ctx, p, types.StringValue(str))...)
		case kInt:
			if str, ok := raw.(string); ok && str == "" {
				// Bazarr keeps some unset numbers, such as a default
				// profile, as an empty string.
				diags.Append(setNull(ctx, dst, f)...)
				continue
			}
			n, err := toInt64(raw)
			if err != nil {
				diags.AddAttributeError(p, "Unexpected value from Bazarr", fmt.Sprintf("%s: %v", f.Setting, err))
				continue
			}
			diags.Append(dst.SetAttribute(ctx, p, types.Int64Value(n))...)
		case kBool:
			b, ok := raw.(bool)
			if !ok {
				diags.AddAttributeError(p, "Unexpected value from Bazarr", fmt.Sprintf("%s: expected bool, got %T", f.Setting, raw))
				continue
			}
			diags.Append(dst.SetAttribute(ctx, p, types.BoolValue(b))...)
		case kStringList:
			items, ok := raw.([]any)
			if !ok {
				diags.AddAttributeError(p, "Unexpected value from Bazarr", fmt.Sprintf("%s: expected list, got %T", f.Setting, raw))
				continue
			}
			elems := make([]attr.Value, 0, len(items))
			for _, it := range items {
				elems = append(elems, types.StringValue(fmt.Sprint(it)))
			}
			lv, d := types.ListValue(types.StringType, elems)
			diags.Append(d...)
			diags.Append(dst.SetAttribute(ctx, p, lv)...)
		case kPathMappings:
			items, ok := raw.([]any)
			if !ok {
				diags.AddAttributeError(p, "Unexpected value from Bazarr", fmt.Sprintf("%s: expected list, got %T", f.Setting, raw))
				continue
			}
			elems := make([]attr.Value, 0, len(items))
			for _, it := range items {
				pair, ok := it.([]any)
				if !ok || len(pair) != 2 {
					diags.AddAttributeError(p, "Unexpected value from Bazarr", fmt.Sprintf("%s: expected [from, to], got %v", f.Setting, it))
					continue
				}
				ov, d := types.ObjectValue(pathMappingType.AttrTypes, map[string]attr.Value{
					"from": types.StringValue(fmt.Sprint(pair[0])),
					"to":   types.StringValue(fmt.Sprint(pair[1])),
				})
				diags.Append(d...)
				elems = append(elems, ov)
			}
			lv, d := types.ListValue(pathMappingType, elems)
			diags.Append(d...)
			diags.Append(dst.SetAttribute(ctx, p, lv)...)
		}
	}
	return diags
}

func setNull(ctx context.Context, dst attrSetter, f field) diag.Diagnostics {
	p := path.Root(f.Attr)
	switch f.Kind {
	case kString:
		return dst.SetAttribute(ctx, p, types.StringNull())
	case kInt:
		return dst.SetAttribute(ctx, p, types.Int64Null())
	case kBool:
		return dst.SetAttribute(ctx, p, types.BoolNull())
	case kStringList:
		return dst.SetAttribute(ctx, p, types.ListNull(types.StringType))
	case kPathMappings:
		return dst.SetAttribute(ctx, p, types.ListNull(pathMappingType))
	}
	return nil
}

func toInt64(v any) (int64, error) {
	switch n := v.(type) {
	case json.Number:
		return n.Int64()
	case float64:
		return int64(n), nil
	case string:
		return strconv.ParseInt(n, 10, 64)
	}
	return 0, fmt.Errorf("expected number, got %T", v)
}
