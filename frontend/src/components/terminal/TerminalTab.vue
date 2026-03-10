<script setup>
import { computed } from 'vue'
import { useSessionStore } from '@/stores/session'
import TerminalPane from './TerminalPane.vue'

const sessionStore = useSessionStore()
const tabs = computed(() => sessionStore.tabs)
const activeKey = computed(() => sessionStore.activeKey)
</script>

<template>
  <div class="terminal-tab-container">
    <!-- 每个 tab 对应一个 TerminalPane，通过 v-show 保留 DOM 状态 -->
    <template v-for="tab in tabs" :key="tab.id">
      <div
        class="terminal-slot"
        :class="{ active: tab.id === activeKey }"
      >
        <TerminalPane :session-id="tab.id" />
      </div>
    </template>

    <!-- 无 Tab 空状态 -->
    <div v-if="!tabs.length" class="no-session">
      <a-result
        title="欢迎使用 termClaw"
        sub-title="从左侧连接列表双击打开终端，或使用快捷键 Ctrl+N 新建连接"
      />
    </div>
  </div>
</template>

<style scoped>
.terminal-tab-container {
  width: 100%;
  height: 100%;
  position: relative;
}

.terminal-slot {
  position: absolute;
  inset: 0;
  display: none;
}

.terminal-slot.active {
  display: block;
}

.no-session {
  width: 100%;
  height: 100%;
  display: flex;
  align-items: center;
  justify-content: center;
}
</style>
