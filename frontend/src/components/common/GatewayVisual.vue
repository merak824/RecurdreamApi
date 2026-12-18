<template>
  <div class="gateway-visual" :class="{ 'gateway-visual-compact': compact }" aria-hidden="true">
    <div class="visual-halo visual-halo-a"></div>
    <div class="visual-halo visual-halo-b"></div>
    <div class="visual-grid"></div>
    <svg class="visual-wiring" viewBox="0 0 480 480" fill="none">
      <defs>
        <linearGradient id="wire-primary" x1="64" y1="70" x2="410" y2="410" gradientUnits="userSpaceOnUse">
          <stop stop-color="#48aaff" stop-opacity=".15" />
          <stop offset=".5" stop-color="#62f0df" stop-opacity=".88" />
          <stop offset="1" stop-color="#a27bff" stop-opacity=".18" />
        </linearGradient>
        <radialGradient id="core-glow">
          <stop stop-color="#86fff0" stop-opacity=".25" />
          <stop offset="1" stop-color="#35c8d8" stop-opacity="0" />
        </radialGradient>
      </defs>
      <circle class="visual-field" cx="240" cy="240" r="212" />
      <circle class="visual-orbit visual-orbit-a" cx="240" cy="240" r="164" />
      <circle class="visual-orbit visual-orbit-b" cx="240" cy="240" r="119" />
      <path class="visual-route route-a" d="M240 76 C240 135 240 155 240 240" />
      <path class="visual-route route-b" d="M404 240 C335 240 323 240 240 240" />
      <path class="visual-route route-c" d="M240 404 C240 333 240 316 240 240" />
      <path class="visual-route route-d" d="M76 240 C143 240 164 240 240 240" />
      <path class="visual-route route-diagonal" d="M124 124 Q175 180 240 240 T356 356" />
      <circle class="visual-glow" cx="240" cy="240" r="87" fill="url(#core-glow)" />
      <circle class="visual-port" cx="240" cy="76" r="5" />
      <circle class="visual-port port-b" cx="404" cy="240" r="5" />
      <circle class="visual-port port-c" cx="240" cy="404" r="5" />
      <circle class="visual-port port-d" cx="76" cy="240" r="5" />
      <circle class="visual-packet packet-a" r="4"><animateMotion dur="2.8s" repeatCount="indefinite" path="M240 76 C240 135 240 155 240 240" /></circle>
      <circle class="visual-packet packet-b" r="3.5"><animateMotion dur="3.6s" begin=".7s" repeatCount="indefinite" path="M404 240 C335 240 323 240 240 240" /></circle>
      <circle class="visual-packet packet-c" r="3"><animateMotion dur="3.1s" begin="1.1s" repeatCount="indefinite" path="M240 404 C240 333 240 316 240 240" /></circle>
      <circle class="visual-packet packet-d" r="3.5"><animateMotion dur="4s" begin=".3s" repeatCount="indefinite" path="M76 240 C143 240 164 240 240 240" /></circle>
    </svg>
    <div class="visual-core"><span class="core-scan"></span><span class="core-icon"><svg viewBox="0 0 48 48" fill="none"><path d="M10 14.5 24 8l14 6.5v19L24 40l-14-6.5v-19Z"/><path d="m10.5 15 13.5 6.5L37.5 15M24 22v17M17 11.3l14 6.8M31 11.3l-14 6.8"/><circle cx="24" cy="23" r="3"/></svg></span></div>
    <span class="visual-node visual-node-a"><span class="node-beacon"></span><b>MODEL</b><small>ROUTING</small></span>
    <span class="visual-node visual-node-b"><span class="node-beacon"></span><b>EDGE</b><small>RELAY</small></span>
    <span class="visual-node visual-node-c"><span class="node-beacon"></span><b>SECURE</b><small>GATEWAY</small></span>
    <span class="visual-node visual-node-d"><span class="node-beacon"></span><b>STREAM</b><small>RESPONSE</small></span>
    <span class="visual-readout readout-a">UPLINK <strong>ENCRYPTED</strong></span>
    <span class="visual-readout readout-b">LATENCY <strong>OPTIMIZED</strong></span>
  </div>
</template>

<script setup lang="ts">
withDefaults(defineProps<{ compact?: boolean }>(), { compact: false })
</script>

<style scoped>
.gateway-visual {
  --visual-cyan: #6cf5df;
  --visual-blue: #54adff;
  --visual-violet: #ae8bff;
  position: absolute;
  z-index: 0;
  inset: 0;
  overflow: hidden;
  pointer-events: none;
  contain: layout paint;
  background-image: radial-gradient(circle at 50% 50%, rgba(54, 195, 202, .055) 1px, transparent 1.5px);
  background-size: 24px 24px;
  mask-image: radial-gradient(ellipse at 71% 51%, #000 4%, rgba(0,0,0,.92) 32%, transparent 76%);
}
.visual-halo { position: absolute; width: 380px; aspect-ratio: 1; border-radius: 50%; filter: blur(65px); opacity: .17; }
.visual-halo-a { top: 12%; right: 8%; background: #1abbb4; animation: halo-drift 14s ease-in-out infinite alternate; }
.visual-halo-b { right: 25%; bottom: -23%; width: 300px; background: #6953d9; opacity: .13; animation: halo-drift 18s ease-in-out -4s infinite alternate-reverse; }
.visual-grid { position: absolute; inset: 0; opacity: .26; background-image: linear-gradient(rgba(119, 191, 218, .055) 1px, transparent 1px), linear-gradient(90deg, rgba(119, 191, 218, .055) 1px, transparent 1px); background-size: 44px 44px; mask-image: linear-gradient(90deg, transparent 20%, #000 80%); }
.visual-wiring { position: absolute; top: 50%; left: 69%; width: min(68vw, 640px); min-width: 400px; aspect-ratio: 1; overflow: visible; transform: translate(-50%, -50%); }
.visual-field { stroke: rgba(149, 199, 227, .09); stroke-dasharray: 2 9; }
.visual-orbit { transform-box: fill-box; transform-origin: center; }
.visual-orbit-a { stroke: rgba(111, 214, 220, .23); stroke-dasharray: 1 8; animation: orbit-spin 64s linear infinite; }
.visual-orbit-b { stroke: rgba(132, 168, 226, .17); stroke-dasharray: 32 8 2 8; animation: orbit-spin 45s linear infinite reverse; }
.visual-route { stroke: url(#wire-primary); stroke-dasharray: 3 9; stroke-linecap: round; animation: data-flow 2.5s linear infinite; }
.route-b { animation-delay: -.7s; animation-duration: 3.4s; }
.route-c { animation-delay: -1.4s; animation-duration: 3s; }
.route-d { animation-delay: -2s; animation-duration: 3.8s; }
.route-diagonal { stroke: rgba(164, 135, 255, .24); stroke-dasharray: 2 12; animation-duration: 5s; }
.visual-glow { opacity: .8; animation: core-glow 4s ease-in-out infinite; }
.visual-port { fill: var(--visual-cyan); filter: drop-shadow(0 0 6px var(--visual-cyan)); }
.port-b { fill: var(--visual-blue); filter: drop-shadow(0 0 6px var(--visual-blue)); }
.port-c { fill: var(--visual-violet); filter: drop-shadow(0 0 6px var(--visual-violet)); }
.port-d { fill: #94f4c4; filter: drop-shadow(0 0 6px #94f4c4); }
.visual-packet { fill: #c5fff7; filter: drop-shadow(0 0 6px var(--visual-cyan)); }
.packet-b { fill: #b9dcff; filter: drop-shadow(0 0 5px var(--visual-blue)); }
.packet-c { fill: #d5c5ff; filter: drop-shadow(0 0 5px var(--visual-violet)); }
.visual-core { position: absolute; top: 50%; left: 69%; display: grid; width: 82px; aspect-ratio: 1; place-items: center; border: 1px solid rgba(151, 255, 233, .66); border-radius: 26px; background: linear-gradient(145deg, rgba(31, 111, 137, .96), rgba(7, 31, 48, .98)); box-shadow: 0 0 0 8px rgba(72, 226, 208, .055), 0 0 0 24px rgba(72, 226, 208, .03), 0 0 54px rgba(47, 218, 204, .34), inset 0 1px rgba(255,255,255,.22); color: #a3fff0; transform: translate(-50%, -50%); animation: core-float 5s ease-in-out infinite; }
.core-scan { position: absolute; inset: 8px; overflow: hidden; border-radius: 19px; }
.core-scan::after { position: absolute; top: -60%; right: 0; left: 0; height: 40%; background: linear-gradient(transparent, rgba(133,255,239,.22), transparent); content: ''; animation: scan 3.8s ease-in-out infinite; }
.core-icon { display: grid; width: 47px; aspect-ratio: 1; place-items: center; }
.core-icon svg { width: 100%; stroke: currentColor; stroke-linecap: round; stroke-linejoin: round; stroke-width: 1.45; }
.visual-node { position: absolute; display: flex; width: 86px; min-height: 45px; flex-direction: column; align-items: flex-start; justify-content: center; border: 1px solid rgba(141, 189, 219, .24); border-radius: 10px; background: linear-gradient(135deg, rgba(17, 42, 61, .92), rgba(12, 29, 47, .86)); padding: 6px 9px 6px 22px; box-shadow: 0 8px 22px rgba(0,0,0,.2), inset 0 1px rgba(255,255,255,.045); color: #d6ebf3; letter-spacing: .09em; }
.visual-node b { font-size: 8px; line-height: 1.4; }
.visual-node small { color: #8ba9bb; font-size: 6px; line-height: 1.4; }
.node-beacon { position: absolute; top: 10px; left: 9px; width: 5px; aspect-ratio: 1; border-radius: 50%; background: var(--visual-cyan); box-shadow: 0 0 8px var(--visual-cyan); animation: beacon-blink 2s ease-in-out infinite; }
.visual-node-a { top: calc(50% - 205px); left: calc(69% - 43px); }
.visual-node-b { top: calc(50% - 23px); left: calc(69% + 188px); }
.visual-node-c { top: calc(50% + 159px); left: calc(69% - 43px); }
.visual-node-d { top: calc(50% - 23px); left: calc(69% - 231px); }
.visual-readout { position: absolute; display: flex; gap: 7px; color: rgba(167, 205, 222, .61); font: 600 8px/1.5 ui-monospace, SFMono-Regular, Consolas, monospace; letter-spacing: .11em; }
.visual-readout strong { color: rgba(126, 240, 224, .78); font-weight: 600; }
.readout-a { top: calc(50% - 181px); left: calc(69% + 88px); }
.readout-b { top: calc(50% + 169px); left: calc(69% + 88px); }
.gateway-visual-compact .visual-wiring { left: 54%; width: min(46vw, 480px); min-width: 350px; }
.gateway-visual-compact .visual-core { left: 54%; width: 68px; border-radius: 21px; }
.gateway-visual-compact .visual-node-a { top: calc(50% - 166px); left: calc(54% - 43px); }
.gateway-visual-compact .visual-node-b { left: calc(54% + 155px); }
.gateway-visual-compact .visual-node-c { top: calc(50% + 121px); left: calc(54% - 43px); }
.gateway-visual-compact .visual-node-d { left: calc(54% - 198px); }
.gateway-visual-compact .visual-readout { display: none; }
@keyframes data-flow { to { stroke-dashoffset: -48; } }
@keyframes orbit-spin { to { transform: rotate(360deg); } }
@keyframes core-glow { 0%, 100% { opacity: .56; } 50% { opacity: 1; } }
@keyframes core-float { 0%, 100% { margin-top: 0; } 50% { margin-top: -5px; } }
@keyframes scan { 0%, 22% { transform: translateY(0); opacity: 0; } 38% { opacity: 1; } 80%, 100% { transform: translateY(390%); opacity: 0; } }
@keyframes beacon-blink { 0%, 100% { opacity: .55; } 50% { opacity: 1; } }
@keyframes halo-drift { from { transform: translate3d(-10px, -8px, 0) scale(.94); } to { transform: translate3d(15px, 13px, 0) scale(1.08); } }
@media (max-width: 720px) {
  .gateway-visual { opacity: .76; mask-image: radial-gradient(ellipse at 73% 50%, rgba(0,0,0,.78), transparent 82%); }
  .visual-wiring { left: 80%; width: 500px; min-width: 500px; opacity: .6; }
  .visual-core { top: 50%; left: 80%; width: 65px; border-radius: 20px; }
  .visual-node,.visual-readout { display: none; }
  .gateway-visual-compact .visual-wiring { left: 73%; width: 390px; min-width: 390px; }
  .gateway-visual-compact .visual-core { left: 73%; width: 56px; }
}
@media (prefers-reduced-motion: reduce) {
  .gateway-visual *, .gateway-visual *::before, .gateway-visual *::after { animation-duration: .01ms !important; animation-iteration-count: 1 !important; }
}
</style>
