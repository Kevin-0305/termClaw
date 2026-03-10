<script setup>
import { ref, onMounted, onUnmounted, watch } from 'vue'
import { Terminal } from '@xterm/xterm'
import { FitAddon } from '@xterm/addon-fit'
import { WebLinksAddon } from '@xterm/addon-web-links'
import { SearchAddon } from '@xterm/addon-search'
import { EventsOn, EventsOff } from '../../../wailsjs/runtime/runtime.js'
import { WriteToSession, ResizeSession } from '../../../wailsjs/go/main/App'
import '@xterm/xterm/css/xterm.css'

const props = defineProps({
  sessionId: {
    type: String,
    required: true
  }
})

const emit = defineEmits(['ai-explain'])

const xtermEl = ref(null)
const showSearch = ref(false)
const searchText = ref('')

let terminal = null
let fitAddon = null
let searchAddon = null
let observer = null

// 终端暗色主题
const darkTheme = {
  background:          '#0d1117',
  foreground:          '#c9d1d9',
  cursor:              '#58a6ff',
  cursorAccent:        '#0d1117',
  selectionBackground: '#264f78',
  black:    '#21222c', brightBlack:    '#6272a4',
  red:      '#ff5555', brightRed:      '#ff6e6e',
  green:    '#50fa7b', brightGreen:    '#69ff94',
  yellow:   '#f1fa8c', brightYellow:   '#ffffa5',
  blue:     '#58a6ff', brightBlue:     '#d6acff',
  magenta:  '#ff79c6', brightMagenta:  '#ff92df',
  cyan:     '#8be9fd', brightCyan:     '#a4ffff',
  white:    '#f8f8f2', brightWhite:    '#ffffff',
}

onMounted(() => {
  terminal = new Terminal({
    fontFamily: 'JetBrains Mono, Consolas, "Courier New", monospace',
    fontSize: 14,
    lineHeight: 1.2,
    theme: darkTheme,
    cursorBlink: true,
    scrollback: 5000,
    allowProposedApi: true,
  })

  fitAddon = new FitAddon()
  searchAddon = new SearchAddon()

  terminal.loadAddon(fitAddon)
  terminal.loadAddon(searchAddon)
  terminal.loadAddon(new WebLinksAddon())

  terminal.open(xtermEl.value)
  fitAddon.fit()

  // 监听 Go 端推送的终端输出
  EventsOn('terminal:output', ({ sessionId, data }) => {
    if (sessionId === props.sessionId) {
      terminal.write(data)
    }
  })

  // 键盘输入 → 发送给 Go 端
  terminal.onData(data => {
    WriteToSession(props.sessionId, data).catch(err => console.error('write error:', err))
  })

  // 终端大小变化 → 通知 Go 端
  terminal.onResize(({ cols, rows }) => {
    ResizeSession(props.sessionId, cols, rows).catch(() => {})
  })

  // ResizeObserver 自适应容器大小
  observer = new ResizeObserver(() => fitAddon.fit())
  observer.observe(xtermEl.value)
})

onUnmounted(() => {
  EventsOff('terminal:output')
  observer?.disconnect()
  terminal?.dispose()
})

// 搜索
watch(searchText, (val) => {
  if (val) {
    searchAddon.findNext(val, { incremental: true })
  } else {
    searchAddon.clearDecorations()
  }
})

// 快捷键 Ctrl+F 打开搜索
function onKeydown(e) {
  if ((e.ctrlKey || e.metaKey) && e.key === 'f') {
    e.preventDefault()
    showSearch.value = !showSearch.value
  }
}
</script>

<template>
  <div class="terminal-pane" @keydown.capture="onKeydown" tabindex="-1">
    <div ref="xtermEl" class="xterm-wrapper" />

    <!-- 搜索栏 -->
    <transition name="fade">
      <div v-show="showSearch" class="terminal-search">
        <a-input
          v-model:value="searchText"
          size="small"
          placeholder="搜索…"
          allow-clear
          @pressEnter="() => searchAddon?.findNext(searchText)"
          style="width: 200px"
        />
        <a-button size="small" @click="showSearch = false">关闭</a-button>
      </div>
    </transition>
  </div>
</template>

<style scoped>
.terminal-pane {
  width: 100%;
  height: 100%;
  position: relative;
  background: #0d1117;
  overflow: hidden;
}

.xterm-wrapper {
  width: 100%;
  height: 100%;
  padding: 4px;
}

.xterm-wrapper :deep(.xterm) {
  height: 100%;
}

.terminal-search {
  position: absolute;
  top: 8px;
  right: 12px;
  display: flex;
  gap: 6px;
  align-items: center;
  background: #21262d;
  padding: 4px 8px;
  border-radius: 6px;
  border: 1px solid #30363d;
  z-index: 100;
}

.fade-enter-active,
.fade-leave-active {
  transition: opacity 0.15s;
}
.fade-enter-from,
.fade-leave-to {
  opacity: 0;
}
</style>
