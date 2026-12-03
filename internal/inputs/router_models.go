package inputs

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/Interactive-AI-Labs/interactive-cli/internal/clients/platform"
)

// RouterModelRegions are the advertised --region values; "us" is still accepted for "global".
var RouterModelRegions = []string{regionGlobal, platform.RouterModelRegionEU}

const regionGlobal = "global"

// PrepareRouterModelListOptions cannot reuse ValidatePagination: page is 0-indexed, limit max 100.
func PrepareRouterModelListOptions(
	opts platform.RouterModelListOptions,
) (platform.RouterModelListOptions, error) {
	if opts.Page < 0 {
		return opts, fmt.Errorf("page must be >= 0, got %d", opts.Page)
	}
	if opts.Limit < 1 || opts.Limit > 100 {
		return opts, fmt.Errorf("limit must be between 1 and 100, got %d", opts.Limit)
	}
	switch opts.Region {
	case "", platform.RouterModelRegionUS, platform.RouterModelRegionEU:
	case regionGlobal:
		opts.Region = platform.RouterModelRegionUS
	default:
		return opts, fmt.Errorf(
			"invalid region %q: must be one of %s",
			opts.Region,
			strings.Join(RouterModelRegions, ", "),
		)
	}
	return opts, nil
}

// The platform's path converter: any case, dashes optional. Anything else would reach a sibling route
// under /api/v1/models/ and print its body as a model.
var routerModelID = regexp.MustCompile(
	`^[0-9a-fA-F]{8}-?[0-9a-fA-F]{4}-?[0-9a-fA-F]{4}-?[0-9a-fA-F]{4}-?[0-9a-fA-F]{12}$`,
)

func ValidateRouterModelID(id string) error {
	if !routerModelID.MatchString(id) {
		return fmt.Errorf(
			"model id %q is not a UUID; pass a model_uuid from 'iai router models list --json'",
			id,
		)
	}
	return nil
}
