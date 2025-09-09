/*
Copyright 2021 The Kubernetes Authors.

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
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	kubevirtv1 "kubevirt.io/api/core/v1"
	clusterv1 "sigs.k8s.io/cluster-api/api/v1beta1"
	"sigs.k8s.io/cluster-api/errors"
)

const (
	// MachineFinalizer allows ReconcileKubevirtMachine to clean up resources associated with machine before
	// removing it from the apiserver.
	MachineFinalizer = "kubevirtmachine.infrastructure.cluster.x-k8s.io"

	// StableIndexAnnotation is used to track the assigned stable index for a machine
	StableIndexAnnotation = "infrastructure.cluster.x-k8s.io/stable-index"

	// IndexStateAnnotation tracks the state of index assignment
	IndexStateAnnotation = "infrastructure.cluster.x-k8s.io/index-state"

	// PVCOwnerAnnotation is used to track which machine owns a PVC
	PVCOwnerAnnotation = "infrastructure.cluster.x-k8s.io/pvc-owner"
)

// IndexState defines the possible states of index assignment
type IndexState string

const (
	// IndexStateReserved means the index has been reserved but not yet assigned
	IndexStateReserved IndexState = "reserved"
	// IndexStateAssigned means the index has been successfully assigned to the machine
	IndexStateAssigned IndexState = "assigned"
	// IndexStateReleasing means the machine is being deleted and releasing its index
	IndexStateReleasing IndexState = "releasing"
)

// VirtualMachineTemplateSpec defines the desired state of the kubevirt VM.
type VirtualMachineTemplateSpec struct {
	// +kubebuilder:pruning:PreserveUnknownFields
	// +nullable
	ObjectMeta metav1.ObjectMeta `json:"metadata,omitempty"`
	// VirtualMachineSpec contains the VirtualMachine specification.
	Spec kubevirtv1.VirtualMachineSpec `json:"spec,omitempty" valid:"required"`
}

// VolumeRetainPolicy defines the policy for retaining PVCs
type VolumeRetainPolicy string

const (
	// RetainPolicyDelete means PVCs will be deleted when the machine is deleted
	RetainPolicyDelete VolumeRetainPolicy = "Delete"
	// RetainPolicyRetain means PVCs will be retained when the machine is deleted, surviving upgrades
	RetainPolicyRetain VolumeRetainPolicy = "Retain"
)

// VolumeType defines the type of volume for device attachment
type VolumeType string

const (
	// VolumeTypeBlock indicates a block storage volume (traditional disk)
	VolumeTypeBlock VolumeType = "block"
	// VolumeTypeFilesystem indicates a VirtioFS filesystem volume
	VolumeTypeFilesystem VolumeType = "filesystem"
)

// IndexStrategy defines how stable indices are assigned to machines
type IndexStrategy string

const (
	// IndexStrategyMachineDeployment assigns indices based on position within MachineDeployment
	IndexStrategyMachineDeployment IndexStrategy = "machinedeployment"
	// IndexStrategyControlPlane assigns indices based on position within KubeadmControlPlane
	IndexStrategyControlPlane IndexStrategy = "controlplane"
	// IndexStrategyManual allows manual index specification
	IndexStrategyManual IndexStrategy = "manual"
)

// VolumeClaimTemplate defines a template for creating PersistentVolumeClaims
type VolumeClaimTemplate struct {
	// Standard object metadata
	// +optional
	metav1.ObjectMeta `json:"metadata,omitempty"`

	// Spec defines the desired characteristics of a volume requested by a machine
	Spec corev1.PersistentVolumeClaimSpec `json:"spec"`

	// NamingPattern defines the pattern for generating PVC names
	// Supports placeholders: {cluster}, {role}, {volume}, {index}
	// Example: "cluster-{role}-{volume}-{index}" -> "prod-worker-data-0"
	// +optional
	NamingPattern string `json:"namingPattern,omitempty"`

	// RetainPolicy defines whether the PVC should be retained across machine replacements
	// +kubebuilder:default=Delete
	// +kubebuilder:validation:Enum=Delete;Retain
	// +optional
	RetainPolicy VolumeRetainPolicy `json:"retainPolicy,omitempty"`

	// Type defines the volume type for device attachment
	// +kubebuilder:default=block
	// +kubebuilder:validation:Enum=block;filesystem
	// +optional
	Type VolumeType `json:"type,omitempty"`

	// MountPoint defines the mount point for VirtioFS filesystems
	// Only used when Type is "filesystem", ignored for "block" volumes
	// +optional
	MountPoint string `json:"mountPoint,omitempty"`
}

// PersistentNamingConfig defines configuration for stable PVC naming
type PersistentNamingConfig struct {
	// UseStableIndices enables StatefulSet-like stable indexing for PVC names
	// +kubebuilder:default=false
	// +optional
	UseStableIndices bool `json:"useStableIndices,omitempty"`

	// IndexStrategy defines how indices are assigned to machines
	// +kubebuilder:default=machinedeployment
	// +kubebuilder:validation:Enum=machinedeployment;controlplane;manual
	// +optional
	IndexStrategy IndexStrategy `json:"indexStrategy,omitempty"`

	// ManualIndex allows manual specification of machine index when IndexStrategy is "manual"
	// +optional
	ManualIndex *int `json:"manualIndex,omitempty"`
}

// KubevirtMachineSpec defines the desired state of KubevirtMachine.
type KubevirtMachineSpec struct {
	VirtualMachineTemplate VirtualMachineTemplateSpec `json:"virtualMachineTemplate,omitempty"`

	// VolumeClaimTemplates is a list of templates for creating PersistentVolumeClaims
	// These volumes will be attached to the VM and can survive machine replacements
	// when RetainPolicy is set to "Retain"
	// +optional
	VolumeClaimTemplates []VolumeClaimTemplate `json:"volumeClaimTemplates,omitempty"`

	// PersistentNaming defines configuration for stable PVC naming across machine replacements
	// +optional
	PersistentNaming *PersistentNamingConfig `json:"persistentNaming,omitempty"`

	// ProviderID TBD what to use for Kubevirt
	// +optional
	ProviderID *string `json:"providerID,omitempty"`

	// BootstrapCheckSpec defines how the CAPK controller is checking CAPI Sentinel file inside the VM.
	// +optional
	BootstrapCheckSpec VirtualMachineBootstrapCheckSpec `json:"virtualMachineBootstrapCheck,omitempty"`

	// InfraClusterSecretRef is a reference to a secret with a kubeconfig for external cluster used for infra.
	// When nil, this defaults to the value present in the KubevirtCluster object's spec associated with this machine.
	// +optional
	InfraClusterSecretRef *corev1.ObjectReference `json:"infraClusterSecretRef,omitempty"`
}

// VirtualMachineBootstrapCheckSpec defines how the controller will remotely check CAPI Sentinel file content.
type VirtualMachineBootstrapCheckSpec struct {
	// CheckStrategy describes how CAPK controller will validate a successful CAPI bootstrap.
	// Following specified method, CAPK will try to retrieve the state of the CAPI Sentinel file from the VM.
	// Possible values are: "none" or "ssh" (default is "ssh") and this value is validated by apiserver.
	// +optional
	// +kubebuilder:validation:Enum=none;ssh
	// +kubebuilder:default:=ssh
	CheckStrategy string `json:"checkStrategy,omitempty"`
}

// KubevirtMachineStatus defines the observed state of KubevirtMachine.
type KubevirtMachineStatus struct {
	// Ready denotes that the machine is ready
	// +kubebuilder:default=false
	Ready bool `json:"ready"`

	// LoadBalancerConfigured denotes that the machine has been
	// added to the load balancer
	// +optional
	LoadBalancerConfigured bool `json:"loadBalancerConfigured,omitempty"`

	// Addresses contains the associated addresses for the machine.
	// +optional
	Addresses []clusterv1.MachineAddress `json:"addresses,omitempty"`

	// Conditions defines current service state of the KubevirtMachine.
	// +optional
	Conditions clusterv1.Conditions `json:"conditions,omitempty"`

	// NodeUpdated denotes that the ProviderID is updated on Node of this KubevirtMachine
	// +optional
	NodeUpdated bool `json:"nodeupdated"`

	// FailureReason will be set in the event that there is a terminal problem
	// reconciling the Machine and will contain a succinct value suitable
	// for machine interpretation.
	//
	// This field should not be set for transitive errors that a controller
	// faces that are expected to be fixed automatically over
	// time (like service outages), but instead indicate that something is
	// fundamentally wrong with the Machine's spec or the configuration of
	// the controller, and that manual intervention is required. Examples
	// of terminal errors would be invalid combinations of settings in the
	// spec, values that are unsupported by the controller, or the
	// responsible controller itself being critically misconfigured.
	//
	// Any transient errors that occur during the reconciliation of Machines
	// can be added as events to the Machine object and/or logged in the
	// controller's output.
	// +optional
	FailureReason *errors.MachineStatusError `json:"failureReason,omitempty"`

	// FailureMessage will be set in the event that there is a terminal problem
	// reconciling the Machine and will contain a more verbose string suitable
	// for logging and human consumption.
	//
	// This field should not be set for transitive errors that a controller
	// faces that are expected to be fixed automatically over
	// time (like service outages), but instead indicate that something is
	// fundamentally wrong with the Machine's spec or the configuration of
	// the controller, and that manual intervention is required. Examples
	// of terminal errors would be invalid combinations of settings in the
	// spec, values that are unsupported by the controller, or the
	// responsible controller itself being critically misconfigured.
	//
	// Any transient errors that occur during the reconciliation of Machines
	// can be added as events to the Machine object and/or logged in the
	// controller's output.
	// +optional
	FailureMessage *string `json:"failureMessage,omitempty"`
}

// +kubebuilder:resource:path=kubevirtmachines,scope=Namespaced,categories=cluster-api
// +kubebuilder:object:root=true
// +kubebuilder:storageversion
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="Age",type="date",JSONPath=".metadata.creationTimestamp"
// +kubebuilder:printcolumn:name="Ready",type="boolean",JSONPath=".status.ready",description="Is machine ready"

// KubevirtMachine is the Schema for the kubevirtmachines API.
type KubevirtMachine struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   KubevirtMachineSpec   `json:"spec,omitempty"`
	Status KubevirtMachineStatus `json:"status,omitempty"`
}

func (c *KubevirtMachine) GetConditions() clusterv1.Conditions {
	return c.Status.Conditions
}

func (c *KubevirtMachine) SetConditions(conditions clusterv1.Conditions) {
	c.Status.Conditions = conditions
}

// +kubebuilder:object:root=true

// KubevirtMachineList contains a list of KubevirtMachine.
type KubevirtMachineList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []KubevirtMachine `json:"items"`
}

func init() {
	SchemeBuilder.Register(&KubevirtMachine{}, &KubevirtMachineList{})
}
