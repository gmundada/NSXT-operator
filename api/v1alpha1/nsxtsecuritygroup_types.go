/*
Copyright 2026.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// EDIT THIS FILE!  THIS IS SCAFFOLDING FOR YOU TO OWN!
// NOTE: json tags are required.  Any new fields you add must have json tags for the fields to be serialized.

// NSXTSecurityGroupSpec defines the desired state of NSXTSecurityGroup
type NSXTSecurityGroupSpec struct {
	// DisplayName is the display name of the security group in NSX-T
	// +kubebuilder:validation:Required
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=255
	DisplayName string `json:"displayName"`

	// Description provides additional details about the security group
	// +optional
	// +kubebuilder:validation:MaxLength=1024
	Description string `json:"description,omitempty"`

	// Tags are key-value pairs associated with the security group in NSX-T
	// +optional
	Tags []NSXTTag `json:"tags,omitempty"`

	// Scope defines the scope of the security group (e.g., "/infra/domains/default")
	// +optional
	// +kubebuilder:default="/infra/domains/default"
	Scope string `json:"scope,omitempty"`

	// NSXTManagerRef references the secret containing NSX-T Manager credentials
	// +kubebuilder:validation:Required
	NSXTManagerRef SecretReference `json:"nsxtManagerRef"`
}

// NSXTTag represents a tag in NSX-T
type NSXTTag struct {
	// Scope of the tag
	// +optional
	Scope string `json:"scope,omitempty"`

	// Tag value
	// +kubebuilder:validation:Required
	Tag string `json:"tag"`
}

// SecretReference contains information to locate a secret
type SecretReference struct {
	// Name of the secret
	// +kubebuilder:validation:Required
	Name string `json:"name"`

	// Namespace of the secret. If empty, uses the same namespace as the NSXTSecurityGroup
	// +optional
	Namespace string `json:"namespace,omitempty"`
}

// NSXTSecurityGroupStatus defines the observed state of NSXTSecurityGroup.
type NSXTSecurityGroupStatus struct {
	// NSXTID is the unique identifier of the security group in NSX-T
	// +optional
	NSXTID string `json:"nsxtId,omitempty"`

	// NSXTPath is the full policy path of the security group in NSX-T
	// +optional
	NSXTPath string `json:"nsxtPath,omitempty"`

	// ObservedGeneration reflects the generation of the most recently observed NSXTSecurityGroup
	// +optional
	ObservedGeneration int64 `json:"observedGeneration,omitempty"`

	// Conditions represent the current state of the NSXTSecurityGroup resource.
	// +listType=map
	// +listMapKey=type
	// +optional
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:shortName=nsxtsg
// +kubebuilder:printcolumn:name="DisplayName",type=string,JSONPath=`.spec.displayName`
// +kubebuilder:printcolumn:name="NSXT-ID",type=string,JSONPath=`.status.nsxtId`
// +kubebuilder:printcolumn:name="Ready",type=string,JSONPath=`.status.conditions[?(@.type=="Ready")].status`
// +kubebuilder:printcolumn:name="Age",type=date,JSONPath=`.metadata.creationTimestamp`

// NSXTSecurityGroup is the Schema for the nsxtsecuritygroups API
type NSXTSecurityGroup struct {
	metav1.TypeMeta `json:",inline"`

	// metadata is a standard object metadata
	// +optional
	metav1.ObjectMeta `json:"metadata,omitzero"`

	// spec defines the desired state of NSXTSecurityGroup
	// +required
	Spec NSXTSecurityGroupSpec `json:"spec"`

	// status defines the observed state of NSXTSecurityGroup
	// +optional
	Status NSXTSecurityGroupStatus `json:"status,omitzero"`
}

// +kubebuilder:object:root=true

// NSXTSecurityGroupList contains a list of NSXTSecurityGroup
type NSXTSecurityGroupList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitzero"`
	Items           []NSXTSecurityGroup `json:"items"`
}

func init() {
	SchemeBuilder.Register(&NSXTSecurityGroup{}, &NSXTSecurityGroupList{})
}
