<template>
  <div class="rating-range">
    <div class="range-values" aria-hidden="true"><span>{{ format(values[0]) }}</span><span>{{ format(values[1]) }}</span></div>
    <div ref="surface" class="range-surface" @pointerdown="start" @pointermove="move" @pointerup="finish" @pointercancel="cancel" @lostpointercapture="cancel">
      <div ref="track" class="range-track">
        <span class="range-rail" aria-hidden="true"></span>
        <span class="range-selection" :style="{ left: percent(values[0]), width: percent(values[1] - values[0]) }" aria-hidden="true"></span>
        <button v-for="(value, index) in values" :key="index" :ref="element => handles[index] = element" type="button" role="slider" class="range-handle" :data-bound="index" :style="{ left: percent(value), zIndex: lastActive === index ? 2 : 1 }" :aria-label="label + (index === 0 ? ' minimum' : ' maximum')" :aria-valuemin="index === 0 ? 0 : values[0]" :aria-valuemax="index === 0 ? values[1] : max" :aria-valuenow="value" :aria-valuetext="format(value)" :aria-describedby="describedby" aria-orientation="horizontal" @focus="lastActive = index" @keydown="onKey($event, index)"><span aria-hidden="true"></span></button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { computed, ref, onDeactivated } from 'vue'
import { moveSliderBound, nearestSliderBound, sliderKeyboardValue } from '../lib/ratingSlider.js'

const props = defineProps({
  modelValue: { type: Array, required: true },
  max: { type: Number, required: true },
  step: { type: Number, default: 1 },
  label: { type: String, required: true },
  suffix: { type: String, default: '' },
  describedby: { type: String, default: undefined },
})
const emit = defineEmits(['update:modelValue'])
const surface = ref(null)
const track = ref(null)
const handles = []
const draft = ref(null)
const lastActive = ref(1)
const values = computed(() => draft.value ?? props.modelValue)
let drag = null

function percent(value) { return `${value / props.max * 100}%` }
function format(value) { return value.toFixed(props.step < 1 ? 1 : 0) + props.suffix }
function pointerValue(event) { return (event.clientX - drag.left) / drag.width * props.max }

function start(event) {
  if (event.button !== 0 || drag) return
  const rect = track.value.getBoundingClientRect()
  if (!rect.width) return
  event.preventDefault()
  const target = event.target.closest('[data-bound]')
  const position = (event.clientX - rect.left) / rect.width * props.max
  const index = target ? Number(target.dataset.bound) : nearestSliderBound(values.value, position)
  draft.value = [...props.modelValue]
  drag = { id: event.pointerId, index: target && values.value[0] === values.value[1] ? null : index, left: rect.left, width: rect.width, startX: event.clientX }
  lastActive.value = index
  handles[index]?.focus({ preventScroll: true })
  surface.value.setPointerCapture(event.pointerId)
  if (!target) move(event)
}

function move(event) {
  if (!drag || event.pointerId !== drag.id) return
  // Coincident thumbs can always be separated in either direction.
  if (drag.index === null) {
    if (Math.abs(event.clientX - drag.startX) < 2) return
    drag.index = event.clientX < drag.startX ? 0 : 1
    lastActive.value = drag.index
    handles[drag.index]?.focus({ preventScroll: true })
  }
  draft.value = moveSliderBound(values.value, drag.index, pointerValue(event), props.max, props.step)
}

function finish(event) {
  if (!drag || event.pointerId !== drag.id) return
  move(event)
  const result = [...values.value]
  const id = drag.id
  cancel()
  if (surface.value.hasPointerCapture(id)) surface.value.releasePointerCapture(id)
  // Apply once on release: no network flood or layout jump while dragging.
  if (result.some((value, index) => value !== props.modelValue[index])) emit('update:modelValue', result)
}

function cancel() { drag = null; draft.value = null }
function onKey(event, index) {
  if (drag) return
  const next = sliderKeyboardValue(event.key, values.value, index, props.max, props.step)
  if (next === null) return
  event.preventDefault()
  emit('update:modelValue', moveSliderBound(values.value, index, next, props.max, props.step))
}
onDeactivated(cancel)
</script>

<style scoped>
/* A 1px measured span between two round, hairline-ringed ends. */
.range-values { display: flex; justify-content: space-between; color: var(--muted); font-family: var(--font-mono); font-size: .8125rem; line-height: 1.4; font-variant-numeric: tabular-nums; }
.range-surface { height: 44px; padding: 0 22px; cursor: pointer; touch-action: pan-y; user-select: none; }
.range-track { position: relative; height: 100%; }
.range-rail, .range-selection { position: absolute; top: 21.5px; height: 1px; pointer-events: none; }
.range-rail { left: 0; right: 0; background: var(--line-strong); }
.range-selection { background: var(--text); }
.range-handle { position: absolute; top: 0; width: 44px; height: 44px; display: grid; place-items: center; padding: 0; border: 0; border-radius: 999px; background: transparent; color: var(--text); transform: translateX(-50%); cursor: ew-resize; touch-action: none; }
/* Each end is a round knob with a 1px ring in the text colour; the 44px button stays the hit area. */
.range-handle span { width: 16px; height: 16px; border-radius: 999px; background: var(--bg); box-shadow: inset 0 0 0 1px var(--text); transition: transform .15s var(--ease-out-expo), background-color .15s ease; }
.range-handle:active span { transform: scale(1.15); background: var(--surface2); }
@media (hover: hover) { .range-handle:hover span { background: var(--surface2); } }
.range-handle:focus-visible { outline: 0 !important; }
.range-handle:focus-visible span { box-shadow: inset 0 0 0 1px var(--text), 0 0 0 3px var(--bg), 0 0 0 4px var(--text); }
</style>
