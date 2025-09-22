package spectrocloud

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/spectrocloud/palette-sdk-go/api/models"
	"github.com/spectrocloud/palette-sdk-go/client"

	"github.com/stretchr/testify/assert"
)

func TestFlattenCloudConfigsValuesCustomCloud(t *testing.T) {
	// Test case 1: When config is nil
	result := flattenCloudConfigsValuesCustomCloud(nil)
	assert.Len(t, result, 0, "Expected empty slice when config is nil")

	// Test case 2: When config.Spec is nil
	config := &models.V1CustomCloudConfig{}
	result = flattenCloudConfigsValuesCustomCloud(config)
	assert.Len(t, result, 0, "Expected empty slice when config.Spec is nil")

	// Test case 3: When config.Spec.ClusterConfig is nil
	config.Spec = &models.V1CustomCloudConfigSpec{}
	result = flattenCloudConfigsValuesCustomCloud(config)
	assert.Len(t, result, 0, "Expected empty slice when config.Spec.ClusterConfig is nil")

	// Test case 4: When config.Spec.ClusterConfig.Values is not nil
	config.Spec.ClusterConfig = &models.V1CustomClusterConfig{
		Values: StringPtr("test-values"),
	}
	result = flattenCloudConfigsValuesCustomCloud(config)
	assert.Len(t, result, 1, "Expected one element in the slice")
	assert.Equal(t, "test-values", result[0].(map[string]interface{})["values"], "Values should match")
}

func TestToMachinePoolCustomCloud(t *testing.T) {
	// Test case 1: Valid machine pool configuration
	machinePool := map[string]interface{}{
		"node_pool_config":        "config123",
		"control_plane":           true,
		"control_plane_as_worker": true,
	}

	expected := &models.V1CustomMachinePoolConfigEntity{
		CloudConfig: &models.V1CustomMachinePoolCloudConfigEntity{
			Values: "config123",
		},
		PoolConfig: &models.V1CustomMachinePoolBaseConfigEntity{
			IsControlPlane:          true,
			UseControlPlaneAsWorker: true,
			// Set other fields as expected
		},
	}

	actual := toMachinePoolCustomCloud(machinePool)

	assert.Equal(t, expected, actual)
}

func TestToCustomClusterConfig(t *testing.T) {
	// Create a mock schema.ResourceData with relevant data for testing
	mockResourceData := resourceClusterCustomCloud().TestResourceData()
	mockResourceData.Set("name", "test-cluster")
	mockResourceData.Set("context", "project")
	mockResourceData.Set("tags", []string{"tf:test", "env:dev"})
	mockResourceData.Set("cloud", "nutanix")
	mockResourceData.Set("description", "test description")
	mockResourceData.Set("cloud_config_id", "config123")
	mockResourceData.Set("cluster_profile", []interface{}{
		map[string]interface{}{
			"id": "cluster-profile-id",
		},
	})
	mockResourceData.Set("cloud_config", []interface{}{
		map[string]interface{}{
			"values": "test-config",
		},
	})
	mockResourceData.Set("machine_pool", []interface{}{
		map[string]interface{}{
			"node_pool_config": "test-config-yaml",
		},
	})
	var location []interface{}
	location = append(location, map[string]interface{}{
		"country_code": "ind",
		"country_name": "india",
		"region_code":  "MZ",
		"region_name":  "mumbai",
		"latitude":     0.0,
		"longitude":    0.0,
	})
	mockResourceData.Set("location_config", location)

	expected := &models.V1CustomClusterConfigEntity{
		Location:                toClusterLocationConfigs(mockResourceData),
		MachineManagementConfig: toMachineManagementConfig(mockResourceData),
		Resources:               toClusterResourceConfig(mockResourceData),
	}

	actual := toCustomClusterConfig(mockResourceData)

	assert.Equal(t, expected, actual)
}

func TestToCustomCloudConfig(t *testing.T) {
	// Create mock schema.ResourceData with relevant data for testing
	mockResourceData := resourceClusterCustomCloud().TestResourceData()
	mockResourceData.Set("cloud_config", []interface{}{
		map[string]interface{}{
			"values": "mock values YAML string",
		},
	})

	expectedValues := "mock values YAML string"

	// Call the toCustomCloudConfig function with the mock schema.ResourceData
	customCloudConfig := toCustomCloudConfig(mockResourceData)

	// Assert that the returned customCloudConfig has the expected values
	assert.NotNil(t, customCloudConfig)
	assert.Equal(t, expectedValues, *customCloudConfig.Values)
}

func TestToCustomCloudCluster(t *testing.T) {
	// Mock schema.ResourceData
	mockResourceData := resourceClusterCustomCloud().TestResourceData()
	mockResourceData.Set("cloud_config", []interface{}{
		map[string]interface{}{
			"values": "test-values",
		},
	})
	mockResourceData.Set("machine_pool", []interface{}{
		map[string]interface{}{
			"control_plane":           true,
			"control_plane_as_worker": false,
			"node_pool_config":        "test-node-pool-config",
		},
	})
	mockResourceData.Set("context", "project")
	mockResourceData.Set("cloud_account_id", "test-cloud-account-id")

	// Mock client.V1Client
	mockClient := &client.V1Client{
		// Mock any required methods or behaviors
	}

	// Call the toCustomCloudCluster function with the mock objects
	cluster, err := toCustomCloudCluster(mockClient, mockResourceData)

	// Assertions
	assert.NoError(t, err) // Ensure no error occurred
	assert.NotNil(t, cluster)
	assert.Equal(t, StringPtr("test-cloud-account-id"), cluster.Spec.CloudAccountUID) // Verify CloudAccountUID
	assert.NotNil(t, cluster.Spec.CloudConfig)                                        // Verify CloudConfig
	assert.NotNil(t, cluster.Spec.ClusterConfig)                                      // Verify ClusterConfig
	assert.NotNil(t, cluster.Spec.Machinepoolconfig)                                  // Verify Machinepoolconfig
	assert.NotNil(t, cluster.Spec.Profiles)                                           // Verify Profiles
}

func boolPtr(b bool) *bool {
	return &b
}

func TestFlattenMachinePoolConfigsCustomCloud(t *testing.T) {
	// Define test cases
	tests := []struct {
		name         string
		input        []*models.V1CustomMachinePoolConfig
		expectedSize int
		expected     []interface{}
	}{
		{
			name:         "Empty machine pool",
			input:        []*models.V1CustomMachinePoolConfig{},
			expectedSize: 0,
			expected:     []interface{}{},
		},
		{
			name: "Single machine pool",
			input: []*models.V1CustomMachinePoolConfig{
				{
					UseControlPlaneAsWorker: true,
					IsControlPlane:          boolPtr(true),
					Values:                  "node-pool-values",
					Name:                    "pool-1",
					Size:                    int32(3),
				},
			},
			expectedSize: 1,
			expected: []interface{}{
				map[string]interface{}{
					"control_plane_as_worker": true,
					"control_plane":           boolPtr(true),
					"node_pool_config":        "node-pool-values",
					"name":                    "pool-1",
					"count":                   int32(3),
				},
			},
		},
		{
			name: "Multiple machine pools",
			input: []*models.V1CustomMachinePoolConfig{
				{
					UseControlPlaneAsWorker: true,
					IsControlPlane:          boolPtr(true),
					Values:                  "node-pool-1-values",
					Name:                    "pool-1",
					Size:                    int32(3),
				},
				{
					UseControlPlaneAsWorker: false,
					IsControlPlane:          boolPtr(false),
					Values:                  "node-pool-2-values",
					Name:                    "pool-2",
					Size:                    int32(5),
				},
			},
			expectedSize: 2,
			expected: []interface{}{
				map[string]interface{}{
					"control_plane_as_worker": true,
					"control_plane":           boolPtr(true),
					"node_pool_config":        "node-pool-1-values",
					"name":                    "pool-1",
					"count":                   int32(3),
				},
				map[string]interface{}{
					"control_plane_as_worker": false,
					"control_plane":           boolPtr(false),
					"node_pool_config":        "node-pool-2-values",
					"name":                    "pool-2",
					"count":                   int32(5),
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			output := flattenMachinePoolConfigsCustomCloud(tt.input)
			assert.Equal(t, tt.expectedSize, len(output))
			assert.Equal(t, tt.expected, output)
		})
	}
}

func TestMachinePoolOrderInsensitivity(t *testing.T) {
	// Test that individual machine pools produce consistent hashes
	// This is the core of how TypeSet prevents order-only diffs
	machinePool1 := map[string]interface{}{
		"name":                    "pool-1",
		"count":                   3,
		"control_plane":           false,
		"control_plane_as_worker": false,
		"node_pool_config":        "config-yaml-1",
	}

	machinePool2 := map[string]interface{}{
		"name":                    "pool-2",
		"count":                   5,
		"control_plane":           true,
		"control_plane_as_worker": false,
		"node_pool_config":        "config-yaml-2",
	}

	// Test that individual machine pools produce consistent hashes
	hash1a := resourceMachinePoolCustomCloudHash(machinePool1)
	hash1b := resourceMachinePoolCustomCloudHash(machinePool1)
	hash2a := resourceMachinePoolCustomCloudHash(machinePool2)
	hash2b := resourceMachinePoolCustomCloudHash(machinePool2)

	// Same machine pool should always produce same hash
	assert.Equal(t, hash1a, hash1b, "Same machine pool should produce consistent hash")
	assert.Equal(t, hash2a, hash2b, "Same machine pool should produce consistent hash")

	// Different machine pools should produce different hashes
	assert.NotEqual(t, hash1a, hash2a, "Different machine pools should produce different hashes")

	// Create two sets with same pools but different order using schema.NewSet
	machinePoolSchema := resourceClusterCustomCloud().Schema["machine_pool"]

	// First order: pool-1, pool-2
	set1 := schema.NewSet(machinePoolSchema.Set, []interface{}{machinePool1, machinePool2})

	// Second order: pool-2, pool-1 (reversed)
	set2 := schema.NewSet(machinePoolSchema.Set, []interface{}{machinePool2, machinePool1})

	// Both sets should be equal regardless of input order
	assert.True(t, set1.Equal(set2), "Sets with same elements in different order should be equal")
}

func TestMachinePoolHashConsistency(t *testing.T) {
	// Test that the same machine pool configuration always produces the same hash
	machinePool := map[string]interface{}{
		"name":                    "test-pool",
		"count":                   3,
		"control_plane":           false,
		"control_plane_as_worker": false,
		"node_pool_config":        "test-config-yaml",
		"taints": []interface{}{
			map[string]interface{}{
				"key":    "test-key",
				"value":  "test-value",
				"effect": "NoSchedule",
			},
		},
		"overrides": map[string]interface{}{
			"replicas": "5",
		},
	}

	hash1 := resourceMachinePoolCustomCloudHash(machinePool)
	hash2 := resourceMachinePoolCustomCloudHash(machinePool)

	assert.Equal(t, hash1, hash2, "Same machine pool configuration should always produce the same hash")
}

func TestMachinePoolHashDifferences(t *testing.T) {
	// Test that different machine pool configurations produce different hashes
	baseMachinePool := map[string]interface{}{
		"name":                    "test-pool",
		"count":                   3,
		"control_plane":           false,
		"control_plane_as_worker": false,
		"node_pool_config":        "test-config-yaml",
	}

	// Create variations
	tests := []struct {
		name   string
		modify func(map[string]interface{}) map[string]interface{}
	}{
		{
			name: "different_name",
			modify: func(mp map[string]interface{}) map[string]interface{} {
				result := make(map[string]interface{})
				for k, v := range mp {
					result[k] = v
				}
				result["name"] = "different-pool"
				return result
			},
		},
		{
			name: "different_count",
			modify: func(mp map[string]interface{}) map[string]interface{} {
				result := make(map[string]interface{})
				for k, v := range mp {
					result[k] = v
				}
				result["count"] = 5
				return result
			},
		},
		{
			name: "different_control_plane",
			modify: func(mp map[string]interface{}) map[string]interface{} {
				result := make(map[string]interface{})
				for k, v := range mp {
					result[k] = v
				}
				result["control_plane"] = true
				return result
			},
		},
		{
			name: "different_node_pool_config",
			modify: func(mp map[string]interface{}) map[string]interface{} {
				result := make(map[string]interface{})
				for k, v := range mp {
					result[k] = v
				}
				result["node_pool_config"] = "different-config-yaml"
				return result
			},
		},
		{
			name: "added_overrides",
			modify: func(mp map[string]interface{}) map[string]interface{} {
				result := make(map[string]interface{})
				for k, v := range mp {
					result[k] = v
				}
				result["overrides"] = map[string]interface{}{
					"replicas": "5",
				}
				return result
			},
		},
	}

	baseHash := resourceMachinePoolCustomCloudHash(baseMachinePool)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			modifiedPool := tt.modify(baseMachinePool)
			modifiedHash := resourceMachinePoolCustomCloudHash(modifiedPool)

			assert.NotEqual(t, baseHash, modifiedHash, "Different machine pool configurations should produce different hashes")
		})
	}
}

func TestMachinePoolSetBehaviorWithReordering(t *testing.T) {
	// Test that demonstrates the fix for order-only diffs
	// This simulates what happens when a user reorders machine pools in their config

	machinePool1 := map[string]interface{}{
		"name":                    "control-plane",
		"count":                   3,
		"control_plane":           true,
		"control_plane_as_worker": false,
		"node_pool_config":        "control-plane-config",
	}

	machinePool2 := map[string]interface{}{
		"name":                    "worker-pool-1",
		"count":                   5,
		"control_plane":           false,
		"control_plane_as_worker": false,
		"node_pool_config":        "worker-config-1",
	}

	machinePool3 := map[string]interface{}{
		"name":                    "worker-pool-2",
		"count":                   2,
		"control_plane":           false,
		"control_plane_as_worker": false,
		"node_pool_config":        "worker-config-2",
	}

	machinePoolSchema := resourceClusterCustomCloud().Schema["machine_pool"]

	// Simulate original order in state
	originalOrder := []interface{}{machinePool1, machinePool2, machinePool3}
	originalSet := schema.NewSet(machinePoolSchema.Set, originalOrder)

	// Simulate user reordering the same pools in config
	reorderedOrder := []interface{}{machinePool3, machinePool1, machinePool2}
	reorderedSet := schema.NewSet(machinePoolSchema.Set, reorderedOrder)

	// The sets should be equal (no diff should be detected)
	assert.True(t, originalSet.Equal(reorderedSet), "Sets with same machine pools in different order should be equal")

	// Verify all elements are present in both sets
	assert.Equal(t, len(originalSet.List()), len(reorderedSet.List()), "Both sets should have same number of elements")
	assert.Equal(t, 3, len(originalSet.List()), "Should have 3 machine pools")

	// Verify that individual machine pools can be found in both sets
	for _, pool := range originalOrder {
		assert.True(t, originalSet.Contains(pool), "Original set should contain pool")
		assert.True(t, reorderedSet.Contains(pool), "Reordered set should contain pool")
	}
}

func TestMachinePoolSetWithOverrides(t *testing.T) {
	// Test that machine pools with overrides work correctly with TypeSet
	machinePool := map[string]interface{}{
		"name":                    "test-pool",
		"count":                   3,
		"control_plane":           false,
		"control_plane_as_worker": false,
		"node_pool_config":        "base-config",
		"overrides": map[string]interface{}{
			"replicas":     "5",
			"instanceType": "large",
		},
	}

	// Create two identical pools (should have same hash)
	pool1 := make(map[string]interface{})
	pool2 := make(map[string]interface{})

	for k, v := range machinePool {
		pool1[k] = v
		pool2[k] = v
	}

	hash1 := resourceMachinePoolCustomCloudHash(pool1)
	hash2 := resourceMachinePoolCustomCloudHash(pool2)

	assert.Equal(t, hash1, hash2, "Identical machine pools with overrides should have same hash")

	// Modify overrides and verify hash changes
	pool2["overrides"] = map[string]interface{}{
		"replicas":     "7", // Different value
		"instanceType": "large",
	}

	hash3 := resourceMachinePoolCustomCloudHash(pool2)
	assert.NotEqual(t, hash1, hash3, "Machine pools with different overrides should have different hashes")
}

func TestMachinePoolToCustomCloudWithSet(t *testing.T) {
	// Test that toMachinePoolCustomCloud works correctly with data from TypeSet
	machinePool := map[string]interface{}{
		"name":                    "test-pool",
		"count":                   3,
		"control_plane":           false,
		"control_plane_as_worker": true,
		"node_pool_config":        "test-config-yaml",
		"taints": []interface{}{
			map[string]interface{}{
				"key":    "test-key",
				"value":  "test-value",
				"effect": "NoSchedule",
			},
		},
		"overrides": map[string]interface{}{
			"replicas": "5",
		},
	}

	result := toMachinePoolCustomCloud(machinePool)

	assert.NotNil(t, result)
	assert.NotNil(t, result.CloudConfig)
	assert.NotNil(t, result.PoolConfig)

	// Verify that the YAML config is processed correctly
	assert.Equal(t, "test-config-yaml", result.CloudConfig.Values)

	// Verify pool config
	assert.False(t, result.PoolConfig.IsControlPlane)
	assert.True(t, result.PoolConfig.UseControlPlaneAsWorker)

	// Verify taints are processed
	assert.NotNil(t, result.PoolConfig.Taints)
	assert.Len(t, result.PoolConfig.Taints, 1)
}
