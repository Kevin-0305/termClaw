<script setup>
import { ref } from 'vue'
import {
  ApiOutlined,
  CodeOutlined,
  HistoryOutlined,
  SettingOutlined,
  MenuFoldOutlined,
  MenuUnfoldOutlined,
} from '@ant-design/icons-vue'
import ConnectionTree from '@/components/connection/ConnectionTree.vue'

const props = defineProps({
  collapsed: Boolean
})

const emit = defineEmits(['toggle'])

const activeNav = ref('connections')

const navItems = [
  { key: 'connections', icon: ApiOutlined, title: '连接' },
  { key: 'snippets',    icon: CodeOutlined, title: '脚本' },
  { key: 'history',    icon: HistoryOutlined, title: '历史' },
]
</script>

<template>
  <div class="sidebar">
    <!-- Logo / 折叠按钮 -->
    <div class="sidebar-header">
      <span v-if="!collapsed" class="app-name">termClaw</span>
      <component
        :is="collapsed ? MenuUnfoldOutlined : MenuFoldOutlined"
        class="toggle-btn"
        @click="emit('toggle')"
      />
    </div>

    <!-- 导航图标栏 -->
    <div class="nav-icons">
      <a-tooltip
        v-for="item in navItems"
        :key="item.key"
        :title="collapsed ? item.title : ''"
        placement="right"
      >
        <div
          class="nav-item"
          :class="{ active: activeNav === item.key }"
          @click="activeNav = item.key"
        >
          <component :is="item.icon" />
          <span v-if="!collapsed" class="nav-label">{{ item.title }}</span>
        </div>
      </a-tooltip>
    </div>

    <!-- 内容面板 -->
    <div class="sidebar-content">
      <ConnectionTree v-if="activeNav === 'connections'" />
      <div v-else-if="activeNav === 'snippets'" class="placeholder">脚本库（开发中）</div>
      <div v-else-if="activeNav === 'history'" class="placeholder">历史记录（开发中）</div>
    </div>

    <!-- 底部设置按钮 -->
    <div class="sidebar-footer">
      <a-tooltip title="设置" placement="right">
        <div class="nav-item">
          <SettingOutlined />
          <span v-if="!collapsed" class="nav-label">设置</span>
        </div>
      </a-tooltip>
    </div>
  </div>
</template>

<style scoped>
.sidebar {
  display: flex;
  flex-direction: column;
  height: 100%;
  user-select: none;
}

.sidebar-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 12px 12px;
  border-bottom: 1px solid #30363d;
  height: 48px;
  flex-shrink: 0;
}

.app-name {
  font-weight: 700;
  font-size: 15px;
  color: #58a6ff;
  letter-spacing: 0.5px;
}

.toggle-btn {
  cursor: pointer;
  color: #8b949e;
  font-size: 16px;
  transition: color 0.2s;
}
.toggle-btn:hover { color: #c9d1d9; }

.nav-icons {
  padding: 8px 0;
  border-bottom: 1px solid #30363d;
  flex-shrink: 0;
}

.nav-item {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 14px;
  cursor: pointer;
  color: #8b949e;
  font-size: 13px;
  transition: all 0.15s;
  border-radius: 4px;
  margin: 1px 6px;
}
.nav-item:hover { background: #21262d; color: #c9d1d9; }
.nav-item.active { background: #1f2d40; color: #58a6ff; }
.nav-item :deep(svg) { font-size: 16px; flex-shrink: 0; }

.nav-label { font-size: 13px; }

.sidebar-content {
  flex: 1;
  overflow: hidden;
}

.placeholder {
  color: #8b949e;
  font-size: 12px;
  padding: 20px 14px;
  text-align: center;
}

.sidebar-footer {
  border-top: 1px solid #30363d;
  padding: 6px 0;
  flex-shrink: 0;
}
</style>
