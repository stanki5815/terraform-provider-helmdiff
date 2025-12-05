package main

import (
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func Provider() *schema.Provider {
	return &schema.Provider{
		Schema: map[string]*schema.Schema{
			// provider-level config (none required for now)
		},
		DataSourcesMap: map[string]*schema.Resource{
			"helmdiff_helm_diff": dataSourceHelmDiff(),
		},
		ResourcesMap: map[string]*schema.Resource{},
	}
}
