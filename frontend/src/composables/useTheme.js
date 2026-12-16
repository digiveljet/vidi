import { ref, computed, watch } from 'vue'

// Preference is what the user picked; resolvedTheme is what is actually applied.
const PREFS = ['auto', 'light', 'dark']
const stored = localStorage.getItem('vidi-theme')
const theme = ref(PREFS.includes(stored) ? stored : 'auto')

const media = window.matchMedia('(prefers-color-scheme: dark)')
const systemDark = ref(media.matches)
media.addEventListener('change', e => { systemDark.value = e.matches })

const resolvedTheme = computed(() =>
  theme.value === 'auto' ? (systemDark.value ? 'dark' : 'light') : theme.value
)

watch(theme, t => localStorage.setItem('vidi-theme', t))
watch(resolvedTheme, t => document.documentElement.setAttribute('data-theme', t), { immediate: true })

export function useTheme() {
  function toggle() {
    theme.value = resolvedTheme.value === 'dark' ? 'light' : 'dark'
  }
  function setTheme(t) {
    if (PREFS.includes(t)) theme.value = t
  }
  return { theme, resolvedTheme, toggle, setTheme }
}
