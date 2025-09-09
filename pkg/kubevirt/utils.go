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

package kubevirt

import (
	"fmt"
	"strconv"
	"strings"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	kubevirtv1 "kubevirt.io/api/core/v1"
	"sigs.k8s.io/cluster-api/util"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/kind/pkg/cluster/constants"

	infrav1 "sigs.k8s.io/cluster-api-provider-kubevirt/api/v1alpha1"
	"sigs.k8s.io/cluster-api-provider-kubevirt/pkg/context"
)

type CommandExecutor interface {
	ExecuteCommand(command string) (string, error)
}

// prefixDataVolumeTemplates adds a prefix to all DataVolumeTemplates and
// their corresponding disks/volume references within the vm. Appending a
// unique prefix allows each DataVolume to be unique per vm in a capi
// machine deployment or machine set
func prefixDataVolumeTemplates(vm *kubevirtv1.VirtualMachine, prefix string) *kubevirtv1.VirtualMachine {
	if len(vm.Spec.DataVolumeTemplates) == 0 {
		return vm
	}

	dvNameMap := map[string]string{}
	for i := range vm.Spec.DataVolumeTemplates {

		prefixedName := fmt.Sprintf("%s-%s", prefix, vm.Spec.DataVolumeTemplates[i].Name)
		dvNameMap[vm.Spec.DataVolumeTemplates[i].Name] = prefixedName

		vm.Spec.DataVolumeTemplates[i].Name = prefixedName
	}

	for i, volume := range vm.Spec.Template.Spec.Volumes {
		if volume.VolumeSource.PersistentVolumeClaim != nil {
			prefixedName, ok := dvNameMap[volume.VolumeSource.PersistentVolumeClaim.ClaimName]
			if ok {
				vm.Spec.Template.Spec.Volumes[i].PersistentVolumeClaim.ClaimName = prefixedName
			}
		} else if volume.VolumeSource.DataVolume != nil {
			prefixedName, ok := dvNameMap[volume.VolumeSource.DataVolume.Name]
			if ok {
				vm.Spec.Template.Spec.Volumes[i].DataVolume.Name = prefixedName
			}
		}
	}

	return vm
}

// newVirtualMachineFromKubevirtMachine creates VirtualMachine instance.
func newVirtualMachineFromKubevirtMachine(ctx *context.MachineContext, namespace string) *kubevirtv1.VirtualMachine {
	vmiTemplate := buildVirtualMachineInstanceTemplate(ctx)

	virtualMachine := &kubevirtv1.VirtualMachine{
		Spec: *ctx.KubevirtMachine.Spec.VirtualMachineTemplate.Spec.DeepCopy(),
	}

	virtualMachine.Spec.Template = vmiTemplate

	virtualMachine.APIVersion = "kubevirt.io/v1"
	virtualMachine.Kind = "VirtualMachine"

	virtualMachine.ObjectMeta = metav1.ObjectMeta{
		Name:      ctx.KubevirtMachine.Name,
		Namespace: namespace,
		Labels:    map[string]string{},
	}

	if ctx.KubevirtMachine.Spec.VirtualMachineTemplate.ObjectMeta.Labels != nil {
		virtualMachine.ObjectMeta.Labels = mapCopy(ctx.KubevirtMachine.Spec.VirtualMachineTemplate.ObjectMeta.Labels)
	}

	if ctx.KubevirtMachine.Spec.VirtualMachineTemplate.ObjectMeta.Annotations != nil {
		virtualMachine.ObjectMeta.Annotations = mapCopy(ctx.KubevirtMachine.Spec.VirtualMachineTemplate.ObjectMeta.Annotations)
	}

	virtualMachine.ObjectMeta.Labels["kubevirt.io/vm"] = ctx.KubevirtMachine.Name
	virtualMachine.ObjectMeta.Labels["name"] = ctx.KubevirtMachine.Name
	virtualMachine.ObjectMeta.Labels["cluster.x-k8s.io/role"] = nodeRole(ctx)
	virtualMachine.ObjectMeta.Labels["cluster.x-k8s.io/cluster-name"] = ctx.Cluster.Name

	// make each datavolume unique by appending machine name as a prefix
	virtualMachine = prefixDataVolumeTemplates(virtualMachine, ctx.KubevirtMachine.Name)

	return virtualMachine
}

func mapCopy(src map[string]string) map[string]string {
	dst := map[string]string{}
	for k, v := range src {
		dst[k] = v

	}
	return dst
}

// buildVirtualMachineInstanceTemplate creates VirtualMachineInstanceTemplateSpec.
func buildVirtualMachineInstanceTemplate(ctx *context.MachineContext) *kubevirtv1.VirtualMachineInstanceTemplateSpec {
	template := &kubevirtv1.VirtualMachineInstanceTemplateSpec{
		ObjectMeta: metav1.ObjectMeta{
			Labels:      map[string]string{},
			Annotations: map[string]string{},
		},
	}

	if ctx.KubevirtMachine.Spec.VirtualMachineTemplate.Spec.Template.ObjectMeta.Labels != nil {
		template.ObjectMeta.Labels = mapCopy(ctx.KubevirtMachine.Spec.VirtualMachineTemplate.Spec.Template.ObjectMeta.Labels)
	}

	if ctx.KubevirtMachine.Spec.VirtualMachineTemplate.Spec.Template.ObjectMeta.Annotations != nil {
		template.ObjectMeta.Annotations = mapCopy(ctx.KubevirtMachine.Spec.VirtualMachineTemplate.Spec.Template.ObjectMeta.Annotations)
	}

	template.ObjectMeta.Labels["kubevirt.io/vm"] = ctx.KubevirtMachine.Name
	template.ObjectMeta.Labels["name"] = ctx.KubevirtMachine.Name
	template.ObjectMeta.Labels["cluster.x-k8s.io/role"] = nodeRole(ctx)
	template.ObjectMeta.Labels["cluster.x-k8s.io/cluster-name"] = ctx.Cluster.Name

	template.Spec = *ctx.KubevirtMachine.Spec.VirtualMachineTemplate.Spec.Template.Spec.DeepCopy()

	cloudInitVolumeName := "cloudinitvolume"
	cloudInitVolume := kubevirtv1.Volume{
		Name: cloudInitVolumeName,
		VolumeSource: kubevirtv1.VolumeSource{
			CloudInitConfigDrive: &kubevirtv1.CloudInitConfigDriveSource{
				UserDataSecretRef: &corev1.LocalObjectReference{
					Name: *ctx.Machine.Spec.Bootstrap.DataSecretName + "-userdata",
				},
			},
		},
	}
	template.Spec.Volumes = append(template.Spec.Volumes, cloudInitVolume)

	cloudInitDisk := kubevirtv1.Disk{
		Name: cloudInitVolumeName,
		DiskDevice: kubevirtv1.DiskDevice{
			Disk: &kubevirtv1.DiskTarget{
				Bus: "virtio",
			},
		},
	}
	template.Spec.Domain.Devices.Disks = append(template.Spec.Domain.Devices.Disks, cloudInitDisk)

	return template
}

// nodeRole returns the role of this node ("control-plane" or "worker").
func nodeRole(ctx *context.MachineContext) string {
	if util.IsControlPlaneMachine(ctx.Machine) {
		return constants.ControlPlaneNodeRoleValue
	}
	return constants.WorkerNodeRoleValue
}

// createPersistentVolumeClaims creates PVCs from volumeClaimTemplates with stable naming
func createPersistentVolumeClaims(ctx *context.MachineContext, client client.Client, namespace string) ([]*corev1.PersistentVolumeClaim, error) {
	if len(ctx.KubevirtMachine.Spec.VolumeClaimTemplates) == 0 {
		return nil, nil
	}

	// Check if stable indexing is enabled
	useStableIndices := ctx.KubevirtMachine.Spec.PersistentNaming != nil && ctx.KubevirtMachine.Spec.PersistentNaming.UseStableIndices
	var stableIndex int
	var err error

	if useStableIndices {
		// Get the stable index from annotations
		indexStr, exists := ctx.KubevirtMachine.Annotations[infrav1.StableIndexAnnotation]
		if !exists {
			return nil, fmt.Errorf("stable index not assigned but required for volumeClaimTemplates")
		}
		stableIndex, err = strconv.Atoi(indexStr)
		if err != nil {
			return nil, fmt.Errorf("invalid stable index format: %v", err)
		}
	}

	var pvcs []*corev1.PersistentVolumeClaim
	for i, template := range ctx.KubevirtMachine.Spec.VolumeClaimTemplates {
		pvc := &corev1.PersistentVolumeClaim{
			ObjectMeta: metav1.ObjectMeta{
				Namespace: namespace,
				Labels:    make(map[string]string),
				Annotations: make(map[string]string),
			},
			Spec: *template.Spec.DeepCopy(),
		}

		// Copy metadata from template
		if template.Labels != nil {
			for k, v := range template.Labels {
				pvc.ObjectMeta.Labels[k] = v
			}
		}
		if template.Annotations != nil {
			for k, v := range template.Annotations {
				pvc.ObjectMeta.Annotations[k] = v
			}
		}

		// Generate PVC name using naming pattern or default
		pvcName := generatePVCName(ctx, template, i, stableIndex, useStableIndices)
		pvc.ObjectMeta.Name = pvcName

		// Add standard labels
		pvc.ObjectMeta.Labels["cluster.x-k8s.io/cluster-name"] = ctx.Cluster.Name
		pvc.ObjectMeta.Labels["cluster.x-k8s.io/role"] = nodeRole(ctx)
		pvc.ObjectMeta.Labels["infrastructure.cluster.x-k8s.io/machine-name"] = ctx.KubevirtMachine.Name

		// Add ownership annotation for retention policy tracking
		pvc.ObjectMeta.Annotations[infrav1.PVCOwnerAnnotation] = ctx.KubevirtMachine.Name
		pvc.ObjectMeta.Annotations["infrastructure.cluster.x-k8s.io/retain-policy"] = string(template.RetainPolicy)

		pvcs = append(pvcs, pvc)
	}

	return pvcs, nil
}

// generatePVCName generates PVC name using naming pattern or default
func generatePVCName(ctx *context.MachineContext, template infrav1.VolumeClaimTemplate, index int, stableIndex int, useStableIndices bool) string {
	// Use custom naming pattern if provided
	if template.NamingPattern != "" {
		name := template.NamingPattern
		name = strings.ReplaceAll(name, "{cluster}", ctx.Cluster.Name)
		name = strings.ReplaceAll(name, "{role}", nodeRole(ctx))
		name = strings.ReplaceAll(name, "{volume}", fmt.Sprintf("vol%d", index))
		if useStableIndices {
			name = strings.ReplaceAll(name, "{index}", strconv.Itoa(stableIndex))
		} else {
			name = strings.ReplaceAll(name, "{index}", ctx.KubevirtMachine.Name)
		}
		return name
	}

	// Default naming pattern
	if useStableIndices {
		return fmt.Sprintf("%s-%s-vol%d-%d", ctx.Cluster.Name, nodeRole(ctx), index, stableIndex)
	}
	return fmt.Sprintf("%s-%s-vol%d", ctx.KubevirtMachine.Name, nodeRole(ctx), index)
}

// attachPersistentVolumeClaims attaches existing PVCs to VirtualMachine template
// Supports both block storage (disks) and VirtioFS (filesystems)
func attachPersistentVolumeClaims(vm *kubevirtv1.VirtualMachine, pvcs []*corev1.PersistentVolumeClaim, templates []infrav1.VolumeClaimTemplate) {
	if len(pvcs) == 0 {
		return
	}

	// Add volumes to VM template
	for i, pvc := range pvcs {
		volumeName := fmt.Sprintf("pvc-volume-%d", i)
		
		// Add volume to VM template
		volume := kubevirtv1.Volume{
			Name: volumeName,
			VolumeSource: kubevirtv1.VolumeSource{
				PersistentVolumeClaim: &kubevirtv1.PersistentVolumeClaimVolumeSource{
					PersistentVolumeClaimVolumeSource: corev1.PersistentVolumeClaimVolumeSource{
						ClaimName: pvc.Name,
					},
				},
			},
		}
		vm.Spec.Template.Spec.Volumes = append(vm.Spec.Template.Spec.Volumes, volume)

		// Determine volume type from template (default to block for backward compatibility)
		volumeType := infrav1.VolumeTypeBlock
		if i < len(templates) && templates[i].Type != "" {
			volumeType = templates[i].Type
		}

		// Add device based on volume type
		switch volumeType {
		case infrav1.VolumeTypeFilesystem:
			// Add VirtioFS filesystem device
			filesystemName := fmt.Sprintf("pvc-fs-%d", i)
			filesystem := kubevirtv1.Filesystem{
				Name:     filesystemName,
				Virtiofs: &kubevirtv1.VirtiofsVolumeSource{},
			}
			vm.Spec.Template.Spec.Domain.Devices.Filesystems = append(vm.Spec.Template.Spec.Domain.Devices.Filesystems, filesystem)

		case infrav1.VolumeTypeBlock:
			fallthrough
		default:
			// Add traditional block disk device
			disk := kubevirtv1.Disk{
				Name: volumeName,
				DiskDevice: kubevirtv1.DiskDevice{
					Disk: &kubevirtv1.DiskTarget{
						Bus: "virtio",
					},
				},
			}
			vm.Spec.Template.Spec.Domain.Devices.Disks = append(vm.Spec.Template.Spec.Domain.Devices.Disks, disk)
		}
	}
}
