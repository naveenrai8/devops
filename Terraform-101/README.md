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

## References

1. [Terrafrom Apply](https://developer.hashicorp.com/terraform/cli/commands/apply)
2. [Terraform destroy](https://developer.hashicorp.com/terraform/language/resources/destroy)
3. [Terraform plan](https://developer.hashicorp.com/terraform/cli/commands/plan)
4. [Use locals](https://developer.hashicorp.com/terraform/language/values/locals)
5. [outputs](https://developer.hashicorp.com/terraform/language/values/outputs)
