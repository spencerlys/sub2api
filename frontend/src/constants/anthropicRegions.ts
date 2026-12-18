// Exit countries/regions Anthropic does not serve. Using a Claude account from one
// of these exit IPs risks the account being blocked; the UI warns but never blocks.
export const ANTHROPIC_UNSUPPORTED_COUNTRY_CODES: ReadonlySet<string> = new Set([
  'CN', // mainland China
  'HK', // Hong Kong
  'MO', // Macau
  'RU', // Russia
  'KP', // North Korea
  'IR', // Iran
  'SY', // Syria
  'CU', // Cuba
  'BY' // Belarus
])

export function isAnthropicUnsupportedCountry(countryCode: string | null | undefined): boolean {
  if (!countryCode) return false
  return ANTHROPIC_UNSUPPORTED_COUNTRY_CODES.has(countryCode.trim().toUpperCase())
}
