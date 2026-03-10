<template>
  <div class="mouse-control">
    <h2>鼠标控制</h2>

    <div class="sync-mode-section">
      <button
        @click="toggleSyncMode"
        :class="['sync-mode-btn', { active: syncMode }]"
      >
        {{ syncMode ? '退出同步模式' : '进入同步模式' }}
      </button>
      <div v-if="syncMode" class="sync-status">
        <span class="sync-indicator"></span>
        <span>同步模式已启用 - 移动鼠标即可控制</span>
      </div>
    </div>

    <div v-if="syncMode" class="sync-overlay">
      <div class="sync-log-container">
        <div class="sync-log-title">鼠标同步模式</div>
        <div class="sync-log-list">
          <div v-if="mouseLogHistory.length === 0" class="sync-log-item" style="justify-content: center; color: #64748b;">
            等待鼠标操作...
          </div>
          <div v-for="(log, index) in mouseLogHistory" :key="index" class="sync-log-item">
            <span class="sync-log-time">{{ log.time }}</span>
            <span class="sync-log-action mouse">{{ log.message }}</span>
          </div>
        </div>
      </div>
    </div>

    <div class="section">
      <h3>鼠标移动</h3>
      <div class="mouse-pad">
        <div class="direction-pad">
          <button @click="moveMouse(0, -10)" class="direction-btn up">↑</button>
          <div class="middle-row">
            <button @click="moveMouse(-10, 0)" class="direction-btn left">←</button>
            <div class="center"></div>
            <button @click="moveMouse(10, 0)" class="direction-btn right">→</button>
          </div>
          <button @click="moveMouse(0, 10)" class="direction-btn down">↓</button>
        </div>
      </div>
      <div class="move-controls">
        <div class="control-group">
          <label>X 轴移动量:</label>
          <input v-model.number="moveX" type="number" min="-127" max="127" />
        </div>
        <div class="control-group">
          <label>Y 轴移动量:</label>
          <input v-model.number="moveY" type="number" min="-127" max="127" />
        </div>
        <button @click="moveMouse(moveX, moveY)" class="move-btn">移动</button>
      </div>
    </div>

    <div class="section">
      <h3>鼠标按钮</h3>
      <div class="mouse-buttons">
        <button
          v-for="button in mouseButtons"
          :key="button.key"
          @click="clickButton(button.key)"
          class="mouse-btn"
          :class="button.key"
        >
          {{ button.label }}
        </button>
      </div>
    </div>

    <div class="section">
      <h3>按钮控制</h3>
      <div class="button-controls">
        <button
          v-for="button in mouseButtons"
          :key="button.key"
          @mousedown="pressButton(button.key)"
          @mouseup="releaseButton(button.key)"
          @mouseleave="releaseButton(button.key)"
          class="control-btn"
          :class="[button.key, { active: pressedButtons.includes(button.key) }]"
        >
          {{ button.label }} 按住
        </button>
      </div>
    </div>

    <div class="section">
      <h3>滚轮控制</h3>
      <div class="scroll-controls">
        <button @click="scroll(-1)" class="scroll-btn up">↑ 向上滚动</button>
        <div class="scroll-value">
          <label>滚动量:</label>
          <input v-model.number="scrollDelta" type="number" min="-127" max="127" />
        </div>
        <button @click="scroll(scrollDelta)" class="scroll-btn">滚动</button>
        <button @click="scroll(1)" class="scroll-btn down">↓ 向下滚动</button>
      </div>
    </div>

    <div class="section">
      <h3>快捷操作</h3>
      <div class="quick-actions">
        <button @click="quickAction('double-click')" class="quick-btn">双击左键</button>
        <button @click="quickAction('drag-start')" class="quick-btn">开始拖拽</button>
        <button @click="quickAction('drag-end')" class="quick-btn">结束拖拽</button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, onUnmounted } from 'vue'
import { useWebSocket } from '../composables/useWebSocket'

const { send } = useWebSocket()

const moveX = ref(10)
const moveY = ref(10)
const scrollDelta = ref(1)
const pressedButtons = ref([])
const syncMode = ref(false)
const mouseLogHistory = ref([])

let lastMouseX = 0
let lastMouseY = 0
let isCapturing = false

const mouseButtons = [
  { label: '左键', key: 'left' },
  { label: '右键', key: 'right' },
  { label: '中键', key: 'middle' }
]

const toggleSyncMode = () => {
  syncMode.value = !syncMode.value
  if (syncMode.value) {
    document.body.style.cursor = 'crosshair'
    document.addEventListener('mousemove', handleMouseMove)
    document.addEventListener('mousedown', handleMouseDown)
    document.addEventListener('mouseup', handleMouseUp)
    document.addEventListener('wheel', handleWheel, { passive: false })
    document.addEventListener('contextmenu', handleContextMenu)
    document.addEventListener('keydown', handleKeyDown)
    clearMouseLog()
  } else {
    document.body.style.cursor = 'default'
    document.removeEventListener('mousemove', handleMouseMove)
    document.removeEventListener('mousedown', handleMouseDown)
    document.removeEventListener('mouseup', handleMouseUp)
    document.removeEventListener('wheel', handleWheel)
    document.removeEventListener('contextmenu', handleContextMenu)
    document.removeEventListener('keydown', handleKeyDown)
    isCapturing = false
  }
}

const addMouseLog = (message) => {
  const time = new Date().toLocaleTimeString('zh-CN', { hour12: false })
  mouseLogHistory.value.unshift({ time, message })
  
  if (mouseLogHistory.value.length > 50) {
    mouseLogHistory.value.pop()
  }
}

const clearMouseLog = () => {
  mouseLogHistory.value = []
}

const handleMouseMove = (event) => {
  if (!isCapturing) {
    lastMouseX = event.clientX
    lastMouseY = event.clientY
    isCapturing = true
    return
  }

  const deltaX = event.clientX - lastMouseX
  const deltaY = event.clientY - lastMouseY

  if (Math.abs(deltaX) > 0 || Math.abs(deltaY) > 0) {
    const clampedX = Math.max(-127, Math.min(127, deltaX))
    const clampedY = Math.max(-127, Math.min(127, deltaY))
    
    send('mouse.move', { x: clampedX, y: clampedY })
    addMouseLog(`移动: X=${clampedX}, Y=${clampedY}`)
    
    lastMouseX = event.clientX
    lastMouseY = event.clientY
  }
}

const handleMouseDown = (event) => {
  event.preventDefault()
  let button = null
  
  switch (event.button) {
    case 0:
      button = 'left'
      break
    case 1:
      button = 'middle'
      break
    case 2:
      button = 'right'
      break
  }
  
  if (button) {
    send('mouse.press-button', { button })
    addMouseLog(`按下: ${button}`)
  }
}

const handleMouseUp = (event) => {
  event.preventDefault()
  let button = null
  
  switch (event.button) {
    case 0:
      button = 'left'
      break
    case 1:
      button = 'middle'
      break
    case 2:
      button = 'right'
      break
  }
  
  if (button) {
    send('mouse.release-button', { button })
    addMouseLog(`释放: ${button}`)
  }
}

const handleWheel = (event) => {
  event.preventDefault()
  const delta = event.deltaY > 0 ? 1 : -1
  send('mouse.scroll', { delta })
  addMouseLog(`滚动: ${delta > 0 ? '向下' : '向上'}`)
}

const handleContextMenu = (event) => {
  event.preventDefault()
}

const handleKeyDown = (event) => {
  if (event.key === 'Escape' || event.key === 'Esc') {
    event.preventDefault()
    toggleSyncMode()
  } else {
    event.preventDefault()
  }
}

const moveMouse = (x, y) => {
  send('mouse.move', { x, y })
}

const clickButton = (button) => {
  send('mouse.click', { button })
}

const pressButton = (button) => {
  if (!pressedButtons.value.includes(button)) {
    pressedButtons.value.push(button)
    send('mouse.press-button', { button })
  }
}

const releaseButton = (button) => {
  const index = pressedButtons.value.indexOf(button)
  if (index > -1) {
    pressedButtons.value.splice(index, 1)
    send('mouse.release-button', { button })
  }
}

const scroll = (delta) => {
  send('mouse.scroll', { delta })
}

const quickAction = (action) => {
  switch (action) {
    case 'double-click':
      send('mouse.click', { button: 'left' })
      setTimeout(() => {
        send('mouse.click', { button: 'left' })
      }, 100)
      break
    case 'drag-start':
      send('mouse.press-button', { button: 'left' })
      break
    case 'drag-end':
      send('mouse.release-button', { button: 'left' })
      break
  }
}

onUnmounted(() => {
  if (syncMode.value) {
    document.body.style.cursor = 'default'
    document.removeEventListener('mousemove', handleMouseMove)
    document.removeEventListener('mousedown', handleMouseDown)
    document.removeEventListener('mouseup', handleMouseUp)
    document.removeEventListener('wheel', handleWheel)
    document.removeEventListener('contextmenu', handleContextMenu)
  }
})
</script>

<style scoped>
.mouse-control {
  padding: 20px;
}

.mouse-control h2 {
  margin-bottom: 20px;
  color: #333;
}

.sync-mode-section {
  margin-bottom: 30px;
  padding: 20px;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  border-radius: 12px;
  box-shadow: 0 4px 12px rgba(102, 126, 234, 0.3);
}

.sync-mode-btn {
  width: 100%;
  padding: 16px 32px;
  border: 3px solid white;
  background: rgba(255, 255, 255, 0.2);
  color: white;
  border-radius: 8px;
  cursor: pointer;
  font-size: 18px;
  font-weight: 600;
  transition: all 0.3s;
  backdrop-filter: blur(10px);
}

.sync-mode-btn:hover {
  background: rgba(255, 255, 255, 0.3);
  transform: translateY(-2px);
  box-shadow: 0 6px 16px rgba(0, 0, 0, 0.2);
}

.sync-mode-btn.active {
  background: rgba(255, 255, 255, 0.9);
  color: #667eea;
  border-color: white;
}

.sync-status {
  margin-top: 15px;
  display: flex;
  align-items: center;
  gap: 10px;
  color: white;
  font-size: 14px;
  font-weight: 500;
}

.sync-indicator {
  width: 12px;
  height: 12px;
  border-radius: 50%;
  background: #00c851;
  animation: pulse 1.5s ease-in-out infinite;
}

@keyframes pulse {
  0%, 100% {
    opacity: 1;
    transform: scale(1);
  }
  50% {
    opacity: 0.7;
    transform: scale(1.2);
  }
}

.sync-overlay {
  position: fixed;
  top: 0;
  left: 0;
  width: 100%;
  height: 100%;
  background: #1a1a2e;
  z-index: 9999;
  overflow-y: auto;
  padding: 20px;
}

.sync-log-container {
  max-width: 800px;
  margin: 0 auto;
  padding: 20px;
}

.sync-log-title {
  color: #ffffff;
  font-size: 24px;
  font-weight: 600;
  margin-bottom: 20px;
  text-align: center;
}

.sync-log-list {
  background: #16213e;
  border-radius: 12px;
  padding: 20px;
  max-height: 60vh;
  overflow-y: auto;
}

.sync-log-item {
  color: #e2e8f0;
  padding: 10px 15px;
  border-bottom: 1px solid #0f3460;
  font-size: 14px;
  display: flex;
  align-items: center;
  gap: 10px;
}

.sync-log-item:last-child {
  border-bottom: none;
}

.sync-log-time {
  color: #64748b;
  font-size: 12px;
  min-width: 80px;
}

.sync-log-action {
  flex: 1;
  font-weight: 500;
}

.sync-log-action.mouse {
  color: #60a5fa;
}

.sync-message {
  position: fixed;
  top: 50%;
  left: 50%;
  transform: translate(-50%, -50%);
  background: rgba(255, 255, 255, 0.95);
  padding: 30px 50px;
  border-radius: 12px;
  text-align: center;
  z-index: 10000;
  box-shadow: 0 8px 32px rgba(0, 0, 0, 0.3);
}

.sync-message h2 {
  margin: 0 0 15px 0;
  color: #667eea;
  font-size: 24px;
}

.sync-message p {
  margin: 0;
  color: #666;
  font-size: 16px;
}

.sync-message .esc-hint {
  margin-top: 15px;
  padding: 10px 20px;
  background: #667eea;
  color: white;
  border-radius: 6px;
  font-weight: 600;
  display: inline-block;
}

.section {
  margin-bottom: 30px;
}

.section h3 {
  margin-bottom: 15px;
  color: #666;
  font-size: 16px;
}

.mouse-pad {
  display: flex;
  justify-content: center;
  margin-bottom: 20px;
}

.direction-pad {
  display: grid;
  grid-template-columns: repeat(3, 60px);
  grid-template-rows: repeat(3, 60px);
  gap: 5px;
}

.direction-btn {
  width: 60px;
  height: 60px;
  border: 2px solid #ddd;
  background: white;
  border-radius: 8px;
  cursor: pointer;
  font-size: 24px;
  font-weight: bold;
  color: #666;
  transition: all 0.2s;
  display: flex;
  align-items: center;
  justify-content: center;
}

.direction-btn:hover {
  background: #667eea;
  color: white;
  border-color: #667eea;
  transform: scale(1.05);
}

.direction-btn:active {
  transform: scale(0.95);
}

.direction-btn.up {
  grid-column: 2;
  grid-row: 1;
}

.direction-btn.down {
  grid-column: 2;
  grid-row: 3;
}

.direction-btn.left {
  grid-column: 1;
  grid-row: 2;
}

.direction-btn.right {
  grid-column: 3;
  grid-row: 2;
}

.middle-row {
  grid-column: 2;
  grid-row: 2;
  display: flex;
  flex-direction: column;
  justify-content: space-between;
}

.center {
  width: 60px;
  height: 60px;
  border-radius: 50%;
  background: #f0f0f0;
}

.move-controls {
  display: flex;
  flex-wrap: wrap;
  gap: 15px;
  align-items: center;
}

.control-group {
  display: flex;
  align-items: center;
  gap: 10px;
}

.control-group label {
  font-size: 14px;
  color: #666;
}

.control-group input {
  width: 80px;
  padding: 8px;
  border: 1px solid #ddd;
  border-radius: 4px;
  font-size: 14px;
}

.move-btn {
  padding: 8px 20px;
  background: #667eea;
  color: white;
  border: none;
  border-radius: 4px;
  cursor: pointer;
  font-size: 14px;
  font-weight: 500;
  transition: all 0.2s;
}

.move-btn:hover {
  background: #5568d3;
}

.mouse-buttons {
  display: flex;
  gap: 15px;
  justify-content: center;
}

.mouse-btn {
  padding: 20px 40px;
  border: 2px solid #ddd;
  background: white;
  border-radius: 8px;
  cursor: pointer;
  font-size: 16px;
  font-weight: 500;
  color: #666;
  transition: all 0.2s;
  min-width: 120px;
}

.mouse-btn:hover {
  transform: translateY(-2px);
  box-shadow: 0 4px 8px rgba(0, 0, 0, 0.1);
}

.mouse-btn.left:hover {
  background: #667eea;
  color: white;
  border-color: #667eea;
}

.mouse-btn.right:hover {
  background: #ff4444;
  color: white;
  border-color: #ff4444;
}

.mouse-btn.middle:hover {
  background: #ffbb33;
  color: white;
  border-color: #ffbb33;
}

.button-controls {
  display: flex;
  gap: 15px;
  justify-content: center;
}

.control-btn {
  padding: 15px 30px;
  border: 2px solid #ddd;
  background: white;
  border-radius: 8px;
  cursor: pointer;
  font-size: 14px;
  font-weight: 500;
  color: #666;
  transition: all 0.2s;
  min-width: 100px;
}

.control-btn:hover {
  border-color: #667eea;
}

.control-btn.active {
  background: #667eea;
  color: white;
  border-color: #667eea;
}

.scroll-controls {
  display: flex;
  flex-wrap: wrap;
  gap: 15px;
  align-items: center;
  justify-content: center;
}

.scroll-btn {
  padding: 10px 20px;
  border: 1px solid #ddd;
  background: white;
  border-radius: 4px;
  cursor: pointer;
  font-size: 14px;
  font-weight: 500;
  color: #666;
  transition: all 0.2s;
}

.scroll-btn:hover {
  background: #667eea;
  color: white;
  border-color: #667eea;
}

.scroll-value {
  display: flex;
  align-items: center;
  gap: 10px;
}

.scroll-value label {
  font-size: 14px;
  color: #666;
}

.scroll-value input {
  width: 80px;
  padding: 8px;
  border: 1px solid #ddd;
  border-radius: 4px;
  font-size: 14px;
}

.quick-actions {
  display: flex;
  gap: 15px;
  justify-content: center;
}

.quick-btn {
  padding: 12px 24px;
  border: 1px solid #ddd;
  background: white;
  border-radius: 6px;
  cursor: pointer;
  font-size: 14px;
  font-weight: 500;
  color: #666;
  transition: all 0.2s;
}

.quick-btn:hover {
  background: #667eea;
  color: white;
  border-color: #667eea;
}
</style>
