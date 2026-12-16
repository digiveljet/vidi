import { parseRatingRange } from './libraryFilters.js'

export function sliderValues(min, max, ceiling) {
  const bounds = parseRatingRange(min, max, ceiling)
  return [bounds.min ?? 0, bounds.max ?? ceiling]
}

export function sliderQueryBounds([min, max], ceiling) {
  return [min === 0 ? '' : min, max === ceiling ? '' : max]
}

export function moveSliderBound(values, index, raw, ceiling, step) {
  const next = [...values]
  const snapped = Number((Math.round(raw / step) * step).toFixed(4))
  next[index] = Math.max(index === 0 ? 0 : values[0], Math.min(index === 0 ? values[1] : ceiling, snapped))
  return next
}

export function nearestSliderBound([min, max], value) {
  return Math.abs(value - min) < Math.abs(value - max) || (min === max && value < min) ? 0 : 1
}

export function sliderKeyboardValue(key, values, index, ceiling, step) {
  const current = values[index]
  const keys = {
    ArrowLeft: current - step, ArrowDown: current - step,
    ArrowRight: current + step, ArrowUp: current + step,
    PageDown: current - step * 10, PageUp: current + step * 10,
    Home: index === 0 ? 0 : values[0], End: index === 0 ? values[1] : ceiling,
  }
  return key in keys ? moveSliderBound(values, index, keys[key], ceiling, step)[index] : null
}
