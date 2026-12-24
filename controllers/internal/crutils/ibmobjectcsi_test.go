/*
Copyright 2024.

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

package crutils

import (
	"testing"

	objectdriverv1alpha1 "github.com/IBM/ibm-object-csi-driver-operator/api/v1alpha1"
	"github.com/stretchr/testify/assert"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func TestGetCSICleanupImage(t *testing.T) {
	testCases := []struct {
		name          string
		nodeSpec      objectdriverv1alpha1.IBMObjectCSINodeSpec
		expectedImage string
	}{
		{
			name: "Repository with tag",
			nodeSpec: objectdriverv1alpha1.IBMObjectCSINodeSpec{
				Repository: "icr.io/ibm/ibm-object-csi-driver",
				Tag:        "v1.0.33",
			},
			expectedImage: "icr.io/ibm/ibm-object-csi-driver-cleanup:v1.0.33",
		},
		{
			name: "Repository without tag",
			nodeSpec: objectdriverv1alpha1.IBMObjectCSINodeSpec{
				Repository: "icr.io/ibm/ibm-object-csi-driver",
				Tag:        "",
			},
			expectedImage: "icr.io/ibm/ibm-object-csi-driver-cleanup",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			cr := New(&objectdriverv1alpha1.IBMObjectCSI{
				ObjectMeta: metav1.ObjectMeta{Name: "test-cr"},
				Spec: objectdriverv1alpha1.IBMObjectCSISpec{
					Node: tc.nodeSpec,
				},
			})
			assert.Equal(t, tc.expectedImage, cr.GetCSICleanupImage())
		})
	}
}

func TestGetPauseImage(t *testing.T) {
	testCases := []struct {
		name          string
		sidecars      []objectdriverv1alpha1.CSISidecar
		expectedImage string
	}{
		{
			name: "Pause image specified in sidecars with tag",
			sidecars: []objectdriverv1alpha1.CSISidecar{
				{
					Name:       "pause",
					Repository: "custom-registry.io/pause",
					Tag:        "3.10.2",
				},
			},
			expectedImage: "custom-registry.io/pause:3.10.2",
		},
		{
			name: "Pause image specified in sidecars without tag",
			sidecars: []objectdriverv1alpha1.CSISidecar{
				{
					Name:       "pause",
					Repository: "custom-registry.io/pause",
					Tag:        "",
				},
			},
			expectedImage: "custom-registry.io/pause",
		},
		{
			name: "Pause image not in sidecars - fallback to default",
			sidecars: []objectdriverv1alpha1.CSISidecar{
				{
					Name:       "csi-provisioner",
					Repository: "registry.k8s.io/sig-storage/csi-provisioner",
					Tag:        "v6.2.0",
				},
			},
			expectedImage: "registry.k8s.io/pause:3.10",
		},
		{
			name:          "No sidecars specified - fallback to default",
			sidecars:      nil,
			expectedImage: "registry.k8s.io/pause:3.10",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			cr := New(&objectdriverv1alpha1.IBMObjectCSI{
				ObjectMeta: metav1.ObjectMeta{Name: "test-cr"},
				Spec: objectdriverv1alpha1.IBMObjectCSISpec{
					Sidecars: tc.sidecars,
				},
			})
			assert.Equal(t, tc.expectedImage, cr.GetPauseImage())
		})
	}
}
