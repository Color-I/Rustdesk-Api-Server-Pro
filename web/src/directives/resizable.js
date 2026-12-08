// el-table 列宽拖拽指令：给普通列表头加拖拽手柄，拖动时同步表头/表体 col 宽度。
// fixed 列（如右侧操作列）由 Element Plus 单独渲染表，跳过以免错位。

function setup(el) {
  const headerTable = el.querySelector('.el-table__header-wrapper table')
  const bodyTable = el.querySelector('.el-table__body-wrapper table')
  if (!headerTable || !bodyTable) return

  const ths = headerTable.querySelectorAll('thead th')
  if (!ths.length) return
  const hCols = headerTable.querySelector('colgroup')?.querySelectorAll('col')
  const bCols = bodyTable.querySelector('colgroup')?.querySelectorAll('col')
  if (!hCols || !bCols) return

  // 右侧固定列数量：主表尾部这些列是 fixed 占位，跳过
  const fixedRight = el.querySelector('.el-table__fixed-right table')
  const skipTail = fixedRight ? fixedRight.querySelectorAll('thead th').length : 0
  const limit = Math.max(0, ths.length - skipTail)

  for (let i = 0; i < limit; i++) {
    const th = ths[i]
    if (th.querySelector('.col-resize-handle')) continue
    if (th.classList.contains('el-table-column--selection')) continue

    const handle = document.createElement('div')
    handle.className = 'col-resize-handle'
    handle.title = '拖动调整列宽'
    th.appendChild(handle)

    handle.addEventListener('mousedown', (e) => {
      e.preventDefault()
      e.stopPropagation()
      const startX = e.clientX
      const hCol = hCols[i]
      const bCol = bCols[i]
      const startW = parseFloat(hCol?.style.width) || th.getBoundingClientRect().width || 80
      document.body.style.cursor = 'col-resize'
      document.body.style.userSelect = 'none'

      const move = (ev) => {
        const w = Math.max(40, Math.round(startW + ev.clientX - startX))
        if (hCol) hCol.style.width = w + 'px'
        if (bCol) bCol.style.width = w + 'px'
      }
      const up = () => {
        document.removeEventListener('mousemove', move)
        document.removeEventListener('mouseup', up)
        document.body.style.cursor = ''
        document.body.style.userSelect = ''
      }
      document.addEventListener('mousemove', move)
      document.addEventListener('mouseup', up)
    })
  }
}

export const resizable = {
  mounted(el) {
    el.__resizeInitTimer = setTimeout(() => setup(el), 150)
  },
  updated(el) {
    // 数据刷新后 Element Plus 可能重建 colgroup，重扫一遍（幂等）
    clearTimeout(el.__resizeUpdateTimer)
    el.__resizeUpdateTimer = setTimeout(() => setup(el), 60)
  },
  beforeUnmount(el) {
    clearTimeout(el.__resizeInitTimer)
    clearTimeout(el.__resizeUpdateTimer)
  }
}
