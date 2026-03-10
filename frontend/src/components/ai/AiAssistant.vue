<script setup>
import { ref, computed } from 'vue'
import { RobotOutlined, SendOutlined, ClearOutlined } from '@ant-design/icons-vue'
import { useAiStore } from '@/stores/ai'
import { EventsOn, EventsOff } from '../../../wailsjs/runtime/runtime.js'

const aiStore = useAiStore()
const visible = computed({
  get: () => aiStore.visible,
  set: (v) => v ? aiStore.open() : aiStore.close()
})

const messages = ref([])
const inputText = ref('')
const streaming = ref(false)
let currentMsg = null

// 接收 AI 流式 token
EventsOn('ai:token', ({ sessionId, token, done }) => {
  if (!currentMsg) {
    currentMsg = { role: 'assistant', content: '', id: Date.now() }
    messages.value.push(currentMsg)
  }
  currentMsg.content += token
  if (done) {
    streaming.value = false
    currentMsg = null
  }
})

function sendMessage() {
  const text = inputText.value.trim()
  if (!text || streaming.value) return

  messages.value.push({ role: 'user', content: text, id: Date.now() })
  inputText.value = ''
  streaming.value = true

  // TODO: 调用 Go Binding AiChat
  // AiChat(aiStore.boundSessionId, messages.value.map(m => ({ role: m.role, content: m.content })))
}

function clearHistory() {
  messages.value = []
}
</script>

<template>
  <a-drawer
    v-model:open="visible"
    title="AI 助手"
    placement="right"
    :width="420"
    :mask="false"
    :body-style="{ padding: 0, display: 'flex', flexDirection: 'column', height: '100%' }"
  >
    <template #title>
      <span><RobotOutlined style="margin-right: 8px; color: #58a6ff" />AI 助手</span>
    </template>

    <a-tabs v-model:activeKey="aiStore.activeTab" size="small" style="padding: 0 12px; flex-shrink: 0">
      <a-tab-pane key="chat" tab="对话" />
      <a-tab-pane key="nl2cmd" tab="命令生成" />
      <a-tab-pane key="explain" tab="错误分析" />
    </a-tabs>

    <!-- 对话区 -->
    <div v-if="aiStore.activeTab === 'chat'" class="chat-area">
      <div class="messages" ref="messagesEl">
        <div
          v-for="msg in messages"
          :key="msg.id"
          class="message"
          :class="msg.role"
        >
          <div class="msg-label">{{ msg.role === 'user' ? '你' : 'AI' }}</div>
          <div class="msg-content">{{ msg.content }}</div>
        </div>
        <div v-if="!messages.length" class="chat-empty">
          你好！我是 termClaw AI 助手，可以帮你分析命令、排查错误、生成脚本。
        </div>
      </div>

      <div class="input-row">
        <a-textarea
          v-model:value="inputText"
          placeholder="输入问题或命令描述…"
          :auto-size="{ minRows: 1, maxRows: 4 }"
          :disabled="streaming"
          @pressEnter.prevent="sendMessage"
        />
        <a-button
          type="primary"
          :icon="h(SendOutlined)"
          :loading="streaming"
          @click="sendMessage"
        />
        <a-button :icon="h(ClearOutlined)" @click="clearHistory" title="清空" />
      </div>
    </div>

    <!-- NL2CMD 面板占位 -->
    <div v-else-if="aiStore.activeTab === 'nl2cmd'" class="panel-placeholder">
      NL2CMD 功能开发中…
    </div>

    <!-- 错误分析面板占位 -->
    <div v-else class="panel-placeholder">
      错误分析功能开发中…
    </div>
  </a-drawer>
</template>

<script>
import { h } from 'vue'
</script>

<style scoped>
.chat-area {
  flex: 1;
  display: flex;
  flex-direction: column;
  overflow: hidden;
  padding: 0 12px 12px;
}

.messages {
  flex: 1;
  overflow-y: auto;
  padding: 8px 0;
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.chat-empty {
  color: #8b949e;
  font-size: 13px;
  text-align: center;
  padding: 20px 0;
}

.message { display: flex; flex-direction: column; gap: 4px; }
.message.user { align-items: flex-end; }
.message.assistant { align-items: flex-start; }

.msg-label {
  font-size: 11px;
  color: #8b949e;
}

.msg-content {
  max-width: 90%;
  padding: 8px 12px;
  border-radius: 8px;
  font-size: 13px;
  line-height: 1.6;
  white-space: pre-wrap;
  word-break: break-word;
}
.message.user .msg-content {
  background: #1f2d40;
  color: #c9d1d9;
}
.message.assistant .msg-content {
  background: #21262d;
  color: #c9d1d9;
}

.input-row {
  display: flex;
  gap: 6px;
  align-items: flex-end;
  padding-top: 8px;
  border-top: 1px solid #30363d;
}

.input-row :deep(textarea) {
  flex: 1;
  font-size: 13px;
}

.panel-placeholder {
  color: #8b949e;
  font-size: 13px;
  text-align: center;
  padding: 40px 20px;
}
</style>
