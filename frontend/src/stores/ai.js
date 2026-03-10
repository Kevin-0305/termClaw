import { defineStore } from 'pinia'
import { ref } from 'vue'

export const useAiStore = defineStore('ai', () => {
  const visible = ref(false)
  const activeTab = ref('chat')
  // 当前绑定的终端 sessionId（用于上下文感知）
  const boundSessionId = ref(null)
  // 流式输出 token 缓冲
  const streaming = ref(false)

  function open(sessionId = null, tab = 'chat') {
    boundSessionId.value = sessionId
    activeTab.value = tab
    visible.value = true
  }

  function close() {
    visible.value = false
  }

  return { visible, activeTab, boundSessionId, streaming, open, close }
})
