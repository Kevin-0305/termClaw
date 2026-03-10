<script setup>
import { computed } from 'vue'
import { PlusOutlined, CloseOutlined, LoadingOutlined } from '@ant-design/icons-vue'
import { useSessionStore } from '@/stores/session'

const sessionStore = useSessionStore()

const tabs = computed(() => sessionStore.tabs)
const activeKey = computed({
  get: () => sessionStore.activeKey,
  set: (val) => { sessionStore.activeKey = val }
})

function onEdit(targetKey, action) {
  if (action === 'remove') {
    sessionStore.removeTab(targetKey)
  }
}
</script>

<template>
  <div class="tab-bar">
    <a-tabs
      v-model:activeKey="activeKey"
      type="editable-card"
      hide-add
      size="small"
      @edit="onEdit"
    >
      <a-tab-pane
        v-for="tab in tabs"
        :key="tab.id"
        :closable="true"
      >
        <template #tab>
          <span class="tab-title">
            <LoadingOutlined v-if="tab.status === 'connecting'" spin />
            <span
              class="status-dot"
              :class="tab.status"
              v-else
            />
            {{ tab.title }}
          </span>
        </template>
      </a-tab-pane>
    </a-tabs>

    <!-- 空状态提示 -->
    <div v-if="!tabs.length" class="tab-empty">
      双击左侧连接以打开终端
    </div>
  </div>
</template>

<style scoped>
.tab-bar {
  height: 40px;
  background: #161b22;
  border-bottom: 1px solid #30363d;
  flex-shrink: 0;
  display: flex;
  align-items: center;
  overflow: hidden;
}

.tab-bar :deep(.ant-tabs) {
  width: 100%;
}

.tab-bar :deep(.ant-tabs-nav) {
  margin-bottom: 0 !important;
  height: 40px;
}

.tab-bar :deep(.ant-tabs-tab) {
  background: transparent !important;
  border: none !important;
  border-right: 1px solid #30363d !important;
  padding: 0 12px !important;
  height: 40px;
  line-height: 40px;
}

.tab-bar :deep(.ant-tabs-tab-active) {
  background: #0d1117 !important;
}

.tab-title {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 12px;
}

.status-dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  display: inline-block;
  flex-shrink: 0;
}
.status-dot.connected    { background: #3fb950; }
.status-dot.disconnected { background: #8b949e; }
.status-dot.error        { background: #f85149; }

.tab-empty {
  color: #8b949e;
  font-size: 12px;
  padding: 0 16px;
}
</style>
