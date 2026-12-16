import test from 'node:test'
import assert from 'node:assert/strict'
import { moveSliderBound, sliderValues, sliderQueryBounds, sliderKeyboardValue, nearestSliderBound } from './ratingSlider.js'

test('blank bounds display the full scale and full scale resets to unrestricted', () => {
  assert.deepEqual(sliderValues('', '', 10), [0, 10])
  assert.deepEqual(sliderValues('7.5', '', 10), [7.5, 10])
  assert.deepEqual(sliderQueryBounds([0, 10], 10), ['', ''])
  assert.deepEqual(sliderQueryBounds([7.5, 10], 10), [7.5, ''])
  assert.deepEqual(sliderQueryBounds([0, 80], 100), ['', 80])
  assert.deepEqual(sliderQueryBounds([0, 0], 10), ['', 0])
})

test('either end moves, snaps precisely, and cannot cross or leave the scale', () => {
  assert.deepEqual(moveSliderBound([0, 10], 0, 7.46, 10, 0.1), [7.5, 10])
  assert.deepEqual(moveSliderBound([7.5, 10], 1, 8.26, 10, 0.1), [7.5, 8.3])
  assert.deepEqual(moveSliderBound([7, 9], 0, 20, 10, 0.1), [9, 9])
  assert.deepEqual(moveSliderBound([7, 9], 1, -10, 10, 0.1), [7, 7])
  assert.deepEqual(moveSliderBound([0, 100], 1, 82.6, 100, 1), [0, 83])
  assert.deepEqual(moveSliderBound([7, 7], 0, 6, 10, 0.1), [6, 7])
  assert.deepEqual(moveSliderBound([7, 7], 1, 8, 10, 0.1), [7, 8])
})

test('arrow, page, home and end keys follow the selected handle limits', () => {
  assert.equal(sliderKeyboardValue('ArrowRight', [7, 9], 0, 10, 0.1), 7.1)
  assert.equal(sliderKeyboardValue('ArrowDown', [7, 9], 1, 10, 0.1), 8.9)
  assert.equal(sliderKeyboardValue('Home', [7, 9], 0, 10, 0.1), 0)
  assert.equal(sliderKeyboardValue('End', [7, 9], 0, 10, 0.1), 9)
  assert.equal(sliderKeyboardValue('Home', [7, 9], 1, 10, 0.1), 7)
  assert.equal(sliderKeyboardValue('End', [7, 9], 1, 10, 0.1), 10)
  assert.equal(sliderKeyboardValue('PageUp', [70, 90], 0, 100, 1), 80)
  assert.equal(sliderKeyboardValue('Tab', [7, 9], 0, 10, 0.1), null)
})

test('track clicks select the nearest end, including either side of collapsed handles', () => {
  assert.equal(nearestSliderBound([7, 9], 6), 0)
  assert.equal(nearestSliderBound([7, 9], 9.5), 1)
  assert.equal(nearestSliderBound([7, 7], 6.9), 0)
  assert.equal(nearestSliderBound([7, 7], 7.1), 1)
})
