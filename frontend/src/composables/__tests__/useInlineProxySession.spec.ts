import { beforeEach, describe, expect, it, vi } from 'vitest'
import { useInlineProxySession } from '../useInlineProxySession'
import type { Proxy } from '@/types'

const deleteProxy = vi.hoisted(() => vi.fn())
vi.mock('@/api/admin', () => ({ adminAPI: { proxies: { delete: deleteProxy } } }))

const p = (id: number) => ({ id, name: `p${id}` }) as Proxy

beforeEach(() => {
  deleteProxy.mockReset().mockResolvedValue({ message: 'ok' })
})

describe('useInlineProxySession', () => {
  it('closes straight away when nothing was created inline', () => {
    const s = useInlineProxySession()
    const close = vi.fn()
    s.requestClose(close)
    expect(close).toHaveBeenCalledTimes(1)
    expect(s.showCleanupPrompt.value).toBe(false)
  })

  it('does not prompt when the inline proxy was used by a saved account', () => {
    const s = useInlineProxySession()
    s.trackAdded(p(5))
    s.markUsed(5)
    const close = vi.fn()
    s.requestClose(close)
    expect(close).toHaveBeenCalledTimes(1)
    expect(s.showCleanupPrompt.value).toBe(false)
  })

  it('prompts for unused inline proxies and deletes them on confirm', async () => {
    const onDeleted = vi.fn()
    const s = useInlineProxySession({ onDeleted })
    s.trackCreated(p(5)) // failed test, never added to the list
    s.trackAdded(p(6))
    s.markUsed(6)
    const close = vi.fn()
    s.requestClose(close)
    expect(close).not.toHaveBeenCalled()
    expect(s.showCleanupPrompt.value).toBe(true)
    expect(s.unusedIds.value).toEqual([5])

    await s.confirmDelete()
    expect(deleteProxy).toHaveBeenCalledTimes(1)
    expect(deleteProxy).toHaveBeenCalledWith(5)
    expect(onDeleted).toHaveBeenCalledWith(5)
    expect(close).toHaveBeenCalledTimes(1)
    expect(s.showCleanupPrompt.value).toBe(false)
  })

  it('keeps the proxies when the user chooses Keep', () => {
    const s = useInlineProxySession()
    s.trackCreated(p(5))
    const close = vi.fn()
    s.requestClose(close)
    s.keep()
    expect(deleteProxy).not.toHaveBeenCalled()
    expect(close).toHaveBeenCalledTimes(1)
  })

  it('still closes and reports when a delete fails', async () => {
    deleteProxy.mockRejectedValue(new Error('in use'))
    const onDeleteFailed = vi.fn()
    const s = useInlineProxySession({ onDeleteFailed })
    s.trackCreated(p(5))
    const close = vi.fn()
    s.requestClose(close)
    await s.confirmDelete()
    expect(onDeleteFailed).toHaveBeenCalledTimes(1)
    expect(close).toHaveBeenCalledTimes(1)
  })

  it('forgets a proxy deleted from the panel', () => {
    const s = useInlineProxySession()
    s.trackCreated(p(5))
    s.trackDeleted(5)
    const close = vi.fn()
    s.requestClose(close)
    expect(close).toHaveBeenCalledTimes(1)
  })

  it('merges added proxies ahead of the parent list without duplicates', () => {
    const s = useInlineProxySession()
    expect(s.mergeProxies([p(1)])).toEqual([p(1)])
    s.trackAdded(p(9))
    expect(s.mergeProxies([p(1)]).map((x) => x.id)).toEqual([9, 1])
    expect(s.mergeProxies([p(9), p(1)]).map((x) => x.id)).toEqual([9, 1])
  })
})
