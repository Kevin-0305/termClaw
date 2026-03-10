<script setup>
import { computed } from 'vue'
import { PlusOutlined, FolderOutlined, ApiOutlined, EditOutlined, DeleteOutlined, LinkOutlined } from '@ant-design/icons-vue'
import { useConnectionStore } from '@/stores/connection'
import { useSessionStore } from '@/stores/session'

const connectionStore = useConnectionStore()
const sessionStore = useSessionStore()

const treeData = computed(() => connectionStore.tree)

// 双击打开终端 Tab
function onDblClick(node) {
  if (node.type !== 'connection') return
  // TODO: 调用 Go 端 OpenSSHSession
  const id = crypto.randomUUID()
  sessionStore.addTab({
    id,
    connectionId: node.id,
    title: node.name,
    type: node.protocol || 'ssh',
    status: 'connecting',
  })
}
</script>

<template>
  <div class="connection-tree">
    <!-- 工具栏 -->
    <div class="tree-toolbar">
      <a-tooltip title="新建连接">
        <a-button type="text" size="small" :icon="h(PlusOutlined)" />
      </a-tooltip>
      <a-tooltip title="新建分组">
        <a-button type="text" size="small" :icon="h(FolderOutlined)" />
      </a-tooltip>
      <a-input
        size="small"
        placeholder="搜索连接…"
        allow-clear
        class="search-input"
      />
    </div>

    <!-- 连接树 -->
    <a-tree
      v-if="treeData.length"
      :tree-data="treeData"
      :field-names="{ key: 'id', title: 'name', children: 'children' }"
      block-node
      @dbl-click="(_, { node }) => onDblClick(node)"
    >
      <template #title="{ name, type, status }">
        <span class="tree-node">
          <ApiOutlined v-if="type === 'connection'" class="node-icon conn" />
          <FolderOutlined v-else class="node-icon folder" />
          <span class="node-name">{{ name }}</span>
          <span v-if="type === 'connection'" class="node-status" :class="status || 'offline'" />
        </span>
      </template>
    </a-tree>

    <!-- 空状态 -->
    <div v-else class="empty-tip">
      <a-empty description="暂无连接" :image="null">
        <template #description>
          <span style="color: #8b949e; font-size: 12px;">点击 + 新建连接</span>
        </template>
      </a-empty>
    </div>
  </div>
</template>

<script>
import { h } from 'vue'
</script>

<style scoped>
.connection-tree {
  height: 100%;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.tree-toolbar {
  display: flex;
  align-items: center;
  gap: 4px;
  padding: 6px 8px;
  border-bottom: 1px solid #21262d;
  flex-shrink: 0;
}

.search-input {
  flex: 1;
  font-size: 12px;
}

.connection-tree :deep(.ant-tree) {
  background: transparent;
  color: #c9d1d9;
  font-size: 13px;
  padding: 4px;
  overflow-y: auto;
}

.connection-tree :deep(.ant-tree-node-content-wrapper:hover) {
  background: #21262d;
}

.connection-tree :deep(.ant-tree-node-selected) {
  background: #1f2d40 !important;
}

.tree-node {
  display: flex;
  align-items: center;
  gap: 6px;
  width: 100%;
}

.node-icon { font-size: 13px; flex-shrink: 0; }
.node-icon.conn { color: #58a6ff; }
.node-icon.folder { color: #e3b341; }

.node-name {
  flex: 1;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.node-status {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  flex-shrink: 0;
}
.node-status.connected { background: #3fb950; }
.node-status.offline   { background: #8b949e; }
.node-status.error     { background: #f85149; }

.empty-tip {
  padding: 30px 0;
}
</style>
