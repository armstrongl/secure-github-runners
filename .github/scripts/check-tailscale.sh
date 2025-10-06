#!/bin/bash

set -e

echo "======================================"
echo "🔍 Tailscale Connection Check"
echo "======================================"
echo ""

echo "📊 Tailscale Status:"
echo "-------------------"
tailscale status --json | jq -r '
  "✓ Backend State: \(.BackendState)",
  "✓ Tailnet: \(.CurrentTailnet.Name // "Not connected")",
  "✓ Self Hostname: \(.Self.HostName // "Unknown")",
  "✓ Online: \(.Self.Online)",
  ""
' 2>/dev/null || {
  tailscale status
  echo ""
}

echo "🌐 Network Information:"
echo "----------------------"
IP=$(tailscale ip -4 2>/dev/null || echo "Not available")
echo "✓ Tailscale IPv4: $IP"

IP6=$(tailscale ip -6 2>/dev/null || echo "Not available")
echo "✓ Tailscale IPv6: $IP6"
echo ""

echo "👥 Connected Peers:"
echo "------------------"
PEER_COUNT=$(tailscale status --json 2>/dev/null | jq '.Peer | length' 2>/dev/null || echo "0")
echo "✓ Number of peers: $PEER_COUNT"

if [ "$PEER_COUNT" != "0" ] && command -v jq >/dev/null 2>&1; then
  tailscale status --json | jq -r '.Peer | to_entries[:3] | .[] | "  - \(.value.HostName) (\(.value.TailscaleIPs[0]))"' 2>/dev/null
fi
echo ""

echo "✅ Tailscale connectivity check complete!"
echo "======================================"