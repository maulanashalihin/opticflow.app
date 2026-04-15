#!/bin/bash

# OpticFlow Hosts Manager
# Manage /etc/hosts entries for local multi-tenant development
# Usage: ./scripts/manage-hosts.sh <command> [tenant-slug]

set -e

HOSTS_FILE="/etc/hosts"
OPTICFLOW_DOMAIN="opticflow.test"
MARKER_START="# OpticFlow Dev Domains - START"
MARKER_END="# OpticFlow Dev Domains - END"

RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m'

show_help() {
    echo -e "${BLUE}OpticFlow Hosts Manager${NC}"
    echo ""
    echo "Usage: $0 <command> [tenant-slug]"
    echo ""
    echo "Commands:"
    echo "  add <slug>      Add a tenant domain to /etc/hosts"
    echo "  remove <slug>   Remove a tenant domain from /etc/hosts"
    echo "  list            List all OpticFlow domains"
    echo "  cleanup         Remove all OpticFlow domains from /etc/hosts"
    echo "  init            Initialize hosts file with marker comments"
    echo "  help            Show this help message"
    echo ""
    echo "Examples:"
    echo "  $0 add toko-gajah"
    echo "  $0 remove toko-gajah"
    echo "  $0 list"
    echo "  $0 cleanup"
}

check_sudo() {
    if [ "$EUID" -ne 0 ]; then
        echo -e "${RED}Error: This script requires sudo privileges${NC}"
        echo "Please run with: sudo $0 $@"
        exit 1
    fi
}

init_hosts() {
    check_sudo
    
    if grep -q "$MARKER_START" "$HOSTS_FILE"; then
        echo -e "${GREEN}✓ OpticFlow markers already exist in /etc/hosts${NC}"
        return 0
    fi
    
    echo "" >> "$HOSTS_FILE"
    echo "$MARKER_START" >> "$HOSTS_FILE"
    echo "$MARKER_END" >> "$HOSTS_FILE"
    echo -e "${GREEN}✓ Initialized OpticFlow section in /etc/hosts${NC}"
}

add_tenant() {
    local slug=$1
    
    if [ -z "$slug" ]; then
        echo -e "${RED}Error: Tenant slug is required${NC}"
        echo "Usage: $0 add <tenant-slug>"
        exit 1
    fi
    
    if ! [[ "$slug" =~ ^[a-z0-9-]+$ ]]; then
        echo -e "${RED}Error: Invalid slug format${NC}"
        echo "Only lowercase letters, numbers, and hyphens are allowed."
        exit 1
    fi
    
    if [ ${#slug} -lt 3 ]; then
        echo -e "${RED}Error: Slug must be at least 3 characters${NC}"
        exit 1
    fi
    
    check_sudo
    
    local domain="${slug}.${OPTICFLOW_DOMAIN}"
    local entry="127.0.0.1       ${domain}"
    
    if grep -q "$domain" "$HOSTS_FILE"; then
        echo -e "${YELLOW}⚠ ${domain} already exists in /etc/hosts${NC}"
        return 0
    fi
    
    init_hosts
    
    sed -i.bak "s|${MARKER_END}|${entry}\n${MARKER_END}|g" "$HOSTS_FILE"
    rm -f "${HOSTS_FILE}.bak"
    
    echo -e "${GREEN}✓ Added ${domain} to /etc/hosts${NC}"
    echo -e "${BLUE}  You can now access: http://${domain}${NC}"
}

remove_tenant() {
    local slug=$1
    
    if [ -z "$slug" ]; then
        echo -e "${RED}Error: Tenant slug is required${NC}"
        echo "Usage: $0 remove <tenant-slug>"
        exit 1
    fi
    
    check_sudo
    
    local domain="${slug}.${OPTICFLOW_DOMAIN}"
    
    if ! grep -q "$domain" "$HOSTS_FILE"; then
        echo -e "${YELLOW}⚠ ${domain} not found in /etc/hosts${NC}"
        return 0
    fi
    
    sed -i.bak "/${domain}/d" "$HOSTS_FILE"
    rm -f "${HOSTS_FILE}.bak"
    
    echo -e "${GREEN}✓ Removed ${domain} from /etc/hosts${NC}"
}

list_tenants() {
    echo -e "${BLUE}OpticFlow domains in /etc/hosts:${NC}"
    echo ""
    
    if grep -q "$MARKER_START" "$HOSTS_FILE"; then
        sed -n "/${MARKER_START}/,/${MARKER_END}/p" "$HOSTS_FILE" | \
        grep "127.0.0.1" | \
        awk '{print "  http://" $2}' | \
        sort
    else
        echo -e "${YELLOW}  No OpticFlow domains found${NC}"
        echo -e "  Run '${YELLOW}$0 init${NC}' to initialize"
    fi
}

cleanup() {
    check_sudo
    
    if ! grep -q "$MARKER_START" "$HOSTS_FILE"; then
        echo -e "${YELLOW}⚠ No OpticFlow entries found in /etc/hosts${NC}"
        return 0
    fi
    
    sed -i.bak "/${MARKER_START}/,/${MARKER_END}/d" "$HOSTS_FILE"
    rm -f "${HOSTS_FILE}.bak"
    
    echo -e "${GREEN}✓ Removed all OpticFlow domains from /etc/hosts${NC}"
}

case "${1:-help}" in
    add)
        add_tenant "$2"
        ;;
    remove)
        remove_tenant "$2"
        ;;
    list)
        list_tenants
        ;;
    cleanup)
        cleanup
        ;;
    init)
        init_hosts
        ;;
    help|--help|-h)
        show_help
        ;;
    *)
        echo -e "${RED}Unknown command: $1${NC}"
        echo ""
        show_help
        exit 1
        ;;
esac
