package test

import (
	"testing"

	"github.com/gruntwork-io/terratest/modules/terraform"
	"github.com/stretchr/testify/assert"
)

// TestAzureResourceGroup tests that the Azure resource group is created with the specified name and location
func TestAzureResourceGroup(t *testing.T) {
	t.Parallel()

	terraformOptions := terraform.WithDefaultRetryableErrors(t, &terraform.Options{
		TerraformDir: "../",
		Vars: map[string]interface{}{
			"vm_name":        "test-vm-1",
			"admin_username": "testadmin",
			"admin_password": "TestPassword123!",
		},
		PlanFilePath: "./test.tfplan",
	})

	// Generate Terraform plan
	planStruct := terraform.InitAndPlanAndShowWithStruct(t, terraformOptions)

	// Verify resource group
	resourceGroup := planStruct.ResourcePlannedValuesMap["azurerm_resource_group.terraform-rg-1"]
	assert.NotNil(t, resourceGroup, "Resource group should be planned")
	
	rgAttributes := resourceGroup.AttributeValues
	assert.Equal(t, "terraform-rg-1", rgAttributes["name"], "Resource group name should match")
	assert.Equal(t, "Central India", rgAttributes["location"], "Resource group location should match")
	
	// Verify tags
	tags := rgAttributes["tags"].(map[string]interface{})
	assert.Equal(t, "currentuser", tags["owner"], "Owner tag should match")
	assert.Equal(t, "dev", tags["environment"], "Environment tag should match")
}

// TestAzureStorageAccount tests that the Azure storage account is created with correct properties
func TestAzureStorageAccount(t *testing.T) {
	t.Parallel()

	terraformOptions := terraform.WithDefaultRetryableErrors(t, &terraform.Options{
		TerraformDir: "../",
		Vars: map[string]interface{}{
			"vm_name":        "test-vm-1",
			"admin_username": "testadmin",
			"admin_password": "TestPassword123!",
		},
		PlanFilePath: "./test.tfplan",
	})

	// Generate Terraform plan
	planStruct := terraform.InitAndPlanAndShowWithStruct(t, terraformOptions)

	// Verify storage account
	storageAccount := planStruct.ResourcePlannedValuesMap["azurerm_storage_account.storage-account-1"]
	assert.NotNil(t, storageAccount, "Storage account should be planned")
	
	saAttributes := storageAccount.AttributeValues
	assert.Equal(t, "storageaccount1134256789", saAttributes["name"], "Storage account name should match")
	assert.Equal(t, "terraform-rg-1", saAttributes["resource_group_name"], "Storage account should be linked to correct resource group")
	assert.Equal(t, "Standard", saAttributes["account_tier"], "Storage account tier should be Standard")
	assert.Equal(t, "LRS", saAttributes["account_replication_type"], "Storage account replication type should be LRS")
	
	// Verify location is inherited from resource group
	resourceGroup := planStruct.ResourcePlannedValuesMap["azurerm_resource_group.terraform-rg-1"]
	rgLocation := resourceGroup.AttributeValues["location"]
	assert.Equal(t, rgLocation, saAttributes["location"], "Storage account location should match resource group location")
}

// TestAzureStorageContainersWithForEach tests that multiple storage containers are created using for_each
func TestAzureStorageContainersWithForEach(t *testing.T) {
	t.Parallel()

	terraformOptions := terraform.WithDefaultRetryableErrors(t, &terraform.Options{
		TerraformDir: "../",
		Vars: map[string]interface{}{
			"vm_name":        "test-vm-1",
			"admin_username": "testadmin",
			"admin_password": "TestPassword123!",
		},
		PlanFilePath: "./test.tfplan",
	})

	// Generate Terraform plan
	planStruct := terraform.InitAndPlanAndShowWithStruct(t, terraformOptions)

	// Expected container names
	expectedContainers := []string{"container-1", "container-2", "container-3"}
	
	// Verify each container
	for _, containerName := range expectedContainers {
		resourceKey := "azurerm_storage_container.storage-container[\"" + containerName + "\"]"
		container := planStruct.ResourcePlannedValuesMap[resourceKey]
		
		assert.NotNil(t, container, "Container %s should be planned", containerName)
		
		containerAttributes := container.AttributeValues
		assert.Equal(t, containerName, containerAttributes["name"], "Container name should match")
		assert.Equal(t, "container", containerAttributes["container_access_type"], "Container access type should be 'container'")
		
		// Verify storage account ID reference exists
		assert.NotNil(t, containerAttributes["storage_account_id"], "Container should have storage_account_id")
	}
}

// TestAzureVirtualNetworkAndSubnet tests that virtual network and subnet are created correctly
func TestAzureVirtualNetworkAndSubnet(t *testing.T) {
	t.Parallel()

	terraformOptions := terraform.WithDefaultRetryableErrors(t, &terraform.Options{
		TerraformDir: "../",
		Vars: map[string]interface{}{
			"vm_name":        "test-vm-1",
			"admin_username": "testadmin",
			"admin_password": "TestPassword123!",
		},
		PlanFilePath: "./test.tfplan",
	})

	// Generate Terraform plan
	planStruct := terraform.InitAndPlanAndShowWithStruct(t, terraformOptions)

	// Verify virtual network
	vnet := planStruct.ResourcePlannedValuesMap["azurerm_virtual_network.virtual-network-1"]
	assert.NotNil(t, vnet, "Virtual network should be planned")
	
	vnetAttributes := vnet.AttributeValues
	assert.Equal(t, "virtual-network-1", vnetAttributes["name"], "Virtual network name should match")
	assert.Equal(t, "terraform-rg-1", vnetAttributes["resource_group_name"], "Virtual network should be linked to correct resource group")
	assert.Contains(t, vnetAttributes["address_space"].([]interface{}), "10.0.0.0/16", "Virtual network should have correct address space")
	
	// Verify subnet
	subnet := planStruct.ResourcePlannedValuesMap["azurerm_subnet.subnet-1"]
	assert.NotNil(t, subnet, "Subnet should be planned")
	
	subnetAttributes := subnet.AttributeValues
	assert.Equal(t, "internal", subnetAttributes["name"], "Subnet name should match")
	assert.Equal(t, "terraform-rg-1", subnetAttributes["resource_group_name"], "Subnet should be linked to correct resource group")
	assert.Equal(t, "virtual-network-1", subnetAttributes["virtual_network_name"], "Subnet should be linked to correct virtual network")
	assert.Contains(t, subnetAttributes["address_prefixes"].([]interface{}), "10.0.2.0/24", "Subnet should have correct address prefix")
}

// TestAzureNetworkInterfaceAndVirtualMachine tests that NIC and VM are created and correctly linked
func TestAzureNetworkInterfaceAndVirtualMachine(t *testing.T) {
	t.Parallel()

	terraformOptions := terraform.WithDefaultRetryableErrors(t, &terraform.Options{
		TerraformDir: "../",
		Vars: map[string]interface{}{
			"vm_name":        "test-vm-1",
			"admin_username": "testadmin",
			"admin_password": "TestPassword123!",
		},
		PlanFilePath: "./test.tfplan",
	})

	// Generate Terraform plan
	planStruct := terraform.InitAndPlanAndShowWithStruct(t, terraformOptions)

	// Verify network interface
	nic := planStruct.ResourcePlannedValuesMap["azurerm_network_interface.network-interface-1"]
	assert.NotNil(t, nic, "Network interface should be planned")
	
	nicAttributes := nic.AttributeValues
	assert.Equal(t, "nic-1", nicAttributes["name"], "Network interface name should match")
	assert.Equal(t, "terraform-rg-1", nicAttributes["resource_group_name"], "Network interface should be linked to correct resource group")
	
	// Verify IP configuration
	ipConfigs := nicAttributes["ip_configuration"].([]interface{})
	assert.Len(t, ipConfigs, 1, "Network interface should have one IP configuration")
	ipConfig := ipConfigs[0].(map[string]interface{})
	assert.Equal(t, "internal", ipConfig["name"], "IP configuration name should match")
	assert.Equal(t, "Dynamic", ipConfig["private_ip_address_allocation"], "IP allocation should be Dynamic")
	
	// Verify virtual machine
	vm := planStruct.ResourcePlannedValuesMap["azurerm_linux_virtual_machine.virtual-machine-1"]
	assert.NotNil(t, vm, "Virtual machine should be planned")
	
	vmAttributes := vm.AttributeValues
	assert.Equal(t, "test-vm-1", vmAttributes["name"], "VM name should match the variable")
	assert.Equal(t, "terraform-rg-1", vmAttributes["resource_group_name"], "VM should be linked to correct resource group")
	assert.Equal(t, "Standard_F2", vmAttributes["size"], "VM size should match")
	
	// Verify network interface is linked to VM
	nicIds := vmAttributes["network_interface_ids"].([]interface{})
	assert.Len(t, nicIds, 1, "VM should have one network interface attached")
}

// TestVirtualMachineConfiguration tests that the VM is configured with correct credentials from variables
func TestVirtualMachineConfiguration(t *testing.T) {
	t.Parallel()

	expectedVMName := "my-test-vm"
	expectedAdminUsername := "myadmin"
	expectedAdminPassword := "SecurePassword456!"

	terraformOptions := terraform.WithDefaultRetryableErrors(t, &terraform.Options{
		TerraformDir: "../",
		Vars: map[string]interface{}{
			"vm_name":        expectedVMName,
			"admin_username": expectedAdminUsername,
			"admin_password": expectedAdminPassword,
		},
		PlanFilePath: "./test.tfplan",
	})

	// Generate Terraform plan
	planStruct := terraform.InitAndPlanAndShowWithStruct(t, terraformOptions)

	// Verify virtual machine configuration
	vm := planStruct.ResourcePlannedValuesMap["azurerm_linux_virtual_machine.virtual-machine-1"]
	assert.NotNil(t, vm, "Virtual machine should be planned")
	
	vmAttributes := vm.AttributeValues
	
	// Test case 5: Verify VM is configured with correct name, admin username, and admin password from variables
	assert.Equal(t, expectedVMName, vmAttributes["name"], "VM name should match the variable value")
	assert.Equal(t, expectedAdminUsername, vmAttributes["admin_username"], "Admin username should match the variable value")
	assert.Equal(t, expectedAdminPassword, vmAttributes["admin_password"], "Admin password should match the variable value")
	assert.False(t, vmAttributes["disable_password_authentication"].(bool), "Password authentication should be enabled")
	
	// Verify OS disk configuration
	osDisk := vmAttributes["os_disk"].([]interface{})[0].(map[string]interface{})
	assert.Equal(t, "ReadWrite", osDisk["caching"], "OS disk caching should be ReadWrite")
	assert.Equal(t, "Standard_LRS", osDisk["storage_account_type"], "OS disk storage type should be Standard_LRS")
	
	// Verify source image
	sourceImage := vmAttributes["source_image_reference"].([]interface{})[0].(map[string]interface{})
	assert.Equal(t, "Canonical", sourceImage["publisher"], "Image publisher should be Canonical")
	assert.Equal(t, "0001-com-ubuntu-server-jammy", sourceImage["offer"], "Image offer should match Ubuntu Jammy")
	assert.Equal(t, "22_04-lts", sourceImage["sku"], "Image SKU should be 22_04-lts")
	assert.Equal(t, "latest", sourceImage["version"], "Image version should be latest")
}

// TestCompleteInfrastructure tests the complete infrastructure as an integration test
func TestCompleteInfrastructure(t *testing.T) {
	t.Parallel()

	terraformOptions := terraform.WithDefaultRetryableErrors(t, &terraform.Options{
		TerraformDir: "../",
		Vars: map[string]interface{}{
			"vm_name":        "integration-test-vm",
			"admin_username": "integrationadmin",
			"admin_password": "IntegrationPass123!",
		},
		PlanFilePath: "./test.tfplan",
	})

	// Generate Terraform plan
	planStruct := terraform.InitAndPlanAndShowWithStruct(t, terraformOptions)

	// Verify all major resources are present
	assert.NotNil(t, planStruct.ResourcePlannedValuesMap["azurerm_resource_group.terraform-rg-1"], "Resource group should exist")
	assert.NotNil(t, planStruct.ResourcePlannedValuesMap["azurerm_storage_account.storage-account-1"], "Storage account should exist")
	assert.NotNil(t, planStruct.ResourcePlannedValuesMap["azurerm_virtual_network.virtual-network-1"], "Virtual network should exist")
	assert.NotNil(t, planStruct.ResourcePlannedValuesMap["azurerm_subnet.subnet-1"], "Subnet should exist")
	assert.NotNil(t, planStruct.ResourcePlannedValuesMap["azurerm_network_interface.network-interface-1"], "Network interface should exist")
	assert.NotNil(t, planStruct.ResourcePlannedValuesMap["azurerm_linux_virtual_machine.virtual-machine-1"], "Virtual machine should exist")
	
	// Verify all three containers exist
	for _, containerName := range []string{"container-1", "container-2", "container-3"} {
		resourceKey := "azurerm_storage_container.storage-container[\"" + containerName + "\"]"
		assert.NotNil(t, planStruct.ResourcePlannedValuesMap[resourceKey], "Container %s should exist", containerName)
	}
	
	// Verify all three blobs exist
	for _, blobKey := range []string{"container-1", "container-2", "container-3"} {
		resourceKey := "azurerm_storage_blob.blob-readme[\"" + blobKey + "\"]"
		assert.NotNil(t, planStruct.ResourcePlannedValuesMap[resourceKey], "Blob for %s should exist", blobKey)
	}
}
