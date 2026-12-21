import { describe, expect, it, vi, afterEach, beforeEach } from 'vitest'
import { defineComponent, h, reactive } from 'vue'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'

const isV1 = vi.fn(() => false)
const fetchPublicSettings = vi.fn()
const app = reactive({ publicSettingsLoaded: true, fetchPublicSettings })
vi.mock('@/components/layout/AppLayout.vue', () => ({ default: { template: '<main><slot /></main>' } }))

vi.mock('@/utils/featureFlags', () => ({
  isChannelMonitorV1Mode: () => isV1(),
}))

vi.mock('@/stores/app', () => ({
  useAppStore: () => app,
}))

vi.mock('../ChannelStatusCardsView.vue', () => ({
  __esModule: true,
  default: defineComponent({ name: 'ChannelStatusCardsView', setup: () => () => h('div', { 'data-testid': 'v1' }) }),
}))
vi.mock('../ChannelStatusV2View.vue', () => ({
  __esModule: true,
  default: defineComponent({ name: 'ChannelStatusV2View', setup: () => () => h('div', { 'data-testid': 'v2' }) }),
}))

import ChannelStatusView from '../ChannelStatusView.vue'

enableAutoUnmount(afterEach)
const global = { mocks: { $t: (key: string) => key } }

describe('ChannelStatusView mode switch', () => {
  beforeEach(() => {
    isV1.mockReset()
    app.publicSettingsLoaded = true
    fetchPublicSettings.mockReset().mockResolvedValue({})
  })

  it('renders V2 when not in v1 mode', async () => {
    isV1.mockReturnValue(false)
    const wrapper = mount(ChannelStatusView, { global })
    await flushPromises()
    expect(wrapper.find('[data-testid="v2"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="v1"]').exists()).toBe(false)
  })

  it('renders V1 when in v1 mode', async () => {
    isV1.mockReturnValue(true)
    const wrapper = mount(ChannelStatusView, { global })
    await flushPromises()
    expect(wrapper.find('[data-testid="v1"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="v2"]').exists()).toBe(false)
  })

  it('uses cached V1 on the first render while settings are pending', () => {
    isV1.mockReturnValue(true)
    fetchPublicSettings.mockReturnValueOnce(new Promise(() => {}))
    const wrapper = mount(ChannelStatusView, { global })
    expect(wrapper.find('main [data-testid="v1"]').exists()).toBe(true)
    expect(fetchPublicSettings).toHaveBeenCalledWith(true)
  })

  it('renders the cards route immediately in V2 mode', () => {
    isV1.mockReturnValue(false)
    const wrapper = mount(ChannelStatusView, { global, props: { cards: true } })
    expect(wrapper.find('main [data-testid="v1"]').exists()).toBe(true)
  })

  it('keeps the shell on a cold start and offers retry without guessing the mode', async () => {
    app.publicSettingsLoaded = false
    fetchPublicSettings.mockResolvedValueOnce(null)
    const wrapper = mount(ChannelStatusView, { global })
    expect(fetchPublicSettings).toHaveBeenCalledWith(false)
    const shell = wrapper.get('main').element
    expect(wrapper.find('[aria-busy="true"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid]').exists()).toBe(false)
    await flushPromises()
    isV1.mockReturnValue(true)
    fetchPublicSettings.mockImplementationOnce(async () => { app.publicSettingsLoaded = true })
    await wrapper.get('[role="alert"] button').trigger('click')
    await flushPromises()
    expect(wrapper.get('main').element).toBe(shell)
    expect(wrapper.find('[data-testid="v1"]').exists()).toBe(true)
  })
})
