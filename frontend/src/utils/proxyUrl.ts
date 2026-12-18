import type { ProxyProtocol } from '@/types'

export interface ParsedProxyUrl {
  protocol: ProxyProtocol
  host: string
  port: number
  username: string
  password: string
}

// protocol://user:pass@host:port or protocol://host:port (http, https, socks5, socks5h).
// Host alternatives: [bracketed-IPv6] | hostname/IPv4 (colon-free, so the match
// stops before the final :port). A bare IPv6 without brackets is ambiguous with
// host:port and is rejected.
export const PROXY_URL_REGEX =
  /^(https?|socks5h?):\/\/(?:([^:@[\]]+):([^@[\]]+)@)?(\[[0-9a-f:.]+\]|[^:[\]]+):(\d+)$/i

export function parseProxyUrl(line: string): ParsedProxyUrl | null {
  const trimmed = line.trim()
  if (!trimmed) return null

  const match = trimmed.match(PROXY_URL_REGEX)
  if (!match) return null

  const [, protocol, username, password, rawHost, port] = match
  const portNum = parseInt(port, 10)
  if (portNum < 1 || portNum > 65535) return null

  // Strip brackets from IPv6 literals; the backend re-brackets via net.JoinHostPort.
  const host = rawHost.replace(/^\[|\]$/g, '').trim()

  return {
    protocol: protocol.toLowerCase() as ProxyProtocol,
    host,
    port: portNum,
    username: username?.trim() || '',
    password: password?.trim() || ''
  }
}

/** host:port label, bracketing IPv6 literals so the port stays unambiguous. */
export function formatProxyHostPort(host: string, port: number | string): string {
  const h = host.trim()
  return `${h.includes(':') ? `[${h}]` : h}:${port}`
}
