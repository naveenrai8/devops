resource "azurerm_virtual_network" "virtual-network-1" {
  name                = "virtual-network-1"
  address_space       = ["10.0.0.0/16"]
  location            = azurerm_resource_group.terraform-rg-1.location
  resource_group_name = azurerm_resource_group.terraform-rg-1.name
}

resource "azurerm_subnet" "subnet-1" {
  name                 = "internal"
  resource_group_name  = azurerm_resource_group.terraform-rg-1.name
  virtual_network_name = azurerm_virtual_network.virtual-network-1.name
  address_prefixes     = [local.subnet_address_prefix[0]]
}

resource "azurerm_network_interface" "network-interface-1" {
  name                = "nic-1"
  location            = azurerm_resource_group.terraform-rg-1.location
  resource_group_name = azurerm_resource_group.terraform-rg-1.name

  ip_configuration {
    name                          = "internal"
    subnet_id                     = azurerm_subnet.subnet-1.id
    private_ip_address_allocation = "Dynamic"
  }
}

resource "azurerm_linux_virtual_machine" "virtual-machine-1" {
  name                = var.vm_name
  resource_group_name = azurerm_resource_group.terraform-rg-1.name
  location            = azurerm_resource_group.terraform-rg-1.location
  size                = "Standard_F2"
  admin_username      = var.admin_username
  disable_password_authentication = false
  network_interface_ids = [
    azurerm_network_interface.network-interface-1.id,
  ]

admin_password = var.admin_password


  os_disk {
    caching              = "ReadWrite"
    storage_account_type = "Standard_LRS"
  }

  source_image_reference {
    publisher = "Canonical"
    offer     = "0001-com-ubuntu-server-jammy"
    sku       = "22_04-lts"
    version   = "latest"
  }
}

# Output the ID of the created virtual machine
output "virtual_machine_id" {
  value= azurerm_linux_virtual_machine.virtual-machine-1.id
}