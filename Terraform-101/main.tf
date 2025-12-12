

# Create a resource group in Azure
# https://registry.terraform.io/providers/hashicorp/azurerm/latest/docs/resources/resource_group
resource "azurerm_resource_group" "terraform-rg-1" {
    location = local.region
    name     = "terraform-rg-1"
    tags = { "owner": "currentuser", "environment": "dev" }
}
