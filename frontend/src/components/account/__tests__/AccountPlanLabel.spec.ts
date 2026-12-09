import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import { createI18n } from 'vue-i18n'

import en from '@/i18n/locales/en'
import zh from '@/i18n/locales/zh'
import type { ClaudePlanEstimate } from '@/types'
import GrokFreeIcon from '@/components/common/GrokFreeIcon.vue'
import AccountPlanLabel from '../AccountPlanLabel.vue'

const estimate: ClaudePlanEstimate = {
  plan: 'max_5x',
  full_window_usd: 131.2,
  window_cost_usd: 45.92,
  utilization: 0.35,
  window_start: '2026-12-01T10:00:00Z',
  measured_at: '2026-12-01T13:30:00Z'
}

function mountLabel(props: Record<string, unknown>, locale: 'en' | 'zh' = 'en') {
  const i18n = createI18n({ legacy: false, locale, messages: { en, zh }, missingWarn: false, fallbackWarn: false })
  return mount(AccountPlanLabel, {
    props: props as never,
    global: { plugins: [i18n], stubs: { teleport: true } }
  })
}

function label(wrapper: ReturnType<typeof mountLabel>) {
  return wrapper.find('[data-testid="account-plan-label"]')
}

describe('AccountPlanLabel', () => {
  it('shows the plan OpenAI reports, with ChatGPT SKU names', () => {
    const plus = mountLabel({ platform: 'openai', planType: 'plus' })
    expect(label(plus).text()).toBe('Plus')
    expect(label(plus).attributes('data-plan-source')).toBe('reported')
    expect(label(plus).classes()).toContain('bg-sky-100')

    expect(label(mountLabel({ platform: 'openai', planType: 'prolite' })).text()).toBe('Pro 100')
    expect(label(mountLabel({ platform: 'openai', planType: 'team' })).text()).toBe('Business')
  })

  it('shows the plan Antigravity reports', () => {
    const ultra = mountLabel({ platform: 'antigravity', planType: 'Ultra' })
    expect(label(ultra).text()).toBe('Ultra')
    expect(label(ultra).classes()).toContain('bg-purple-100')

    const pro = mountLabel({ platform: 'antigravity', planType: 'Pro' })
    expect(label(pro).text()).toBe('Pro')
    expect(label(pro).classes()).toContain('bg-violet-100')

    const free = mountLabel({ platform: 'antigravity', planType: 'Free' })
    expect(label(free).text()).toBe('Free')
    expect(label(free).classes()).toContain('bg-gray-100')
  })

  it('keeps the Grok plan marks', () => {
    const free = mountLabel({ platform: 'grok', planType: 'BASIC' })
    expect(label(free).text()).toBe('Grok Free')
    expect(free.findComponent(GrokFreeIcon).exists()).toBe(true)

    const heavy = mountLabel({ platform: 'grok', planType: 'SuperGrok Heavy' })
    expect(label(heavy).text()).toBe('SuperGrok Heavy')
    expect(heavy.findComponent(GrokFreeIcon).exists()).toBe(false)
    expect(heavy.find('svg').exists()).toBe(true)
  })

  it('marks a Claude plan as an estimate and explains the evidence in plain words', () => {
    const wrapper = mountLabel({ platform: 'anthropic', estimate })
    const chip = label(wrapper)
    expect(chip.text()).toBe('≈ Max 5x')
    expect(chip.attributes('data-plan-source')).toBe('estimate')
    expect(chip.attributes('aria-label')).toBe('Estimated plan: Max 5x')
    expect(chip.classes()).toContain('cursor-help')
    expect(chip.classes()).toContain('bg-indigo-100')

    const detail = wrapper.find('[data-testid="account-plan-estimate-detail"]').text()
    expect(detail).toContain("Estimated from this gateway's traffic, not reported by Anthropic.")
    expect(detail).toContain('this gateway served $45.92 at list price while Anthropic reported 35% of the window used')
    expect(detail).toContain('A full window is therefore about $131.20.')
    expect(detail).toMatch(/Measured .*2026/)
    expect(detail).toContain('Pro about $27, Max 5x about $135, Max 20x about $550')
    expect(detail).toContain('Reads low if the account is also used outside this gateway.')
  })

  it('labels each estimated Claude plan', () => {
    expect(label(mountLabel({ platform: 'anthropic', estimate: { ...estimate, plan: 'pro' } })).text()).toBe('≈ Pro')
    const max20x = label(mountLabel({ platform: 'anthropic', estimate: { ...estimate, plan: 'max_20x' } }))
    expect(max20x.text()).toBe('≈ Max 20x')
    expect(max20x.classes()).toContain('bg-purple-100')
  })

  it('translates the estimate tooltip', () => {
    const wrapper = mountLabel({ platform: 'anthropic', estimate }, 'zh')
    expect(label(wrapper).attributes('aria-label')).toBe('估算套餐：Max 5x')
    const detail = wrapper.find('[data-testid="account-plan-estimate-detail"]').text()
    expect(detail).toContain('并非 Anthropic 返回的套餐信息')
    expect(detail).toContain('$45.92')
    expect(detail).toContain('35%')
    expect(detail).toContain('偏低')
  })

  it('shows nothing without a plan or with too little evidence', () => {
    expect(label(mountLabel({ platform: 'anthropic' })).exists()).toBe(false)
    expect(label(mountLabel({ platform: 'anthropic', estimate: null })).exists()).toBe(false)
    expect(label(mountLabel({ platform: 'anthropic', estimate: { ...estimate, plan: 'team' } })).exists()).toBe(false)
    expect(label(mountLabel({ platform: 'openai' })).exists()).toBe(false)
    expect(label(mountLabel({ platform: 'openai', planType: '   ' })).exists()).toBe(false)
  })

  it('never shows a Claude estimate on another platform, and prefers a reported plan', () => {
    expect(label(mountLabel({ platform: 'openai', estimate })).exists()).toBe(false)
    const reported = mountLabel({ platform: 'anthropic', planType: 'pro', estimate })
    expect(label(reported).text()).toBe('Pro')
    expect(label(reported).attributes('data-plan-source')).toBe('reported')
  })
})
