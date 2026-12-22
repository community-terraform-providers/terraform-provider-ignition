package ignition

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

var testProviderFactories = map[string]func() (*schema.Provider, error){
	"ignition": func() (*schema.Provider, error) { return Provider(), nil },
}

func TestProvider(t *testing.T) {
	if err := Provider().InternalValidate(); err != nil {
		t.Fatalf("err: %s", err)
	}
}
