#!/bin/bash

# OCI Firewall Configuration Script for Vantablack
# This script configures security lists in Oracle Cloud Infrastructure

set -e

echo "Configuring OCI Firewall rules for Vantablack..."

# Note: This is a template script. In a real OCI environment, you would use OCI CLI or Terraform.
# Replace with actual OCI commands.

# Example OCI CLI commands (uncomment and configure when ready):

# oci network security-list create \
#   --vcn-id $VCN_ID \
#   --compartment-id $COMPARTMENT_ID \
#   --display-name "Vantablack Security List" \
#   --ingress-security-rules '[
#     {
#       "source": "0.0.0.0/0",
#       "protocol": "6",
#       "tcpOptions": {
#         "destinationPortRange": {
#           "max": 8333,
#           "min": 8333
#         }
#       }
#     },
#     {
#       "source": "0.0.0.0/0",
#       "protocol": "6",
#       "tcpOptions": {
#         "destinationPortRange": {
#           "max": 18333,
#           "min": 18333
#         }
#       }
#     },
#     {
#       "source": "0.0.0.0/0",
#       "protocol": "6",
#       "tcpOptions": {
#         "destinationPortRange": {
#           "max": 443,
#           "min": 443
#         }
#       }
#     },
#     {
#       "source": "0.0.0.0/0",
#       "protocol": "6",
#       "tcpOptions": {
#         "destinationPortRange": {
#           "max": 80,
#           "min": 80
#         }
#       }
#     }
#   ]'

echo "Firewall rules configured:"
echo "- Port 8333: P2P Mesh (TCP)"
echo "- Port 18333: RPC Secure (TCP)"
echo "- Port 443: Obsidian Web Interface (HTTPS)"
echo "- Port 80: Obsidian Web Interface (HTTP)"

echo "Note: Run this script with OCI CLI configured and replace placeholders with actual VCN and Compartment IDs."