
resource "azurerm_storage_account" "storage-account-1" {
  name = "storageaccount1134256789"
    resource_group_name = azurerm_resource_group.terraform-rg-1.name
    location            = azurerm_resource_group.terraform-rg-1.location
    account_tier        = "Standard"
    account_replication_type = "LRS"
}

# # Create a storage container in the storage account
# # https://registry.terraform.io/providers/hashicorp/azurerm/latest/docs/resources/storage_container
# # depends_on is used to ensure that the storage account is created before the container
# resource "azurerm_storage_container" "storage-container-1" {
#   name                  = "storagecontainer"
#   storage_account_id =  azurerm_storage_account.storage-account-1.id
#   container_access_type = "container"
#   depends_on = [ azurerm_storage_account.storage-account-1 ]
# }

# # Upload a blob to the storage container
# # https://registry.terraform.io/providers/hashicorp/azurerm/latest/docs/resources/storage_blob
# resource "azurerm_storage_blob" "blob-readme" {
#   name                   = "blob-readme"
#   storage_account_name   = azurerm_storage_account.storage-account-1.name
#   storage_container_name = azurerm_storage_container.storage-container-1.name
#   type                   = "Block"
#   source                 = "README.md"
# }

resource "azurerm_storage_container" "storage-container" {
    for_each = toset(["container-1", "container-2", "container-3"])
  name                  = each.key
  storage_account_id =  azurerm_storage_account.storage-account-1.id
  container_access_type = "container"
  depends_on = [ azurerm_storage_account.storage-account-1 ]
}

# Upload a blob to the storage container
# https://registry.terraform.io/providers/hashicorp/azurerm/latest/docs/resources/storage_blob
resource "azurerm_storage_blob" "blob-readme" {
    for_each = tomap({
        "container-1" = { container = "container-1", blob = "blob-1", source = "README.md" }
        "container-2" = { container = "container-2", blob = "blob-2", source = "README.md" }
        "container-3" = { container = "container-3", blob = "blob-3", source = "README.md" }
    })
  name                   = each.value["blob"]
  storage_account_name   = azurerm_storage_account.storage-account-1.name
  storage_container_name = azurerm_storage_container.storage-container[each.key].name
  type                   = "Block"
  source                 = each.value["source"]
}



###### using COunt to create multiple containers and blobs ######

# # Create multiple storage containers
# resource "azurerm_storage_container" "storage-containers" {
#   count                  = 3
#   name                   = "storagecontainer-${count.index + 1}"
#   storage_account_id     = azurerm_storage_account.storage-account-1.id
#   container_access_type = "container"
#   depends_on             = [azurerm_storage_account.storage-account-1]
# }

# # Upload blobs to each container (3 blobs per container)
# resource "azurerm_storage_blob" "storage-blobs" {
#   count                  = 9  # 3 containers * 3 blobs
#   name                   = "blob-${floor(count.index / 3) + 1}-${(count.index % 3) + 1}"
#   storage_account_name   = azurerm_storage_account.storage-account-1.name
#   storage_container_name = azurerm_storage_container.storage-containers[floor(count.index / 3)].name
#   type                   = "Block"
#   source                 = "README.md"
#   depends_on             = [azurerm_storage_container.storage-containers]
# }

