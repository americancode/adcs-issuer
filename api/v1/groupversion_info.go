// Package v1 contains API Schema definitions for the adcs v1 API group
// +kubebuilder:object:generate=true
// +groupName=adcs.certmanager.csf.nokia.com
package v1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
)

var (
	// GroupVersion is group version used to register these objects
	GroupVersion = schema.GroupVersion{Group: "adcs.certmanager.csf.nokia.com", Version: "v1"}

	// SchemeBuilder is used to add go types to the GroupVersionKind scheme
	SchemeBuilder = runtime.SchemeBuilder{func(scheme *runtime.Scheme) error {
		scheme.AddKnownTypes(
			GroupVersion,
			&AdcsIssuer{}, &AdcsIssuerList{},
			&AdcsRequest{}, &AdcsRequestList{},
			&ClusterAdcsIssuer{}, &ClusterAdcsIssuerList{},
		)
		metav1.AddToGroupVersion(scheme, GroupVersion)
		return nil
	}}

	// AddToScheme adds the types in this group-version to the given scheme.
	AddToScheme = SchemeBuilder.AddToScheme
)
