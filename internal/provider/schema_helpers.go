package provider

import (
	"regexp"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	dschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	rschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

// spamListEntryPattern and spamListEntryMaxLength are the constraints the
// OpenAPI spec declares for a spam blacklist/whitelist `entry`
// (api/openapi.yaml: maxLength 254 and this pattern, on both POST bodies).
var spamListEntryPattern = regexp.MustCompile(`^[a-zA-Z0-9@.\-_*+=]+$`)

const spamListEntryMaxLength = 254

// spamListEntryAttribute returns the `entry` attribute shared by the two spam
// list resources: required, replace-on-change, and validated at plan time
// against the spec's length and character set.
func spamListEntryAttribute(desc string) rschema.StringAttribute {
	attr := requiredReplaceString(desc)

	attr.Validators = []validator.String{
		stringvalidator.LengthAtMost(spamListEntryMaxLength),
		stringvalidator.RegexMatches(spamListEntryPattern, "must contain only letters, numbers, and the characters @ . - _ * + ="),
	}

	return attr
}

// computedIDAttribute returns the standard resource `id` attribute: a
// computed string held stable across plans with UseStateForUnknown. desc is
// the per-resource MarkdownDescription.
func computedIDAttribute(desc string) rschema.StringAttribute {
	return rschema.StringAttribute{
		MarkdownDescription: desc,
		Computed:            true,
		PlanModifiers: []planmodifier.String{
			stringplanmodifier.UseStateForUnknown(),
		},
	}
}

// dataSourceIDAttribute returns the standard data-source `id` attribute: a
// plain computed string (no plan modifier — data sources are read each plan).
func dataSourceIDAttribute(desc string) dschema.StringAttribute {
	return dschema.StringAttribute{
		MarkdownDescription: desc,
		Computed:            true,
	}
}

// requiredReplaceString returns a required string attribute that forces
// replacement when changed — the shape used for the immutable identity
// inputs (domain, alias, entry, …) the MXroute API cannot update in place.
func requiredReplaceString(desc string) rschema.StringAttribute {
	return rschema.StringAttribute{
		MarkdownDescription: desc,
		Required:            true,
		PlanModifiers: []planmodifier.String{
			stringplanmodifier.RequiresReplace(),
		},
	}
}
