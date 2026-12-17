package smd_structs

import "encoding/json"

// ServiceEndpointSpec identifies a service endpoint. The resource identifier is
// the composite of RedfishType and RfEndpointID, so index and uniqueness are
// declared on that pair.
//
// +fabrica:storage=dedicated
// +fabrica:index:fields=RedfishType,RfEndpointID:unique
type ServiceEndpointSpec struct {
	Description string `json:"description,omitempty" yaml:"description,omitempty" validate:"max=200"`

	// +fabrica:field:notnull
	RfEndpointID string `json:"RedfishEndpointID" yaml:"RedfishEndpointID" validate:"required"`
	// +fabrica:field:notnull
	RedfishType    string `json:"RedfishType" yaml:"RedfishType" validate:"required"`
	RedfishSubtype string `json:"RedfishSubtype,omitempty" yaml:"RedfishSubtype,omitempty"`
	UUID           string `json:"UUID" yaml:"UUID"`
	OdataID        string `json:"OdataID" yaml:"OdataID"`

	// These are read-only, derived from associated RfEndpointId in
	// rf.ServiceDescription
	RfEndpointFQDN string `json:"RedfishEndpointFQDN" yaml:"RedfishEndpointFQDN"`
	URL            string `json:"RedfishURL" yaml:"RedfishURL"`

	// These are all stored in the same JSON blob, only one of these
	// one of these will be set, based on the value of RedfishType
	ServiceInfo json.RawMessage `json:"ServiceInfo,omitempty" yaml:"ServiceInfo,omitempty"`
}
