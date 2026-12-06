#!/usr/bin/env bash
set -euo pipefail

missing=0

printf "%-18s %-10s %s\n" "CHECK" "STATUS" "DETAILS"
printf "%-18s %-10s %s\n" "-----" "------" "-------"

check_cmd() {
    local name="$1"
    local cmd="$2"
    if command -v "$cmd" >/dev/null 2>&1; then
        local path
        path="$(command -v "$cmd")"
        printf "%-18s %-10s %s\n" "$name" "OK" "$path"
    else
        printf "%-18s %-10s %s\n" "$name" "MISSING" "command '$cmd' not found"
        missing=$((missing + 1))
    fi
}

check_cmd "tofu" "tofu"
check_cmd "ansible" "ansible"
check_cmd "ansible-lint" "ansible-lint"
check_cmd "virsh" "virsh"
check_cmd "qemu-img" "qemu-img"
check_cmd "docker" "docker"
check_cmd "go" "go"
check_cmd "node" "node"

if [ -e /dev/kvm ]; then
    if [ -r /dev/kvm ] && [ -w /dev/kvm ]; then
        printf "%-18s %-10s %s\n" "kvm (/dev/kvm)" "OK" "readable and writable"
    else
        printf "%-18s %-10s %s\n" "kvm (/dev/kvm)" "MISSING" "/dev/kvm exists but lacks rw permission"
        missing=$((missing + 1))
    fi
else
    printf "%-18s %-10s %s\n" "kvm (/dev/kvm)" "MISSING" "/dev/kvm not found"
    missing=$((missing + 1))
fi

if id -nG 2>/dev/null | grep -qwE 'libvirt|libvirtd'; then
    printf "%-18s %-10s %s\n" "libvirt group" "OK" "user is in libvirt group"
else
    printf "%-18s %-10s %s\n" "libvirt group" "MISSING" "user not in libvirt/libvirtd group"
    missing=$((missing + 1))
fi

if [ "$missing" -gt 0 ]; then
    echo ""
    echo "Result: $missing prerequisite(s) missing."
    exit 1
fi

echo ""
echo "Result: all prerequisites OK."
