<template>
  <div id="app">
    <div class="header">
      <h1>Keyboard Controller</h1>
      <div class="status">
        <span :class="['status-indicator', connected ? 'connected' : 'disconnected']"></span>
        <span>{{ connected ? '已连接' : '未连接' }}</span>
      </div>
    </div>

    <div class="container">
      <div class="tabs">
        <button :class="['tab', { active: activeTab === 'keyboard' }]" @click="activeTab = 'keyboard'">
          键盘控制
        </button>
        <button :class="['tab', { active: activeTab === 'mouse' }]" @click="activeTab = 'mouse'">
          鼠标控制
        </button>
      </div>

      <div class="content">
        <KeyboardControl v-if="activeTab === 'keyboard'" />
        <MouseControl v-if="activeTab === 'mouse'" />
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import KeyboardControl from './components/KeyboardControl.vue'
import MouseControl from './components/MouseControl.vue'
import { useWebSocket } from './composables/useWebSocket'

const activeTab = ref('keyboard')
const { connected } = useWebSocket()

onMounted(() => {
  console.log('App mounted')
})
</script>

<style scoped>
.header {
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  color: white;
  padding: 20px;
  display: flex;
  justify-content: space-between;
  align-items: center;
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
}

.header h1 {
  margin: 0;
  font-size: 24px;
}

.status {
  display: flex;
  align-items: center;
  gap: 8px;
}

.status-indicator {
  width: 12px;
  height: 12px;
  border-radius: 50%;
  background: #ff4444;
}

.status-indicator.connected {
  background: #00c851;
}

.status-indicator.disconnected {
  background: #ff4444;
}

.container {
  max-width: 1200px;
  margin: 0 auto;
  padding: 20px;
}

.tabs {
  display: flex;
  gap: 10px;
  margin-bottom: 20px;
  border-bottom: 2px solid #e0e0e0;
}

.tab {
  padding: 10px 20px;
  border: none;
  background: none;
  cursor: pointer;
  font-size: 16px;
  color: #666;
  border-bottom: 3px solid transparent;
  transition: all 0.3s;
}

.tab:hover {
  color: #333;
}

.tab.active {
  color: #667eea;
  border-bottom-color: #667eea;
}

.content {
  background: white;
  border-radius: 8px;
  padding: 20px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
}
</style>
