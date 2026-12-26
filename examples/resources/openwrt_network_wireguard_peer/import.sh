# The Terraform id is the UCI name of the section.
# It can be found by running this on the device, where `wgvpn` is the name of the interface:
#
# uci show network | grep '=wireguard_wgvpn$'
#
# This command will output something like:
#
# network.cfg0a1b2c=wireguard_wgvpn
#
# We'd then use the information to import the appropriate resource:

terraform import openwrt_network_wireguard_peer.vpn_server cfg0a1b2c
