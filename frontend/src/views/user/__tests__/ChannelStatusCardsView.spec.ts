import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import { createMemoryHistory, createRouter } from 'vue-router'
import zh from '@/i18n/locales/zh'
import ChannelStatusCardsView from '../ChannelStatusCardsView.vue'

const { getSnapshot, getMatrix, getUserGroupRates } = vi.hoisted(() => ({
  getSnapshot: vi.fn(), getMatrix: vi.fn(), getUserGroupRates: vi.fn(),
}))
vi.mock('@/api/channelMonitorV2', () => ({ getSnapshot, getMatrix }))
vi.mock('@/stores/auth', () => ({ useAuthStore: () => ({ isAdmin: false }) }))
vi.mock('@/utils/featureFlags', () => ({ isChannelMonitorV1Mode: () => false }))
vi.mock('@/api/channelMonitor', () => ({ list: vi.fn() }))
vi.mock('@/api/groups', () => ({ userGroupsAPI: {
  getAvailable: async () => [{ id: 1, rate_multiplier: 1 }, { id: 2, rate_multiplier: 0.5 }], getUserGroupRates,
} }))
vi.mock('@/components/layout/AppLayout.vue', () => ({ default: { template: '<main><slot /></main>' } }))
const coverage = { requested_start: '2026-12-18T00:00:00Z', requested_end: '2026-12-18T01:30:00Z',
  bucket_seconds: 300, coverage_complete: true, data_through: '2026-12-18T01:25:00Z' }
const metrics = { error_rate: 0.12, ttft: { avg_ms: 500, p50_ms: 500, sample_count: 2 }, cache_rate: 0.75, cache_rate_denominator: 20 }
const trend = [{ bucket_start: coverage.requested_start, metrics }]
const snapshot = { coverage, metrics, trend, config: { refresh_interval_seconds: 60,
  health_thresholds: { warning_ttft_ms: 3000, critical_ttft_ms: 10000 } } }
const row = { platform: 'openai', group_id: 1, group_name: 'Pro', metrics, buckets: trend }
const matrix = { coverage, items: [row, { ...row, group_id: 2, group_name: 'Empty', buckets: [] }] }

async function render() {
  const router = createRouter({ history: createMemoryHistory(), routes: [
    { path: '/monitor/cards', component: ChannelStatusCardsView }, { path: '/monitor', component: {} },
  ] })
  await router.push('/monitor/cards')
  const wrapper = mount(ChannelStatusCardsView, { global: {
    plugins: [router, createI18n({ legacy: false, locale: 'zh', messages: { zh } })],
  } })
  await flushPromises()
  return { router, wrapper }
}
let mounted: Awaited<ReturnType<typeof render>>
beforeEach(async () => {
  vi.useFakeTimers()
  getSnapshot.mockReset().mockResolvedValue(snapshot)
  getMatrix.mockReset().mockResolvedValue(matrix)
  getUserGroupRates.mockReset().mockResolvedValue({ 1: 0 })
  mounted = await render()
})
afterEach(() => { mounted?.wrapper.unmount(); vi.useRealTimers() })

describe('channel status cards', () => {
  it('uses the user matrix and override rates, and keeps empty groups neutral', async () => {
    const { wrapper } = mounted
    expect(getMatrix).toHaveBeenCalledWith(expect.objectContaining({ range: '90m' }), 'platform_group', false, expect.any(AbortSignal))
    const [first, second] = wrapper.findAll('article')
    expect(first.text()).toContain('用户倍率 0x')
    expect(second.text()).toContain('用户倍率 0.5x')
    expect(second.text()).toContain('暂无数据')
    expect(second.text()).not.toContain('88.0%')
    // Fixed slot count; data sits at the right edge and missing slots pad on the left.
    expect(first.findAll('.track button')).toHaveLength(18)
    expect(first.findAll('.track button.unknown')).toHaveLength(17)
    expect(second.findAll('.track button')).toHaveLength(18)
    await first.get('.track button.healthy').trigger('focus')
    expect(first.get('.readout').text()).toContain('88.0%')
    await first.get('.track button').trigger('keydown', { key: 'Escape' })
    expect(first.find('.readout').exists()).toBe(false)
  })

  it('retains the last result on a refresh failure and recovers automatically', async () => {
    const { wrapper } = mounted
    getMatrix.mockRejectedValueOnce(new Error('offline'))
    await wrapper.get('.refresh').trigger('click')
    await flushPromises()
    expect(wrapper.get('[role="alert"]').text()).toContain('上次成功结果')
    expect(wrapper.get('article').text()).toContain('Pro')
    await vi.advanceTimersByTimeAsync(60000)
    expect(getMatrix).toHaveBeenCalledTimes(3)
    expect(wrapper.find('[role="alert"]').exists()).toBe(false)
  })

  it('keeps the previous window labelled until a new range succeeds', async () => {
    const { router, wrapper } = mounted
    const card = wrapper.get('article').element
    getSnapshot.mockRejectedValueOnce(new Error('offline'))
    await router.replace('/monitor/cards?range=7d')
    await flushPromises()
    expect(wrapper.get('[role="alert"]').exists()).toBe(true)
    expect(wrapper.get('article').element).toBe(card)
    expect(wrapper.get('figcaption').text()).toContain('90m')
    expect(wrapper.get('article').text()).toContain('90m')
    await wrapper.get('.refresh').trigger('click')
    await flushPromises()
    expect(wrapper.get('figcaption').text()).toContain('7d')
    const updatedCard = wrapper.get('article').element
    expect(updatedCard).not.toBe(card)
    await vi.advanceTimersByTimeAsync(60000)
    expect(wrapper.get('article').element).toBe(updatedCard)
  })

  it('cancels superseded requests and carries the selected range over to the advanced view', async () => {
    const { router, wrapper } = mounted
    let resolveOld!: (value: unknown) => void
    getMatrix.mockImplementationOnce(() => new Promise(resolve => { resolveOld = resolve }))
    const original = wrapper.get('article').element
    await router.replace('/monitor/cards?range=24h')
    await flushPromises()
    expect(wrapper.get('.ranges [aria-pressed="true"]').text()).toBe('24h')
    expect(wrapper.get('article').element).toBe(original)
    expect(wrapper.get('figcaption').text()).toContain('90m')
    await router.replace('/monitor/cards?range=7d')
    await flushPromises()
    expect(getMatrix.mock.calls[1][3].aborted).toBe(true)
    resolveOld({ ...matrix, items: [] })
    await flushPromises()
    expect(wrapper.get('article').text()).toContain('Pro')
    expect(wrapper.get('figcaption').text()).toContain('7d')
    expect(wrapper.findAll('nav a')[1].attributes('href')).toBe('/monitor?range=7d')
  })
})
