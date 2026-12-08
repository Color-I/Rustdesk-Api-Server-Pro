<template>
  <div class="mascot-layer" aria-hidden="true">
    <img class="mascot-img" :src="mascotUrl" alt="" draggable="false" decoding="async" fetchpriority="low" />
  </div>
</template>

<script setup>
// 右下角看板娘。
// 说明：这里刻意不做任何「无限循环动画」——人物层压在大量 backdrop-filter 卡片之上，
// 一旦逐帧位移，浏览器每帧都要重新计算它背后的模糊区域，表现为界面周期性地闪一下。
// 现在只保留一次性的淡入，之后完全静态，不再触发重绘。
import mascotUrl from '../assets/mascot.png'
</script>

<style scoped>
.mascot-layer {
  position: fixed;
  right: 8px;
  bottom: 0;
  z-index: 100;
  pointer-events: none;
  user-select: none;
  line-height: 0;
  /* 隔离成独立层，避免影响兄弟节点的绘制 */
  isolation: isolate;
}

.mascot-img {
  display: block;
  height: 46vh;
  max-height: 420px;
  min-height: 240px;
  width: auto;
  opacity: .95;
  /* 仅保留一次淡入（不是 infinite），动画结束后即静止 */
  animation: mascot-in .5s ease-out both;
}

@keyframes mascot-in {
  from { opacity: 0; }
  to { opacity: .95; }
}

@media (max-width: 1100px) {
  .mascot-img { height: 34vh; opacity: .7; animation: none; }
}

@media (max-width: 768px) {
  .mascot-layer { display: none; }
}
</style>
