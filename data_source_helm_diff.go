package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func dataSourceHelmDiff() *schema.Resource {
	return &schema.Resource{
		ReadContext: dataSourceHelmDiffRead,
		Schema: map[string]*schema.Schema{
			"chart_path": {
				Type:     schema.TypeString,
				Required: true,
			},
			"release_name": {
				Type:     schema.TypeString,
				Required: true,
			},
			"namespace": {
				Type:     schema.TypeString,
				Optional: true,
				Default:  "default",
			},
			"kube_config": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"values_files": {
				Type:     schema.TypeList,
				Optional: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
			},
			"extra_args": {
				Type:     schema.TypeList,
				Optional: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
			},

			// outputs
			"diff": {
				Type:     schema.TypeString,
				Computed: true,
			},
		},
	}
}

func dataSourceHelmDiffRead(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	var diags diag.Diagnostics

	chart := d.Get("chart_path").(string)
	release := d.Get("release_name").(string)
	namespace := d.Get("namespace").(string)
	valuesFileIface, hasValues := d.GetOk("values_files")
	valuesFiles := []string{}

	extra := []string{}
	if ea, ok := d.GetOk("extra_args"); ok {
		for _, v := range ea.([]interface{}) {
			extra = append(extra, v.(string))
		}
	}

	// Build command: helm diff upgrade --allow-unreleased <release> <chart> [--namespace ns] [-f values] [extra...]
	args := []string{"diff", "upgrade", "--allow-unreleased", release, chart}
	if namespace != "" {
		args = append(args, "--namespace", namespace)
	}

	// optional kubeconfig path
	if kc, ok := d.GetOk("kube_config"); ok {
		if ks, sok := kc.(string); sok && ks != "" {
			args = append(args, "--kubeconfig", ks)
		}
	}
	if hasValues {
		switch v := valuesFileIface.(type) {
		case []interface{}:
			for _, iv := range v {
				if s, ok := iv.(string); ok && s != "" {
					valuesFiles = append(valuesFiles, s)
				}
			}
		case string:
			// defensive: accept single string too
			if v != "" {
				valuesFiles = append(valuesFiles, v)
			}
		}
		for _, vf := range valuesFiles {
			args = append(args, "-f", vf)
		}
	}
	if len(extra) > 0 {
		args = append(args, extra...)
	}

	// run helm
	cmd := exec.Command("helm", args...)
	outBytes, err := cmd.CombinedOutput()
	output := string(outBytes)

	// treat any non-zero exit as error; `helm diff` prints nothing when no changes
	if err != nil {
		diags = append(diags, diag.Diagnostic{
			Severity: diag.Error,
			Summary:  "helm diff failed",
			Detail:   fmt.Sprintf("command: helm %s\nerror: %v\noutput: %s", strings.Join(args, " "), err, output),
		})
		return diags
	}

	// set ID to hash of inputs (simple JSON encode)
	inputs := map[string]interface{}{
		"chart":        chart,
		"release":      release,
		"namespace":    namespace,
		"values_files": valuesFiles,
		"kube_config": func() interface{} {
			if kc, ok := d.GetOk("kube_config"); ok {
				if ks, sok := kc.(string); sok {
					return ks
				}
			}
			return ""
		}(),
		"extra_args": extra,
	}
	idBytes, _ := json.Marshal(inputs)
	sum := sha256.Sum256(idBytes)
	d.SetId(hex.EncodeToString(sum[:]))

	// set outputs
	if err := d.Set("diff", output); err != nil {
		diags = append(diags, diag.Diagnostic{
			Severity: diag.Error,
			Summary:  "Failed to set diff",
			Detail:   err.Error(),
		})
		return diags
	}

	return diags
}
