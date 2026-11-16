import { describe, expect, it } from 'vitest'
import { baseCompile } from '@intlify/message-compiler'

import en from '../locales/en'
import zh from '../locales/zh'
import zhHK from '../locales/zh-HK'
import ja from '../locales/ja'
import es from '../locales/es'
import ru from '../locales/ru'

// Extra locales (fork-only, frontend-only). zh-HK is generated from zh by
// OpenCC; ja/es/ru translate the user-facing modules and reuse en elsewhere.
// These checks keep them from ever breaking rendering after an upstream sync:
// same keys as their source, same placeholders, same plural forms, and every
// message compiles.

type Tree = Record<string, unknown>

function leaves(node: unknown, prefix = '', out = new Map<string, string>()): Map<string, string> {
  if (typeof node === 'string') {
    out.set(prefix, node)
  } else if (Array.isArray(node)) {
    node.forEach((item, i) => leaves(item, `${prefix}[${i}]`, out))
  } else if (node && typeof node === 'object') {
    for (const [key, value] of Object.entries(node as Tree)) {
      leaves(value, prefix ? `${prefix}.${key}` : key, out)
    }
  }
  return out
}

function placeholders(message: string): string[] {
  return [...message.matchAll(/\{\s*([A-Za-z0-9_.]+)\s*\}/g)].map((m) => m[1]).sort()
}

function pipes(message: string): number {
  // Literal pipes are written as {'|'}; only bare ones separate plural forms.
  return message.replace(/\{'\|'\}/g, '').split('|').length - 1
}

const cases = [
  ['zh-HK', zhHK, 'zh', zh],
  ['ja', ja, 'en', en],
  ['es', es, 'en', en],
  ['ru', ru, 'en', en],
] as const

describe.each(cases)('%s locale', (code, messages, sourceCode, source) => {
  const target = leaves(messages)
  const reference = leaves(source)

  it(`has exactly the keys of ${sourceCode}`, () => {
    expect([...target.keys()].sort()).toEqual([...reference.keys()].sort())
  })

  it(`keeps every placeholder and plural form of ${sourceCode}`, () => {
    const mismatches: string[] = []
    for (const [key, ref] of reference) {
      const msg = target.get(key)
      if (msg === undefined) continue
      if (placeholders(msg).join(',') !== placeholders(ref).join(',')) {
        mismatches.push(`${key}: placeholders ${placeholders(msg)} != ${placeholders(ref)}`)
      }
      if (pipes(msg) !== pipes(ref)) {
        mismatches.push(`${key}: ${pipes(msg)} plural separators != ${pipes(ref)}`)
      }
    }
    expect(mismatches).toEqual([])
  })

  it('compiles every message', () => {
    const errors: string[] = []
    for (const [key, msg] of target) {
      baseCompile(msg, { onError: (err) => errors.push(`${code}.${key}: ${err.message}`) })
    }
    expect(errors).toEqual([])
  })
})
