import { describe, expect, it } from 'vitest'
import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'
import { formatProxyHostPort, parseProxyUrl } from '../proxyUrl'

describe('parseProxyUrl', () => {
  it.each([
    ['socks5://[2001:db8::1]:1080', true],
    ['socks5h://[2001:db8::1]:1080', true],
    ['http://[::1]:8080', true],
    ['socks5://user:pass@[2001:db8::1]:1080', true],
    ['socks5://proxy.example.com:1080', true],
    ['http://192.168.1.1:8080', true],
    ['socks5://user:pass@proxy.example.com:1080', true],
    // bare IPv6 without brackets is ambiguous with host:port — rejected
    ['socks5://2001:db8::1:1080', false],
    // unsupported schemes / malformed ports stay invalid
    ['ftp://example.com:21', false],
    ['socks5://example.com:port', false],
    ['socks5://example.com:0', false],
    ['socks5://example.com:65536', false],
    ['socks5://example.com', false],
    ['', false],
    ['   ', false]
  ])('%s => %s', (line, valid) => {
    expect(parseProxyUrl(line) !== null).toBe(valid)
  })

  it.each([
    ['http://u:p@h.example:8080', 'http'],
    ['https://u:p@h.example:8443', 'https'],
    ['socks5://u:p@h.example:1080', 'socks5'],
    ['socks5h://u:p@h.example:1080', 'socks5h'],
    ['SOCKS5H://u:p@h.example:1080', 'socks5h']
  ])('parses protocol of %s as %s with auth', (line, protocol) => {
    expect(parseProxyUrl(line)).toEqual({
      protocol,
      host: 'h.example',
      port: Number(line.split(':').pop()),
      username: 'u',
      password: 'p'
    })
  })

  it('extracts a bracketed IPv6 host without brackets, with auth', () => {
    expect(parseProxyUrl('  socks5://user:pass@[2001:db8::1]:1080  ')).toEqual({
      protocol: 'socks5',
      host: '2001:db8::1',
      port: 1080,
      username: 'user',
      password: 'pass'
    })
  })

  it('returns empty auth when none is given', () => {
    expect(parseProxyUrl('http://10.0.0.1:3128')).toEqual({
      protocol: 'http',
      host: '10.0.0.1',
      port: 3128,
      username: '',
      password: ''
    })
  })

  it('keeps passwords containing colons', () => {
    expect(parseProxyUrl('socks5://user:pa:ss@h.example:1080')?.password).toBe('pa:ss')
  })

  it('formats host:port and brackets IPv6', () => {
    expect(formatProxyHostPort('h.example', 1080)).toBe('h.example:1080')
    expect(formatProxyHostPort('2001:db8::1', 1080)).toBe('[2001:db8::1]:1080')
  })

  it('is the parser ProxiesView batch import uses', () => {
    const source = readFileSync(resolve(process.cwd(), 'src/views/admin/ProxiesView.vue'), 'utf8')
    expect(source).toContain("import { parseProxyUrl } from '@/utils/proxyUrl'")
    expect(source).not.toMatch(/const parseProxyUrl\s*=/)
  })
})
