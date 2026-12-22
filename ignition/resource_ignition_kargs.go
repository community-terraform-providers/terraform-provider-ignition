package ignition

import (
	"context"
	"encoding/json"

	"github.com/coreos/ignition/v2/config/v3_6/types"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func dataSourceKargs() *schema.Resource {
	return &schema.Resource{
		ReadContext: resourceKargsRead,
		Schema: map[string]*schema.Schema{
			"shouldexist": {
				Type:     schema.TypeList,
				Optional: true,
				ForceNew: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
			},
			"shouldnotexist": {
				Type:     schema.TypeList,
				Optional: true,
				ForceNew: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
			},
			"rendered": {
				Type:     schema.TypeString,
				Computed: true,
			},
		},
	}
}

func resourceKargsRead(_ context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	id, err := buildKargs(d)
	if err != nil {
		return diag.FromErr(err)
	}

	d.SetId(id)
	return nil
}

func buildKargs(d *schema.ResourceData) (string, error) {
	kargs := &types.KernelArguments{}

	for _, value := range d.Get("shouldexist").([]interface{}) {
		kargs.ShouldExist = append(kargs.ShouldExist, types.KernelArgument(value.(string)))
	}

	for _, value := range d.Get("shouldnotexist").([]interface{}) {
		kargs.ShouldNotExist = append(kargs.ShouldNotExist, types.KernelArgument(value.(string)))
	}

	b, err := json.Marshal(kargs)
	if err != nil {
		return "", err
	}
	err = d.Set("rendered", string(b))
	if err != nil {
		return "", err
	}

	return hash(string(b)), nil
}
