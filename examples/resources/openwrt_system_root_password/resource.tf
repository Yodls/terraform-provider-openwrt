variable "openwrt_password" {
  sensitive = true
  type      = string
}

# A new device accepts any password until one is set.
# This means the provider can already use the password this resource is about to set.
provider "openwrt" {
  hostname = "192.168.1.1"
  password = var.openwrt_password
}

resource "openwrt_system_root_password" "this" {
  password = var.openwrt_password
}
