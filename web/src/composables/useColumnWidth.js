// 表格列宽持久化 composable。
// 配合 Element Plus 原生表头拖拽（el-table 需开启 border）：
//  - 拖拽结束触发 header-dragend，按「列序号」记录新宽度到 localStorage；
//  - 表格挂载（列注册完成）后，读取本地宽度写回列的 width/realWidth 并 doLayout。
// 用列序号作 key，避免 i18n 文案变化 / 无 property 的插槽列（操作列等）导致键不稳。
import { ref, onMounted, nextTick } from 'vue'

export function useColumnWidth(tableRef, storageKey) {
  const KEY = `raspro_colw_${storageKey}`
  let saved = {}
  try { saved = JSON.parse(localStorage.getItem(KEY) || '{}') || {} } catch { saved = {} }

  function storeColumns() {
    return tableRef.value?.store?.states?.columns?.value || []
  }

  function apply() {
    const cols = storeColumns()
    if (!cols.length) return false
    let changed = false
    cols.forEach((c, i) => {
      const w = saved[i]
      if (typeof w === 'number' && w > 0) { c.width = c.realWidth = w; changed = true }
    })
    if (changed) nextTick(() => tableRef.value?.doLayout?.())
    return changed
  }

  function onHeaderDragend(newWidth, _oldWidth, column) {
    const cols = storeColumns()
    const idx = cols.indexOf(column)
    if (idx < 0) return
    saved[idx] = Math.round(newWidth)
    try { localStorage.setItem(KEY, JSON.stringify(saved)) } catch { /* 隐私模式忽略 */ }
  }

  onMounted(() => {
    // 列在子组件挂载时注册，nextTick 后一般就绪；再兜底一帧
    nextTick(() => { if (!apply()) setTimeout(apply, 60) })
  })

  return { onHeaderDragend, apply }
}
