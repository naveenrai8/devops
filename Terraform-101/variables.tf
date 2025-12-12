variable "vm_name" {
  type = string
  description = "Name of the virtual machine"
}

variable "admin_username" {
  type = string
    description = "Username for the virtual machine admin user"
}

variable "admin_password" {
    type = string
    description = "Password for the virtual machine admin user"
    sensitive = true

}