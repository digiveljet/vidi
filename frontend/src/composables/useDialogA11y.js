import { nextTick, onBeforeUnmount, watch } from 'vue'

const FOCUSABLE_SELECTOR = [
  'a[href]',
  'button:not([disabled])',
  'input:not([disabled])',
  'select:not([disabled])',
  'textarea:not([disabled])',
  '[tabindex]:not([tabindex="-1"])',
].join(',')

export function useDialogA11y(open, dialogRef, close, initialFocusRef = null) {
  let previousFocus = null
  let previousOverflow = ''
  let appWasInert = false
  let active = false

  function focusableElements() {
    if (!dialogRef.value) return []
    return [...dialogRef.value.querySelectorAll(FOCUSABLE_SELECTOR)]
      .filter(el => !el.hasAttribute('hidden') && el.getAttribute('aria-hidden') !== 'true')
  }

  function onKeydown(event) {
    if (event.key === 'Escape') {
      event.preventDefault()
      close()
      return
    }
    if (event.key !== 'Tab') return

    const elements = focusableElements()
    if (!elements.length) {
      event.preventDefault()
      dialogRef.value?.focus()
      return
    }

    const first = elements[0]
    const last = elements[elements.length - 1]
    if (event.shiftKey && document.activeElement === first) {
      event.preventDefault()
      last.focus()
    } else if (!event.shiftKey && document.activeElement === last) {
      event.preventDefault()
      first.focus()
    }
  }

  async function activate() {
    if (active) return
    active = true
    previousFocus = document.activeElement
    previousOverflow = document.body.style.overflow
    document.body.style.overflow = 'hidden'

    const app = document.querySelector('#app')
    appWasInert = Boolean(app?.inert)
    if (app) app.inert = true

    document.addEventListener('keydown', onKeydown)
    await nextTick()
    window.requestAnimationFrame(() => {
      if (!active) return
      const target = initialFocusRef?.value || focusableElements()[0] || dialogRef.value
      target?.focus()
    })
  }

  function deactivate({ restoreFocus = true } = {}) {
    if (!active) return
    active = false
    document.removeEventListener('keydown', onKeydown)
    document.body.style.overflow = previousOverflow

    const app = document.querySelector('#app')
    if (app) app.inert = appWasInert

    const focusTarget = previousFocus
    if (restoreFocus && focusTarget?.isConnected) {
      window.requestAnimationFrame(() => {
        if (focusTarget.isConnected) focusTarget.focus()
      })
    }
    previousFocus = null
  }

  watch(open, value => {
    if (value) activate()
    else deactivate()
  }, { immediate: true })

  onBeforeUnmount(() => deactivate({ restoreFocus: false }))
  return { activate, deactivate }
}
