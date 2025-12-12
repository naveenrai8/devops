# Azure Terraform Unit Tests

This directory contains unit tests for the Azure Terraform infrastructure using [Terratest](https://terratest.gruntwork.io/).

## Test Coverage

The test suite covers the following scenarios:

1. **TestAzureResourceGroup** - Verifies that the Azure resource group is created with the specified name ("terraform-rg-1") and location ("Central India"), including proper tags.

2. **TestAzureStorageAccount** - Validates that the Azure storage account is created with correct properties (name, tier, replication type) and is properly linked to the resource group.

3. **TestAzureStorageContainersWithForEach** - Confirms that multiple Azure storage containers (container-1, container-2, container-3) are created within the storage account using the `for_each` meta-argument.

4. **TestAzureVirtualNetworkAndSubnet** - Ensures that the Azure virtual network, subnet, network interface, and virtual machine are created and correctly linked together.

5. **TestAzureNetworkInterfaceAndVirtualMachine** - Verifies proper creation and linking of network interface to the virtual machine.

6. **TestVirtualMachineConfiguration** - Validates that the virtual machine is configured with the correct name, admin username, and admin password from variables.

7. **TestCompleteInfrastructure** - Integration test that verifies the entire infrastructure setup.

## Prerequisites

- Go 1.21 or higher
- Terraform installed
- Azure credentials configured (for actual deployment tests, though these tests only validate plans)

## Setup

1. Navigate to the test directory:
   ```bash
   cd test
   ```

2. Initialize Go modules and download dependencies:
   ```bash
   go mod download
   ```

## Running Tests

### Run all tests:
```bash
go test -v -timeout 30m
```

### Run a specific test:
```bash
go test -v -run TestAzureResourceGroup -timeout 30m
```

### Run tests in parallel:
```bash
go test -v -parallel 4 -timeout 30m
```

## Test Approach

These tests use Terratest's plan validation approach:
- Tests generate a Terraform plan without actually deploying resources
- The plan is parsed and validated against expected configurations
- This approach is fast, safe, and doesn't incur Azure costs

## Key Features

- **Parallel Execution**: All tests can run in parallel for faster feedback
- **No Azure Deployment**: Tests validate Terraform plans without creating actual resources
- **Comprehensive Coverage**: Tests verify resource properties, relationships, and variable substitution
- **Variable Testing**: Tests confirm that variables are properly passed and used in resource configurations

## Test Files

- `azure_infrastructure_test.go` - Main test file containing all unit tests

## Notes

- Tests use Terraform plan files for validation
- Each test initializes Terraform with different variable values
- Tests verify both individual resources and their relationships
- The tests are non-destructive and can be run repeatedly without side effects
