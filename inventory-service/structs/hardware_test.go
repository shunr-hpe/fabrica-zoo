package smd_structs

import (
	"encoding/json"
	"reflect"
	"testing"
)

// Hardware is normally supplied by the generated service.
type Hardware struct{}

func TestHardwareEmbeddedArraysExported(t *testing.T) {
	field, ok := reflect.TypeOf(HardwareSpec{}).FieldByName("HMSTypeArrays")
	if !ok || !field.Anonymous || !field.IsExported() {
		t.Fatal("hardware arrays must be exported and embedded")
	}
}

func TestHardwareEmbeddedArraysJSON(t *testing.T) {
	var nilNodes []*HardwareSpec
	emptyNodes := []*HardwareSpec{}
	nodes := []*HardwareSpec{{ID: "child", Type: "Node"}}

	for _, tt := range []struct {
		name  string
		nodes *[]*HardwareSpec
		want  string
	}{
		{"omitted", nil, `{"ID":"parent","Type":"Cabinet","Ordinal":0,"Status":"","HWInventoryByLocationType":""}`},
		{"null", &nilNodes, `{"ID":"parent","Type":"Cabinet","Ordinal":0,"Status":"","HWInventoryByLocationType":"","Nodes":null}`},
		{"empty", &emptyNodes, `{"ID":"parent","Type":"Cabinet","Ordinal":0,"Status":"","HWInventoryByLocationType":"","Nodes":[]}`},
		{"populated", &nodes, `{"ID":"parent","Type":"Cabinet","Ordinal":0,"Status":"","HWInventoryByLocationType":"","Nodes":[{"ID":"child","Type":"Node","Ordinal":0,"Status":"","HWInventoryByLocationType":""}]}`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			spec := HardwareSpec{ID: "parent", Type: "Cabinet"}
			spec.Nodes = tt.nodes
			got, err := json.Marshal(spec)
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != tt.want {
				t.Fatalf("JSON = %s, want %s", got, tt.want)
			}
			var decoded HardwareSpec
			if err := json.Unmarshal(got, &decoded); err != nil {
				t.Fatal(err)
			}
			if tt.name == "null" {
				if decoded.Nodes != nil {
					t.Fatalf("decoded Nodes = %#v, want nil", decoded.Nodes)
				}
				return
			}
			if !reflect.DeepEqual(decoded, spec) {
				t.Fatalf("round trip = %#v, want %#v", decoded, spec)
			}
		})
	}
}
