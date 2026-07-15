import { defineStore } from 'pinia'
import { ref } from 'vue'

export const useThemeStore = defineStore('theme', () => {
  const dark = ref(false)

  function toggle() {
    dark.value = !dark.value
    apply()
  }

  function apply() {
    document.documentElement.setAttribute('data-theme', dark.value ? 'dark' : 'light')
    localStorage.setItem('yanxipro-theme', dark.value ? 'dark' : 'light')
  }

  function init() {
    const stored = localStorage.getItem('yanxipro-theme')
    dark.value = stored === 'dark'
    apply()
  }

  return { dark, toggle, init }
})
