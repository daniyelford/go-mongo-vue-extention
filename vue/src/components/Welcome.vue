
<template>
    <div class="extension-layout">
    <main class="extension-main">
      <div class="content-frame">
        <header class="header-Extention">
          <div class="sidebar-footer">
            <span class="status-dot"></span>
            <span>AI Voice Platform</span>
          </div>
          <div class="brand">
            <div class="brand-logo">AM</div>
            <div class="brand-info">
              <strong>AnsweringMashin</strong>
              <small>AI Phone Assistant</small>
            </div>
          </div>
        </header>
        <div class="page-content">
  <div class="welcome-page">

    <div class="welcome-header">
      <h1>AnsweringMashin</h1>
      <p>Intelligent AI Phone Assistant</p>
    </div>

    <div class="radial-container" :class="{ opened: isOpen }">
      <button
        v-for="(item, index) in menuItems"
        :key="item.action"
        type="button"
        class="radial-item"
        :style="getPosition(index)"
        :aria-label="item.label"
        :aria-hidden="!isOpen"
        :tabindex="isOpen ? 0 : -1"
        @click="selectMenu(item)"
      >
        <i :class="item.icon" aria-hidden="true"></i>
        <span>{{ item.label }}</span>
      </button>

      <button
        type="button"
        class="center-button"
        :aria-expanded="isOpen"
        aria-label="Toggle information menu"
        @click="isOpen = !isOpen"
      >
        <i
          :class="isOpen ? 'bi bi-x-lg' : 'bi bi-info'"
          aria-hidden="true"
        ></i>
        <strong>{{ isOpen ? 'CLOSE' : 'INFO' }}</strong>
      </button>
    </div>
    <nav class="sidebar-menu" aria-label="Main navigation">
      <button
        type="button"
        class="menu-item"
        @click="openLoginPanel"
      >
        <span class="menu-icon">↪</span>
        <span>Home</span>
      </button>
      <button
        type="button"
        class="menu-item setting-item"
        :disabled="!isLoggedIn"
        :title="isLoggedIn ? 'Open settings' : 'Login required'"
        @click="goToSetting"
      >
        <span class="menu-icon">⚙</span>
        <span>Setting</span>
        <span v-if="!isLoggedIn" class="lock-icon">🔒</span>
      </button>
    </nav>
    <div class="welcome-description">
      <p>
        Your intelligent AI phone assistant for managing calls,
        understanding conversations and delivering natural responses.
      </p>
      <small>Explore the platform using the START button.</small>
    </div>
  </div>
          </div>
      </div>
    </main>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'

import { sendApi } from '@/plugins/api'
import { getToken } from '@/plugins/authStorage'
import { openSidePanel } from '@/plugins/sidePanel'

const router = useRouter()

const isLoggedIn = ref(false)
const isOpen = ref(false)

const menuItems = [
  {
    label: 'AI Features',
    icon: 'bi bi-cpu',
    action: 'features'
  },
  {
    label: 'How It Works',
    icon: 'bi bi-diagram-3',
    action: 'how'
  },
  {
    label: 'Call Management',
    icon: 'bi bi-telephone',
    action: 'calls'
  },
  {
    label: 'About',
    icon: 'bi bi-info-circle',
    action: 'about'
  }
]

// Open Login in Side Panel
async function openLoginPanel() {
  try {
    await openSidePanel('/login')
  } catch (error) {
    console.error('Opening Login panel failed:', error)
  }
}

// Open Setting in Side Panel
async function goToSetting() {
  if (!isLoggedIn.value) return

  try {
    await openSidePanel('/setting')
  } catch (error) {
    console.error('Opening Setting panel failed:', error)
  }
}

// Check current login status
async function checkLogin() {
  try {
    const token = await getToken()

    if (!token) {
      isLoggedIn.value = false
      return
    }

    const result = await sendApi({
      method: 'GET',
      url: '/auth/validate',
      autoCheckToken: true
    })

    isLoggedIn.value = result?.loggedIn === true

  } catch (error) {
    console.error('Login status check failed:', error)
    isLoggedIn.value = false
  }
}

// Position of radial menu items
function getPosition(index) {
  const angle = (index * 90 - 90) * Math.PI / 180
  const radius = 145

  return {
    '--x': `${Math.cos(angle) * radius}px`,
    '--y': `${Math.sin(angle) * radius}px`
  }
}

// Public navigation stays inside Popup
function selectMenu(item) {
  isOpen.value = false

  const routes = {
    features: '/features',
    how: '/how-it-works',
    calls: '/call-management',
    about: '/about'
  }

  const targetRoute = routes[item.action]

  if (targetRoute) {
    router.push(targetRoute)
  }
}

onMounted(() => {
  checkLogin()
})
</script>

<style scoped>
.extension-layout {
    min-height: 100vh;
    width: 100%;
    background: #052b43;
  }

  .extension-main {
    width: 100%;
    min-width: 0;
    padding: 18px;
  }

  .content-frame {
    min-height: calc(100vh - 36px);
    overflow: hidden;
    border-radius: 16px;
    background: #171d35;
    box-shadow: 0 3px 20px rgba(0, 0, 0, .12);
  }

  .header-Extention {
    min-height: 65px;
    display: flex;
    flex-direction: row-reverse;
    justify-content: space-between;
    align-items: center;
    gap: 12px;
    padding: 8px 14px;
    background: #101426;
    border-bottom: 1px solid rgba(255, 255, 255, .08);
  }

  .brand {
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 4px;
  }

  .brand-logo {
    width: 43px;
    height: 43px;
    flex-shrink: 0;
    border-radius: 13px;
    display: flex;
    align-items: center;
    justify-content: center;
    font-weight: 800;
    color: white;
    background: linear-gradient(135deg, #818cf8, #4f46e5);
  }

  .brand-info {
    display: flex;
    flex-direction: column;
    gap: 3px;
  }

  .brand-info strong {
    color: #f8fafc;
    font-size: 13px;
  }

  .brand-info small {
    color: #aeb4ca;
    font-size: 10px;
  }

  .sidebar-footer {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 8px 5px;
    color: #9299b1;
    font-size: 11px;
    white-space: nowrap;
  }

  .status-dot {
    width: 7px;
    height: 7px;
    flex-shrink: 0;
    border-radius: 50%;
    background: #22c55e;
    box-shadow: 0 0 8px rgba(34, 197, 94, .5);
  }

  .page-content {
    min-height: calc(100vh - 101px);
  }

  @media (max-width: 600px) {
    .extension-main {
      padding: 5px;
    }

    .content-frame {
      min-height: calc(100vh - 10px);
      border-radius: 12px;
    }

    .header-Extention {
      min-height: 58px;
      padding: 6px 9px;
    }

    .brand-logo {
      width: 37px;
      height: 37px;
    }

    .page-content {
      min-height: calc(100vh - 73px);
    }
  }
.welcome-page {
  min-height: calc(100vh - 101px);
  padding: 20px;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  background:
    radial-gradient(circle at center, #303b70 0%, #171d35 55%, #101426 100%);
  color: white;
  overflow: hidden;
}

.sidebar-menu {
  width: 100%;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 9px;
  margin-top: 25px;
}

.menu-item {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 10px 14px;
  border: 0;
  border-radius: 10px;
  color: #c5c9da;
  background: transparent;
  text-decoration: none;
  text-align: left;
  font-size: 14px;
  transition: background .2s, color .2s;
}

.menu-item:hover,
.menu-item.router-link-active {
  color: white;
  background: #3b4264;
}

.menu-icon {
  width: 22px;
  text-align: center;
  font-size: 19px;
}

.setting-item {
  cursor: pointer;
}

.setting-item:disabled {
  opacity: .45;
  cursor: not-allowed;
}

.lock-icon {
  margin-left: 4px;
  font-size: 11px;
}

.welcome-header {
  text-align: center;
  margin: 15px 0 20px;
}

.welcome-header h1 {
  font-size: clamp(28px, 5vw, 44px);
  font-weight: 800;
  letter-spacing: 1px;
}

.welcome-header p {
  color: #aab3d0;
}

.radial-container {
  width: 350px;
  height: 350px;
  position: relative;
  display: flex;
  justify-content: center;
  align-items: center;
  flex-shrink: 0;
}

.center-button {
  z-index: 5;
  width: 115px;
  height: 115px;
  border-radius: 50%;
  border: 3px solid #a5b4fc;
  background: linear-gradient(145deg, #818cf8, #4f46e5);
  color: white;
  box-shadow: 0 0 35px #6366f188;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 8px;
  cursor: pointer;
  transition: transform .3s;
}

.center-button i {
  font-size: 30px;
}

.center-button:hover {
  transform: scale(1.08);
}

.radial-item {
  position: absolute;
  left: 50%;
  top: 50%;
  width: 105px;
  height: 105px;
  border-radius: 50%;
  border: 1px solid #7785d9;
  background: #252f55;
  color: white;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 7px;
  cursor: pointer;
  opacity: 0;
  pointer-events: none;
  transform: translate(-50%, -50%) scale(.2);
  transition:
    transform .45s cubic-bezier(.2, .8, .2, 1),
    opacity .3s,
    background .2s;
}

.radial-item i {
  font-size: 24px;
}

.radial-item span {
  font-size: 12px;
}

.opened .radial-item {
  opacity: 1;
  pointer-events: auto;
  transform:
    translate(
      calc(-50% + var(--x)),
      calc(-50% + var(--y))
    )
    scale(1);
}

.radial-item:hover {
  background: #6366f1;
}

.welcome-description {
  max-width: 550px;
  margin-top: 5px;
  text-align: center;
}

.welcome-description p {
  color: #c0c7df;
  line-height: 1.8;
}

.welcome-description small {
  color: #8995bc;
}

@media (max-width: 420px) {
  .welcome-page {
    padding: 14px 10px;
  }

  .radial-container {
    transform: scale(.85);
    margin: -25px 0;
  }

  .welcome-header {
    margin-top: 10px;
  }
}
</style>
<style>
#country-select{
  width: 100% !important;
}
.vs__search{
  padding: 0 !important;
}
.vs__selected{
  margin: 0 5px !important;
}
</style>