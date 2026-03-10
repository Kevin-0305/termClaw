import { defineStore } from 'pinia'
import { ref } from 'vue'

export const useSettingsStore = defineStore('settings', () => {
  const terminal = ref({
    fontFamily: 'JetBrains Mono, Consolas, monospace',
    fontSize: 14,
    scrollback: 5000,
    theme: 'dark',
    cursorBlink: true,
  })

  const ai = ref({
    provider: 'openai',
    baseUrl: 'https://api.openai.com/v1',
    apiKey: '',
    model: 'gpt-4o-mini',
    enabled: false,
  })

  const appearance = ref({
    sidebarWidth: 240,
    language: 'zh-CN',
  })

  function patchTerminal(patch) {
    Object.assign(terminal.value, patch)
  }

  function patchAi(patch) {
    Object.assign(ai.value, patch)
  }

  return { terminal, ai, appearance, patchTerminal, patchAi }
})
