# Test Coverage Mapping

This document maps each test case to the specific requirements you requested.

## Requirement Coverage

### 1. Azure Resource Group Creation
**Requirement**: The Azure resource group is created with the specified name and location.

**Test Function**: `TestAzureResourceGroup`

**What it validates**:
- Resource group name is "terraform-rg-1"
- Location is "Central India" (from locals)
- Tags are properly set (owner: "currentuser", environment: "dev")

**File Reference**: Lines 11-39 in `azure_infrastructure_test.go`

---

### 2. Azure Storage Account Properties
**Requirement**: The Azure storage account is created with the correct properties and linked to the resource group.

**Test Function**: `TestAzureStorageAccount`

**What it validates**:
- Storage account name is "storageaccount1134256789"
- Account tier is "Standard"
- Replication type is "LRS"
- Resource group name is correctly referenced ("terraform-rg-1")
- Location is inherited from the resource group

**File Reference**: Lines 42-72 in `azure_infrastructure_test.go`

---

### 3. Multiple Storage Containers with for_each
**Requirement**: Multiple Azure storage containers are created within the storage account using for_each.

**Test Function**: `TestAzureStorageContainersWithForEach`

**What it validates**:
- Three containers are created: "container-1", "container-2", "container-3"
- Each container uses `for_each` (verified by resource key format)
- Container access type is set to "container"
- Each container has a valid storage_account_id reference

**File Reference**: Lines 75-108 in `azure_infrastructure_test.go`

---

### 4. Virtual Network Infrastructure
**Requirement**: The Azure virtual network, subnet, network interface, and virtual machine are created and correctly linked.

**Test Functions**: 
- `TestAzureVirtualNetworkAndSubnet` (Lines 111-145)
- `TestAzureNetworkInterfaceAndVirtualMachine` (Lines 148-191)

**What it validates**:

**Virtual Network**:
- Name is "virtual-network-1"
- Address space is "10.0.0.0/16"
- Linked to correct resource group

**Subnet**:
- Name is "internal"
- Address prefix is "10.0.2.0/24" (from locals)
- Linked to correct virtual network and resource group

**Network Interface**:
- Name is "nic-1"
- Has one IP configuration named "internal"
- Uses Dynamic IP allocation
- Subnet reference is correct

**Virtual Machine**:
- Properly linked to resource group
- Size is "Standard_F2"
- Has one network interface attached
- Network interface ID reference is valid

---

### 5. VM Variable Configuration
**Requirement**: The virtual machine is configured with the correct name, admin username, and admin password from variables.

**Test Function**: `TestVirtualMachineConfiguration`

**What it validates**:
- VM name matches the `vm_name` variable
- Admin username matches the `admin_username` variable
- Admin password matches the `admin_password` variable
- Password authentication is enabled (disable_password_authentication is false)
- OS disk configuration is correct (ReadWrite caching, Standard_LRS)
- Source image reference is correct (Ubuntu 22.04 LTS from Canonical)

**File Reference**: Lines 194-237 in `azure_infrastructure_test.go`

---

## Additional Integration Test

### Complete Infrastructure Test
**Test Function**: `TestCompleteInfrastructure`

**What it validates**:
- All major resources exist in the plan
- All three storage containers are present
- All three blob resources are present
- End-to-end infrastructure validation

**File Reference**: Lines 240-275 in `azure_infrastructure_test.go`

---

## Test Execution

All tests use Terratest's plan validation approach:
1. Initialize Terraform
2. Generate a plan with test variables
3. Parse the plan structure
4. Validate resource attributes and relationships
5. No actual Azure resources are created (cost-free testing)

## Running Specific Test Cases

```bash
# Test requirement 1
go test -v -run TestAzureResourceGroup

# Test requirement 2
go test -v -run TestAzureStorageAccount

# Test requirement 3
go test -v -run TestAzureStorageContainersWithForEach

# Test requirement 4 (network infrastructure)
go test -v -run "TestAzureVirtualNetworkAndSubnet|TestAzureNetworkInterfaceAndVirtualMachine"

# Test requirement 5
go test -v -run TestVirtualMachineConfiguration

# Run all tests
go test -v
```
