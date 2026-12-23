import { Address4, Address6 } from "ip-address"

export function ipToBigInt(ip) {
  // Check if it's an IPv4 address
  if (ip.includes(".")) {
    const addr = new Address4(ip)
    return addr.bigInt()
  }

  // Otherwise, assume it's an IPv6 address
  const addr = new Address6(ip)
  return addr.bigInt()
}

export function humanFileSize(size) {
  const sizes = ["B", "KB", "MB", "GB", "TB", "PB", "EB", "ZB", "YB"]
  if (size === 0) return "0B"
  const i = parseInt(Math.floor(Math.log(size) / Math.log(1024)))
  return Math.round(size / Math.pow(1024, i), 2) + sizes[i]
}

const disconnectReasonLabels = {
  timeout: "Timeout",
  endpoint_roaming: "Roaming",
  rapid_endpoint_switch: "Rapid endpoint switch",
  duplicate_endpoint: "Duplicate endpoint/key",
  mass_disconnect: "Mass disconnect",
  admin_disabled: "Disabled by admin",
  ping_timeout: "Ping timeout",
}

export function disconnectReasonLabel(reason) {
  if (!reason) return "Unknown"
  return disconnectReasonLabels[reason] || reason
}
