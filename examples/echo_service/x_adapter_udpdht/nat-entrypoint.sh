#!/bin/sh

WAN_IP=$1
LAN_SUBNET=$2

CLIENT_IP=$(echo "$LAN_SUBNET" | sed 's/0\/24/2/')

iptables -F
iptables -t nat -F

iptables -t nat -A POSTROUTING -s "$LAN_SUBNET" ! -d "$LAN_SUBNET" -j SNAT --to-source "$WAN_IP"
iptables -t nat -A PREROUTING -d "$WAN_IP" -p udp -j DNAT --to-destination "$CLIENT_IP"

iptables -A FORWARD -s "$LAN_SUBNET" -j ACCEPT
iptables -A FORWARD -d "$LAN_SUBNET" -m conntrack --ctstate RELATED,ESTABLISHED -j ACCEPT

iptables -A FORWARD -d "$LAN_SUBNET" -p udp -j ACCEPT

echo "Full Cone / Restricted NAT готов: $CLIENT_IP <-> $WAN_IP"
tail -f /dev/null
