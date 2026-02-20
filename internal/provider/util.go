package provider

import (
	"os"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

func envOrValue(val types.String, envKey string) string {
	if !val.IsNull() && !val.IsUnknown() {
		return val.ValueString()
	}
	return os.Getenv(envKey)
}
