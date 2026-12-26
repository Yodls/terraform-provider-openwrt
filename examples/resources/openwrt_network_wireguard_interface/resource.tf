variable "wireguard_private_key" {
  sensitive = true
  type      = string
}

resource "openwrt_network_wireguard_interface" "vpn" {
  addresses   = ["10.64.0.2/32"]
  dns         = ["10.64.0.1"]
  id          = "wgvpn"
  private_key = var.wireguard_private_key
}
