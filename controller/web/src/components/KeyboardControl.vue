<template>
  <div class="keyboard-control">
    <h2>键盘控制</h2>

    <div class="sync-mode-section">
      <button
        @click="toggleKeyboardSyncMode"
        :class="['sync-mode-btn', { active: keyboardSyncMode }]"
      >
        {{ keyboardSyncMode ? '退出同步模式' : '进入同步模式' }}
      </button>
      <div v-if="keyboardSyncMode" class="sync-status">
        <span class="sync-indicator"></span>
        <span>同步模式已启用 - 按键将发送到设备</span>
      </div>
    </div>

    <div v-if="keyboardSyncMode" class="sync-overlay">
      <div class="sync-log-container">
        <div class="sync-log-title">键盘同步模式</div>
        <div class="sync-log-list">
          <div v-if="keyboardLogHistory.length === 0" class="sync-log-item" style="justify-content: center; color: #64748b;">
            等待键盘操作...
          </div>
          <div v-for="(log, index) in keyboardLogHistory" :key="index" class="sync-log-item">
            <span class="sync-log-time">{{ log.time }}</span>
            <span class="sync-log-action keyboard">按键: {{ log.key }}</span>
          </div>
        </div>
      </div>
    </div>

    <div class="section">
      <h3>快捷按键</h3>
      <div class="quick-keys">
        <button v-for="key in quickKeys" :key="key.label" @click="sendKeyStroke(key.key)" class="key-btn">
          {{ key.label }}
        </button>
      </div>
    </div>

    <div class="section">
      <h3>字母键</h3>
      <div class="keyboard-row">
        <button v-for="letter in letters" :key="letter" @click="sendKeyStroke(letter)" class="key-btn">
          {{ letter }}
        </button>
      </div>
    </div>

    <div class="section">
      <h3>数字键</h3>
      <div class="keyboard-row">
        <button v-for="num in numbers" :key="num" @click="sendKeyStroke(num)" class="key-btn">
          {{ num }}
        </button>
      </div>
    </div>

    <div class="section">
      <h3>功能键</h3>
      <div class="keyboard-row">
        <button v-for="key in functionKeys" :key="key.label" @click="sendKeyStroke(key.key)" class="key-btn">
          {{ key.label }}
        </button>
      </div>
    </div>

    <div class="section">
      <h3>文本输入</h3>
      <div class="text-input">
        <input
          v-model="textInput"
          type="text"
          placeholder="输入要发送的文本"
          @keyup.enter="sendText"
        />
        <button @click="sendText" class="send-btn">发送</button>
      </div>
    </div>

    <div class="section">
      <h3>组合键</h3>
      <div class="modifier-keys">
        <button
          v-for="mod in modifiers"
          :key="mod.key"
          :class="['modifier-btn', { active: activeModifiers.includes(mod.key) }]"
          @click="toggleModifier(mod.key)"
        >
          {{ mod.label }}
        </button>
      </div>
    </div>

    <div class="section">
      <h3>操作</h3>
      <div class="actions">
        <button @click="releaseAll" class="action-btn release-all">释放所有按键</button>
      </div>
    </div>

    <div class="section">
      <h3>按键显示</h3>
      <div class="key-display">
        <div v-if="keyHistory.length === 0" class="key-display-empty">按键将显示在这里...</div>
        <div v-for="(key, index) in keyHistory" :key="index" class="key-item">
          {{ key }}
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, onUnmounted } from 'vue'
import { useWebSocket } from '../composables/useWebSocket'

const { send } = useWebSocket()

const textInput = ref('')
const activeModifiers = ref([])
const keyboardSyncMode = ref(false)
const keyHistory = ref([])
const keyboardLogHistory = ref([])

const quickKeys = [
  { label: 'Enter', key: 'ENTER' },
  { label: 'Space', key: 'SPACE' },
  { label: 'Esc', key: 'ESC' },
  { label: 'Tab', key: 'TAB' },
  { label: 'Backspace', key: 'BACKSPACE' }
]

const letters = [
  'Q', 'W', 'E', 'R', 'T', 'Y', 'U', 'I', 'O', 'P',
  'A', 'S', 'D', 'F', 'G', 'H', 'J', 'K', 'L',
  'Z', 'X', 'C', 'V', 'B', 'N', 'M'
]

const numbers = ['1', '2', '3', '4', '5', '6', '7', '8', '9', '0']

const functionKeys = [
  { label: 'F1', key: 'F1' },
  { label: 'F2', key: 'F2' },
  { label: 'F3', key: 'F3' },
  { label: 'F4', key: 'F4' },
  { label: 'F5', key: 'F5' },
  { label: 'F6', key: 'F6' },
  { label: 'F7', key: 'F7' },
  { label: 'F8', key: 'F8' },
  { label: 'F9', key: 'F9' },
  { label: 'F10', key: 'F10' },
  { label: 'F11', key: 'F11' },
  { label: 'F12', key: 'F12' }
]

const modifiers = [
  { label: 'Ctrl', key: 'ctrl' },
  { label: 'Shift', key: 'shift' },
  { label: 'Alt', key: 'alt' },
  { label: 'Win', key: 'win' }
]

const toggleKeyboardSyncMode = () => {
  keyboardSyncMode.value = !keyboardSyncMode.value
  if (keyboardSyncMode.value) {
    document.addEventListener('keydown', handleKeyboardKeyDown)
    clearKeyDisplay()
    clearKeyboardLog()
  } else {
    document.removeEventListener('keydown', handleKeyboardKeyDown)
  }
}

const handleKeyboardKeyDown = (event) => {
  if (event.key === 'Escape' || event.key === 'Esc') {
    event.preventDefault()
    toggleKeyboardSyncMode()
    return
  }

  event.preventDefault()
  
  const key = event.key
  displayKey(key)
  send('keyboard.stroke', { key: key, modifier: null })
  addKeyboardLog(key)
}

const addKeyboardLog = (key) => {
  const time = new Date().toLocaleTimeString('zh-CN', { hour12: false })
  keyboardLogHistory.value.unshift({ time, key })
  
  if (keyboardLogHistory.value.length > 50) {
    keyboardLogHistory.value.pop()
  }
}

const clearKeyboardLog = () => {
  keyboardLogHistory.value = []
}

const displayKey = (key) => {
  keyHistory.value.push(key)
  
  if (keyHistory.value.length > 20) {
    keyHistory.value.shift()
  }
}

const clearKeyDisplay = () => {
  keyHistory.value = []
}

const sendKeyStroke = (key) => {
  const modifier = activeModifiers.value.length > 0 ? activeModifiers.value[0] : null
  send('keyboard.stroke', {
    key: key,
    modifier: modifier
  })
}

const sendText = () => {
  if (textInput.value.trim()) {
    send('keyboard.type', {
      text: textInput.value
    })
    textInput.value = ''
  }
}

const toggleModifier = (modifier) => {
  const index = activeModifiers.value.indexOf(modifier)
  if (index > -1) {
    activeModifiers.value.splice(index, 1)
  } else {
    activeModifiers.value = [modifier]
  }
}

const releaseAll = () => {
  send('keyboard.release-all', {})
  activeModifiers.value = []
}

onUnmounted(() => {
  if (keyboardSyncMode.value) {
    document.removeEventListener('keydown', handleKeyboardKeyDown)
  }
})
</script>

<style scoped>
.keyboard-control {
  padding: 20px;
}

.keyboard-control h2 {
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

.sync-log-action.keyboard {
  color: #4ade80;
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

.key-display {
  min-height: 100px;
  padding: 20px;
  background: #f5f5f5;
  border-radius: 8px;
  border: 2px solid #e0e0e0;
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
  align-items: center;
}

.key-display-empty {
  color: #999;
  font-size: 14px;
  width: 100%;
  text-align: center;
}

.key-item {
  padding: 8px 16px;
  background: #667eea;
  color: white;
  border-radius: 6px;
  font-size: 14px;
  font-weight: 500;
  animation: keyPop 0.3s ease-out;
}

@keyframes keyPop {
  0% {
    transform: scale(0.8);
    opacity: 0;
  }
  100% {
    transform: scale(1);
    opacity: 1;
  }
}

.section {
  margin-bottom: 30px;
}

.section h3 {
  margin-bottom: 15px;
  color: #666;
  font-size: 16px;
}

.quick-keys,
.keyboard-row,
.modifier-keys {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.key-btn {
  padding: 12px 20px;
  border: 1px solid #ddd;
  background: white;
  border-radius: 6px;
  cursor: pointer;
  font-size: 14px;
  font-weight: 500;
  transition: all 0.2s;
  min-width: 50px;
}

.key-btn:hover {
  background: #667eea;
  color: white;
  border-color: #667eea;
  transform: translateY(-2px);
  box-shadow: 0 4px 8px rgba(102, 126, 234, 0.3);
}

.key-btn:active {
  transform: translateY(0);
  box-shadow: none;
}

.text-input {
  display: flex;
  gap: 10px;
}

.text-input input {
  flex: 1;
  padding: 12px;
  border: 1px solid #ddd;
  border-radius: 6px;
  font-size: 14px;
}

.text-input input:focus {
  outline: none;
  border-color: #667eea;
}

.send-btn {
  padding: 12px 24px;
  background: #667eea;
  color: white;
  border: none;
  border-radius: 6px;
  cursor: pointer;
  font-size: 14px;
  font-weight: 500;
  transition: all 0.2s;
}

.send-btn:hover {
  background: #5568d3;
}

.modifier-btn {
  padding: 12px 24px;
  border: 2px solid #ddd;
  background: white;
  border-radius: 6px;
  cursor: pointer;
  font-size: 14px;
  font-weight: 500;
  transition: all 0.2s;
}

.modifier-btn:hover {
  border-color: #667eea;
}

.modifier-btn.active {
  background: #667eea;
  color: white;
  border-color: #667eea;
}

.actions {
  display: flex;
  gap: 10px;
}

.action-btn {
  padding: 12px 24px;
  border: none;
  border-radius: 6px;
  cursor: pointer;
  font-size: 14px;
  font-weight: 500;
  transition: all 0.2s;
}

.action-btn.release-all {
  background: #ff4444;
  color: white;
}

.action-btn.release-all:hover {
  background: #e63e3e;
}
</style>
