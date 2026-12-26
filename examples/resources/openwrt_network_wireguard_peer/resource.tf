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

# Routes all traffic through the peer.
resource "openwrt_network_wireguard_peer" "vpn_server" {
  allowed_ips = [
    "0.0.0.0/0",
    "::/0",
  ]
  description       = "VPN server"
  endpoint_host     = "192.0.2.1"
  endpoint_port     = 51820
  interface         = openwrt_network_wireguard_interface.vpn.id
  public_key        = "AQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQE="
  route_allowed_ips = true
}
