<script setup>
import { ref } from 'vue'
import { RobotOutlined } from '@ant-design/icons-vue'
import Sidebar from './Sidebar.vue'
import TabBar from './TabBar.vue'
import StatusBar from './StatusBar.vue'
import TerminalTab from '@/components/terminal/TerminalTab.vue'
import AiAssistant from '@/components/ai/AiAssistant.vue'
import { useAiStore } from '@/stores/ai'

const sidebarCollapsed = ref(false)
const aiStore = useAiStore()
</script>

<template>
  <a-layout class="app-layout">
    <!-- 左侧栏 -->
    <a-layout-sider
      v-model:collapsed="sidebarCollapsed"
      :width="240"
      :collapsed-width="48"
      collapsible
      :trigger="null"
      class="app-sider"
    >
      <Sidebar :collapsed="sidebarCollapsed" @toggle="sidebarCollapsed = !sidebarCollapsed" />
    </a-layout-sider>

    <!-- 右侧主体 -->
    <a-layout class="app-main">
      <!-- 标签栏 -->
      <TabBar />

      <!-- 内容区域（终端/SFTP 等） -->
      <a-layout-content class="app-content">
        <TerminalTab />
      </a-layout-content>

      <!-- 状态栏 -->
      <StatusBar />
    </a-layout>
  </a-layout>

  <!-- AI 助手抽屉 -->
  <AiAssistant />

  <!-- AI 悬浮按钮 -->
  <a-float-button
    tooltip="AI 助手"
    :style="{ bottom: '40px' }"
    @click="aiStore.open()"
  >
    <template #icon><RobotOutlined /></template>
  </a-float-button>
</template>

<style scoped>
.app-layout {
  width: 100vw;
  height: 100vh;
  overflow: hidden;
}

.app-sider {
  background: #161b22 !important;
  border-right: 1px solid #30363d;
  overflow: hidden;
}

.app-main {
  display: flex;
  flex-direction: column;
  background: #0d1117;
}

.app-content {
  flex: 1;
  overflow: hidden;
  position: relative;
}
</style>
