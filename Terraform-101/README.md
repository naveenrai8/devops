# Terraform

## Commands

```bash
# To initialize the Terraform
terraform init

# To generate the plan
# command: terraform plan -out <name of the file.tfplan>
terraform plan -out main.tfplan

# To apply the changes
# command: terraform appln <name of the plan file from last command>
# https://developer.hashicorp.com/terraform/cli/commands/apply
terraform apply "main.tfplan"


# to de
# lete the infrastructure deployed before
# https://developer.hashicorp.com/terraform/language/resources/destroy
terraform destroy
```

## Testing

This project includes comprehensive unit tests using Terratest. The tests validate:
- Resource group creation with correct name and location
- Storage account configuration and resource group linking
- Multiple storage containers created with `for_each`
- Virtual network, subnet, NIC, and VM creation and linking
- VM configuration with variables (name, username, password)

To run the tests:
```bash
cd test
./run_tests.sh              # Run all tests
./run_tests.sh parallel     # Run tests in parallel
./run_tests.sh specific TestAzureResourceGroup  # Run specific test
```

For more details, see [test/README.md](test/README.md).

## References

1. [Terrafrom Apply](https://developer.hashicorp.com/terraform/cli/commands/apply)
2. [Terraform destroy](https://developer.hashicorp.com/terraform/language/resources/destroy)
3. [Terraform plan](https://developer.hashicorp.com/terraform/cli/commands/plan)
4. [Use locals](https://developer.hashicorp.com/terraform/language/values/locals)
5. [outputs](https://developer.hashicorp.com/terraform/language/values/outputs)
