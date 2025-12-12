# Terraform configuration for AzureRM provider.
# https://registry.terraform.io/providers/hashicorp/azurerm/latest
terraform {
  required_providers {
    azurerm = {
      source = "hashicorp/azurerm"
      version = "4.55.0"
    }
  }
}

provider "azurerm" {
  # Configuration options
  features {}
  client_id = ""
  client_secret = ""
  tenant_id = ""
  subscription_id = ""
}
