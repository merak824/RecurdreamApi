<template>
  <svg
    aria-hidden="true"
    class="cache-flame"
    width="30" height="36" viewBox="0 0 40 48"
    :style="{
      '--heat': heat,
      '--cycle': `${2.25 - 1.4 * heat}s`,
      '--phase': `${phase}s`,
    }"
  >
    <defs>
      <linearGradient :id="`${id}-bark`" x1="0" y1="0" x2="0" y2="1">
        <stop stop-color="#dd9050" />
        <stop offset=".32" stop-color="#985330" />
        <stop offset=".72" stop-color="#743922" />
        <stop offset="1" stop-color="#492924" />
      </linearGradient>
      <template v-if="palette">
        <radialGradient :id="`${id}-light`">
          <stop :stop-color="palette.base" stop-opacity=".9" />
          <stop offset=".52" :stop-color="palette.rim" stop-opacity=".46" />
          <stop offset="1" :stop-color="palette.rim" stop-opacity="0" />
        </radialGradient>
        <linearGradient :id="`${id}-fire`" x1="0" y1="1" x2="0" y2="0">
          <stop :stop-color="palette.base" />
          <stop offset=".58" :stop-color="palette.middle" />
          <stop offset="1" :stop-color="palette.tip" />
        </linearGradient>
      </template>
    </defs>

    <!-- Keep the base anchored to the coals at every intensity. -->
    <g v-if="palette" class="fire" :fill="palette.rim" :transform="`translate(20 37) scale(${.34 + heat * .66} ${.23 + heat * .77}) translate(-20 -37)`">
      <ellipse class="glow" cx="20" cy="25" rx="24" ry="27" :fill="`url(#${id}-light)`" />
      <g :id="`${id}-outline`">
        <path v-if="rate >= 40" class="tongue left" d="M19 38C6 38 3 29 8 22C10 19 10 17 9 15C16 19 10 24 16 25L20 30Z" />
        <path v-if="rate >= 70" class="tongue right" d="M21 38C31 38 37 30 33 22C32 20 30 18 32 13C25 18 31 23 25 25L20 30Z" />
        <path class="plume" d="M20 38C9 38 7 28 12 21C15 17 13 15 13 14C15 16 17 16 17 13C17 10 14 8 18 4C17 10 28 10 27 20C26 24 31 23 30 30C29 35 25 38 20 38Z" />
      </g>
      <!-- The middle layer follows the curling outer edge. -->
      <use class="inner" :href="`#${id}-outline`" :fill="`url(#${id}-fire)`" transform="translate(20 37) scale(.79 .83) translate(-20 -37)" />
      <path class="core" :fill="palette.core" d="M20 37C14 37 11 32 12 28C15 31 17 30 17 27C16 22 21 21 21 17C25 21 20 26 24 28C26 29 27 27 27 26C30 31 25 37 20 37Z" />
      <path v-if="rate >= 40" class="fragment" :fill="palette.tip" d="M18 10C20 7 14 6 17 2C17 5 23 5 18 10Z" />
      <g class="sparks" :fill="palette.core">
        <circle
          v-for="(spark, i) in sparks" :key="i"
          :cx="spark.x" :cy="spark.y" :r="spark.radius"
          :fill="i % 2 ? palette.tip : undefined"
          :style="{ '--drift': `${spark.drift}px`, '--delay': `${phase - i * .37}s` }"
        />
      </g>
    </g>

    <g class="logs" stroke-linecap="round" stroke-linejoin="round">
      <g v-for="direction in [1, -1]" :key="direction" :transform="`translate(20 39) scale(${direction} 1) rotate(15)`">
        <rect x="-13" y="-2.5" width="25" height="5" rx="1.9" :fill="`url(#${id}-bark)`" stroke="#512f24" stroke-width=".8" />
        <path d="M-12 0L-5 .7M6 1L11 .6" stroke="#5f3423" />
        <ellipse cx="11.8" rx="1.9" ry="2.45" fill="#c78652" stroke="#643b2a" />
        <path d="M11.7 -1Q13 .3 11.8 1" fill="none" stroke="#855033" />
        <path d="M-9 -2.5H8L6 -1L8 .5L4 .8L5 2.5H-6L-5 1L-8 .4L-6 -1Z" fill="#362829" />
        <path d="M-7 -1.8L-4 -1M1 1.6L4 1M5 -1.6L7 -2" stroke="#89766a" />
        <g v-if="palette" class="embers" fill="none">
          <path d="M-9 -2L-5 -1.7L-4 .3L-1 -.6L2 .2L3 -1.7L8 -2" :stroke="palette.rim" stroke-width="1.65" />
          <path d="M-6 -2L-4.8 -1.6M-1 -.7L1 0M3 -1.8L5 -2" :stroke="palette.base" />
        </g>
      </g>
    </g>
  </svg>
</template>

<script setup lang="ts">
import { computed, useId } from 'vue'
import { cacheTier, cacheThemes } from './cacheTier'

const props = defineProps<{ rate: number }>()
const heat = computed(() => Math.min(props.rate / 90, 1))
const palette = computed(() => {
  const tier = cacheTier(props.rate)
  return tier === 'none' ? null : cacheThemes[tier].flame
})
const id = useId()
const phase = -Math.random() * 3
const particles = [
  { x: 9, y: 18, radius: 1.35, drift: -5 },
  { x: 28, y: 16, radius: 1.2, drift: 5 },
  { x: 14, y: 13, radius: 1.1, drift: -4 },
  { x: 33, y: 25, radius: 1.35, drift: 4 },
  { x: 7, y: 26, radius: 1.15, drift: -5 },
  { x: 24, y: 14, radius: 1, drift: 4 },
  { x: 11, y: 21, radius: 1, drift: -6 },
  { x: 29, y: 22, radius: .95, drift: 5 },
]
const sparks = computed(() => particles.slice(0, Math.floor(heat.value * particles.length)))
</script>

<style scoped>
.cache-flame {
  display: block;
  flex: none;
  overflow: visible;
  pointer-events: none;
}
.glow { opacity: var(--heat); transform-origin: 20px 23px; }
.embers { opacity: calc(.52 + .48 * var(--heat)); }
.sparks, .fragment { opacity: 0; }

@media (prefers-reduced-motion: no-preference) {
  .glow { animation: pulse calc(var(--cycle) * .77) ease-in-out var(--phase) infinite; }
  .plume { animation: curl var(--cycle) ease-in-out var(--phase) infinite; }
  .tongue, .core {
    transform-origin: 20px 37px;
    animation: surge calc(var(--cycle) * .83) ease-in-out var(--phase) infinite;
  }
  .right { animation-duration: calc(var(--cycle) * 1.17); animation-direction: reverse; }
  .core { animation-duration: calc(var(--cycle) * .65); animation-direction: reverse; }
  .fragment { transform-origin: 18px 7px; animation: detach var(--cycle) ease-out var(--phase) infinite; }
  .embers { animation: smolder calc(var(--cycle) * .74) ease-in-out var(--phase) infinite alternate; }
  .sparks { opacity: calc(.32 + .68 * var(--heat)); }
  .sparks circle { animation: rise calc(var(--cycle) * 1.3) ease-out var(--delay) infinite both; }
}

@keyframes curl {
  0%, 100% { d: path('M20 38C9 38 7 28 12 21C15 17 13 15 13 14C15 16 17 16 17 13C17 10 14 8 18 4C17 10 28 10 27 20C26 24 31 23 30 30C29 35 25 38 20 38Z'); }
  23% { d: path('M20 38C10 38 8 30 12 23C15 19 12 17 15 13C14 16 16 18 18 14C20 11 16 9 16 7C27 12 24 16 27 19C30 23 32 26 29 32C27 36 24 38 20 38Z'); }
  47% { d: path('M20 38C9 38 8 28 13 22C16 19 14 17 14 16C15 17 17 17 16 14C15 9 23 8 22 3C27 9 19 13 26 18C32 22 28 25 30 29C31 33 26 38 20 38Z'); }
  73% { d: path('M20 38C9 38 6 27 13 19C16 16 16 13 15 11C18 13 17 15 19 14C23 12 19 9 23 7C21 12 29 14 27 21C26 25 32 24 30 30C28 36 25 38 20 38Z'); }
}
@keyframes surge {
  0%, 100% { transform: skewX(-3deg) scaleY(.91); }
  26% { transform: skewX(6deg) scaleY(1.08); }
  53% { transform: skewX(-2deg) scaleY(.74); }
  78% { transform: skewX(-7deg) scaleY(1); }
}
@keyframes detach {
  0% { transform: translateY(3px) scale(.5); opacity: 0; }
  13% { opacity: 1; }
  28% { transform: translate(-1px, -2px) rotate(-24deg) scale(.74); opacity: .92; }
  48%, 100% { transform: translate(2px, -7px) rotate(18deg) scale(.1); opacity: 0; }
}
@keyframes smolder {
  0%, 60% { opacity: calc(.37 + .34 * var(--heat)); }
  35%, 100% { opacity: calc(.65 + .35 * var(--heat)); }
}
@keyframes pulse {
  0%, 100% { opacity: calc(.55 * var(--heat)); transform: scale(.85); }
  32% { opacity: var(--heat); transform: scale(1.09); }
  60% { opacity: calc(.68 * var(--heat)); transform: scale(.92); }
  79% { opacity: calc(.94 * var(--heat)); transform: scale(1.03); }
}
@keyframes rise {
  0%, 84%, 100% { opacity: 0; }
  0% { transform: translate(0, 3px); }
  21% { opacity: 1; }
  42% { transform: translate(var(--drift), -7px); }
  84%, 100% { transform: translate(calc(.5 * var(--drift)), calc(-11px - 9px * var(--heat))); }
}
</style>
