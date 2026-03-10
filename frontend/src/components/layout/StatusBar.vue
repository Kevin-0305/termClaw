<script setup>
import { ref, onMounted } from 'vue'
import { ApiOutlined, RobotOutlined } from '@ant-design/icons-vue'

const latency = ref(null)
const aiStatus = ref('idle') // idle | busy | error
</script>

<template>
  <div class="status-bar">
    <div class="status-left">
      <span class="status-item">
        <ApiOutlined />
        <span v-if="latency !== null">{{ latency }}ms</span>
        <span v-else>未连接</span>
      </span>
    </div>
    <div class="status-right">
      <span class="status-item" :class="'ai-' + aiStatus">
        <RobotOutlined />
        <span v-if="aiStatus === 'idle'">AI 就绪</span>
        <span v-else-if="aiStatus === 'busy'">AI 思考中…</span>
        <span v-else>AI 异常</span>
      </span>
    </div>
  </div>
</template>

<style scoped>
.status-bar {
  height: 24px;
  background: #161b22;
  border-top: 1px solid #30363d;
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 12px;
  flex-shrink: 0;
  font-size: 11px;
  color: #8b949e;
}

.status-item {
  display: flex;
  align-items: center;
  gap: 4px;
}

.ai-busy { color: #f0a534; }
.ai-error { color: #f85149; }
.ai-idle { color: #3fb950; }
</style>
