package smd_structs

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestDescriptionJSON(t *testing.T) {
	tests := []struct {
		name string
		spec any
		key  string
	}{
		{"component", ComponentSpec{Description: "details"}, "description"},
		{"component endpoint", ComponentEndpointSpec{Description: "details"}, "description"},
		{"ethernet interface", EthernetInterfaceSpec{Description: "details"}, "Description"},
		{"group", GroupSpec{Description: "details"}, "description"},
		{"hardware", HardwareSpec{Description: "details"}, "description"},
		{"redfish endpoint", RedfishEndpointSpec{Description: "details"}, "description"},
		{"service endpoint", ServiceEndpointSpec{Description: "details"}, "description"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data, err := json.Marshal(tt.spec)
			if err != nil {
				t.Fatal(err)
			}
			var fields map[string]json.RawMessage
			if err := json.Unmarshal(data, &fields); err != nil {
				t.Fatal(err)
			}
			if string(fields[tt.key]) != `"details"` {
				t.Fatalf("description field %q = %s", tt.key, fields[tt.key])
			}
			for key := range fields {
				if strings.EqualFold(key, "description") && key != tt.key {
					t.Fatalf("unexpected description field %q", key)
				}
			}
		})
	}
}
