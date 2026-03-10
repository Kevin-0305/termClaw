import { defineStore } from 'pinia'
import { ref, computed } from 'vue'

export const useConnectionStore = defineStore('connection', () => {
  const groups = ref([])
  const connections = ref([])
  const selectedId = ref(null)

  const tree = computed(() => buildTree(groups.value, connections.value))

  function buildTree(groups, connections) {
    const groupMap = {}
    const root = []

    groups.forEach(g => {
      groupMap[g.id] = { ...g, type: 'group', children: [] }
    })
    groups.forEach(g => {
      if (g.parentId && groupMap[g.parentId]) {
        groupMap[g.parentId].children.push(groupMap[g.id])
      } else {
        root.push(groupMap[g.id])
      }
    })
    connections.forEach(c => {
      const item = { ...c, type: 'connection', isLeaf: true }
      if (c.groupId && groupMap[c.groupId]) {
        groupMap[c.groupId].children.push(item)
      } else {
        root.push(item)
      }
    })
    return root
  }

  function setTree(data) {
    groups.value = data.groups || []
    connections.value = data.connections || []
  }

  return { groups, connections, selectedId, tree, setTree }
})
