import { defineStore } from 'pinia'
import { ref } from 'vue'

export const useSessionStore = defineStore('session', () => {
  // 所有打开的终端 Tab
  const tabs = ref([])
  // 当前激活的 tab key
  const activeKey = ref(null)

  function addTab(tab) {
    tabs.value.push(tab)
    activeKey.value = tab.id
  }

  function removeTab(id) {
    const idx = tabs.value.findIndex(t => t.id === id)
    if (idx === -1) return
    tabs.value.splice(idx, 1)
    if (activeKey.value === id) {
      activeKey.value = tabs.value.length ? tabs.value[Math.max(0, idx - 1)].id : null
    }
  }

  function updateTab(id, patch) {
    const tab = tabs.value.find(t => t.id === id)
    if (tab) Object.assign(tab, patch)
  }

  function getTab(id) {
    return tabs.value.find(t => t.id === id)
  }

  return { tabs, activeKey, addTab, removeTab, updateTab, getTab }
})
