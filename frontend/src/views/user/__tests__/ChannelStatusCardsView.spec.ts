import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import { createMemoryHistory, createRouter } from 'vue-router'
import zh from '@/i18n/locales/zh'
import ChannelStatusCardsView from '../ChannelStatusCardsView.vue'

const { getSnapshot, getMatrix, getUserGroupRates, quotaVisible, isV1, list } = vi.hoisted(() => ({
  getSnapshot: vi.fn(), getMatrix: vi.fn(), getUserGroupRates: vi.fn(), quotaVisible: vi.fn(), isV1: vi.fn(), list: vi.fn(),
}))
vi.mock('@/api/channelMonitorV2', () => ({ getSnapshot, getMatrix }))
vi.mock('@/stores/auth', () => ({ useAuthStore: () => ({ isAdmin: false }) }))
vi.mock('@/utils/featureFlags', () => ({ isChannelMonitorV1Mode: isV1, getChannelMonitorRefreshIntervalSeconds: () => 90, isChannelMonitorQuotaVisible: quotaVisible }))
vi.mock('@/api/channelMonitor', () => ({ list }))
vi.mock('@/api/groups', () => ({ userGroupsAPI: {
  getAvailable: async () => [
    { id: 1, platform: 'openai', name: 'Pro', rate_multiplier: 1, current_peak_factor: 1.5 },
    { id: 2, platform: 'openai', name: 'Empty', rate_multiplier: 0.5 },
  ], getUserGroupRates,
} }))
vi.mock('@/components/layout/AppLayout.vue', () => ({ default: { template: '<main><slot /></main>' } }))
const coverage = { requested_start: '2026-12-18T00:00:00Z', requested_end: '2026-12-18T01:30:00Z',
  bucket_seconds: 300, coverage_complete: true, data_through: '2026-12-18T01:25:00Z' }
const health = { overall: 'healthy', ttft: 'healthy', error_rate: 'warning' }
const metrics = { has_requests: true, success_rate: 0.8, error_rate: 0.12, ttft: { avg_ms: 500, p50_ms: 500, sample_count: 2 }, cache_rate: 0.75, cache_rate_denominator: 20 }
const trend = [{ bucket_start: coverage.requested_start, health, metrics }]
const snapshot = { coverage, health, metrics, trend, config: { refresh_interval_seconds: 300, page_refresh_interval_seconds: 60,
  health_thresholds: { warning_ttft_ms: 3000, critical_ttft_ms: 10000 } } }
const row = { platform: 'openai', group_id: 1, group_name: 'Pro', health, metrics, buckets: trend }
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
beforeEach(() => {
  vi.useFakeTimers()
  quotaVisible.mockReturnValue(false)
  isV1.mockReturnValue(false)
  getSnapshot.mockReset().mockResolvedValue(snapshot)
  getMatrix.mockReset().mockResolvedValue(matrix)
  getUserGroupRates.mockReset().mockResolvedValue({ 1: 0 })
})
afterEach(() => { mounted?.wrapper.unmount(); vi.useRealTimers() })

describe('V1 channel status cards', () => {
  it('honors V1 page intervals longer than a minute', async () => {
    isV1.mockReturnValue(true)
    list.mockReset().mockResolvedValue({ items: [] })
    mounted = await render()
    await vi.advanceTimersByTimeAsync(89000)
    expect(list).toHaveBeenCalledTimes(1)
    await vi.advanceTimersByTimeAsync(1000)
    expect(list).toHaveBeenCalledTimes(2)
  })

  it('shows the latest check across channels and counts failed probes separately', async () => {
    isV1.mockReturnValue(true)
    const probe = { provider: 'openai', primary_model: 'gpt', availability_7d: 95, timeline: [] }
    list.mockResolvedValueOnce({ items: [
      { ...probe, id: 1, name: 'New', primary_status: '' },
      { ...probe, id: 2, name: 'South', primary_status: 'failed', timeline: [
        { checked_at: '2026-12-18T10:02:00Z', status: 'failed', latency_ms: null, ping_latency_ms: 22 },
      ] },
    ] })
    mounted = await render()
    const { wrapper } = mounted
    expect(wrapper.get('.updated').text()).toContain('最近探测')
    expect(wrapper.get('.overview').classes()).toContain('critical')
    expect(wrapper.get('.counts').text()).toContain('异常 1')
    expect(wrapper.get('.counts').text()).toContain('暂无数据 1')
    expect(wrapper.find('h2').exists()).toBe(false)
  })

  it('uses the group rate only when the user rate lookup succeeds', async () => {
    isV1.mockReturnValue(true)
    const probe = { id: 1, name: 'North', provider: 'openai', group_id: 2, group_name: 'Renamed', primary_model: 'gpt', timeline: [] }
    list.mockResolvedValue({ items: [probe] })
    mounted = await render()
    const card = mounted.wrapper.get('article')
    expect(card.text()).toContain('用户倍率 0.5x')
    expect(card.text()).toContain('Empty')
    expect(card.text()).not.toContain('Renamed')
    mounted.wrapper.unmount()
    getUserGroupRates.mockRejectedValueOnce(new Error('offline'))
    mounted = await render()
    expect(mounted.wrapper.get('article').text()).toContain('用户倍率 —')
  })

  it('never guesses a rate from the label and refreshes overrides with the peak factor', async () => {
    isV1.mockReturnValue(true)
    const probe = { name: 'North', provider: 'openai', group_name: 'Pro', primary_status: 'operational', availability_7d: 0, timeline: [] }
    list.mockResolvedValue({ items: [
      { ...probe, id: 1, has_availability_7d: false },
      { ...probe, id: 2, group_id: 1, has_availability_7d: true, stale: true },
    ] })
    mounted = await render()
    const [first, second] = mounted.wrapper.findAll('article')
    expect(first.text()).toContain('用户倍率 —')
    expect(first.text()).not.toContain('0.0%')
    expect(second.text()).toContain('0.0%')
    expect(second.text()).toContain('数据过期')
    expect(second.attributes('data-status')).toBe('unknown')
    getUserGroupRates.mockResolvedValueOnce({ 1: 0.2 })
    await vi.advanceTimersByTimeAsync(90000)
    expect(second.text()).toContain('用户倍率 0.3x')
  })

  it.each([true, false])('respects quota visibility (%s) and never renders stale quotas', async visible => {
    isV1.mockReturnValue(true)
    quotaVisible.mockReturnValue(visible)
    const probe = { provider: 'openai', name: 'Quota', timeline: [], latest_quota: { success: true, plan_level: 'Plan X' } }
    list.mockResolvedValue({ items: [{ ...probe, id: 1 }, { ...probe, id: 2, stale: true }] })
    mounted = await render()
    expect(mounted.wrapper.findAll('[data-testid="monitor-quota-view"]')).toHaveLength(visible ? 1 : 0)
  })

  it('groups V1 probes by provider and uses the same interactive history as V2', async () => {
    list.mockReset()
    isV1.mockReturnValue(true)
    const probe = {
      id: 1, provider: 'openai', name: 'North', primary_model: 'gpt', group_id: 1, group_name: 'Pro',
      primary_status: 'operational', primary_latency_ms: 1234, primary_ping_latency_ms: 40,
      availability_7d: 58, timeline: [
        { checked_at: '2026-12-18T10:02:00Z', status: 'operational', latency_ms: 1234, ping_latency_ms: 40 },
        { checked_at: '2026-12-18T10:01:00Z', status: 'failed', latency_ms: null, ping_latency_ms: 80 },
      ],
    }
    list.mockResolvedValue({ items: [probe, {
      ...probe, id: 2, group_id: null, provider: 'anthropic', name: 'South', primary_status: '', timeline: [],
      primary_latency_ms: null, primary_ping_latency_ms: null,
    }] })
    mounted = await render()
    const { wrapper } = mounted
    expect(list).toHaveBeenCalledOnce()
    expect(getSnapshot).not.toHaveBeenCalled()
    expect(getMatrix).not.toHaveBeenCalled()
    expect(getUserGroupRates).toHaveBeenCalledOnce()
    const first = wrapper.get('[data-platform="openai"] article')
    expect(first.text()).toContain('用户倍率 0x')
    expect(first.text()).toContain('Pro')
    expect(first.text()).not.toContain('gpt')
    expect(first.get('.readings .warning').text()).toBe('58.0%')
    expect(first.findAll('dd').map(el => el.text())).toEqual(['40ms', '58.0%', '1.2s'])
    const buttons = first.findAll('.track button')
    expect(wrapper.get('.overview').text()).toContain('等待渠道数据')
    expect(wrapper.get('.counts').text()).toContain('共 2 个渠道')
    expect(buttons).toHaveLength(2)
    expect(buttons[0].classes()).toContain('critical')
    expect(buttons[1].classes()).toContain('healthy')
    expect(buttons[1].attributes('tabindex')).toBe('0')
    await buttons[0].trigger('mouseenter')
    expect(first.get('[role="tooltip"]').text()).toContain('80ms')
    await buttons[1].trigger('focus')
    expect(first.get('[role="tooltip"]').text()).toContain('1.2s')
    await buttons[1].trigger('keydown', { key: 'Escape' })
    expect(first.find('.readout').exists()).toBe(false)
    const empty = wrapper.get('[data-platform="anthropic"] article')
    expect(empty.text()).toContain('用户倍率 —')
    expect(empty.find('.track').exists()).toBe(false)
    expect(empty.text()).toContain('暂无探测记录')
    expect(empty.text()).not.toContain('58.0%')
  })
})

describe('V2 channel status cards', () => {
  beforeEach(async () => { mounted = await render() })

  it('uses the user matrix and override rates, and keeps empty groups neutral', async () => {
    const { wrapper } = mounted
    expect(getMatrix).toHaveBeenCalledWith(expect.objectContaining({ range: '90m' }), 'platform_group', false, expect.any(AbortSignal))
    const [first, second] = wrapper.findAll('article')
    expect(first.text()).toContain('用户倍率 0x')
    expect(second.text()).toContain('用户倍率 0.5x')
    expect(second.text()).toContain('暂无数据')
    expect(second.text()).not.toContain('80.0%')
    // Preserve real bucket positions, including trailing gaps.
    expect(first.get('.track button').classes()).toContain('healthy')
    expect(first.findAll('.track button')[17].classes()).toContain('unknown')
    expect(first.findAll('.track button')).toHaveLength(18)
    expect(first.findAll('.track button.unknown')).toHaveLength(17)
    expect(second.findAll('.track button')).toHaveLength(18)
    await first.get('.track button.healthy').trigger('focus')
    expect(first.get('.readout').text()).toContain('80.0%')
    await first.get('.track button').trigger('keydown', { key: 'Escape' })
    expect(first.find('.readout').exists()).toBe(false)
  })

  it('does not report healthy for insufficient samples or a stopped aggregator', async () => {
    const { wrapper } = mounted
    getMatrix.mockResolvedValueOnce({ coverage, items: [{ ...row, health: { ...health, overall: 'unknown' } }] })
    await wrapper.get('.refresh').trigger('click')
    await flushPromises()
    expect(wrapper.get('article').text()).toContain('样本不足')
    getMatrix.mockResolvedValueOnce({ ...matrix, coverage: { ...coverage, stale: true } })
    await wrapper.get('.refresh').trigger('click')
    await flushPromises()
    expect(wrapper.get('article').text()).toContain('数据过期')
    expect(wrapper.get('.overview').classes()).toContain('unknown')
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
