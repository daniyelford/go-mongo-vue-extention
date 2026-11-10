<template>
  <div class="dashboard">

    <!-- Header -->
    <header class="dashboard-header">
      <div class="brand">
        <div class="brand-logo">AM</div>

        <div class="brand-info">
          <strong>AnsweringMashin</strong>
          <span>AI Phone Assistant</span>
        </div>
      </div>

      <div class="header-actions">
        <RouterLink
          to="/setting"
          class="icon-button"
          title="Settings"
          aria-label="Settings"
        >
          <i class="bi bi-gear"></i>
        </RouterLink>

        <Logout />
      </div>
    </header>

    <!-- Main -->
    <main class="dashboard-content">

      <!-- Welcome -->
      <section class="welcome-card">

        <div class="welcome-text">
          <span class="eyebrow">
            <span class="live-dot"></span>
            MANAGEMENT PANEL
          </span>

          <h1>
            Welcome to
            <span>AnsweringMashin</span>
          </h1>

          <p>
            Manage your AI phone assistant, knowledge base
            and answering system from one place.
          </p>

          <RouterLink to="/setting" class="primary-button">
            <i class="bi bi-gear"></i>
            Account Settings
          </RouterLink>
        </div>

        <!-- AI Power Control -->
        <div class="assistant-control">

          <div class="assistant-status">
            <span
              class="status-dot"
              :class="{ online: assistantRunning }"
            ></span>

            {{ assistantRunning ? 'AI ONLINE' : 'AI OFFLINE' }}
          </div>

          <button
            type="button"
            class="power-button"
            :class="{ active: assistantRunning }"
            :disabled="isToggling || isLoading"
            @click="toggleAssistant"
            :aria-label="assistantRunning ? 'Stop AI Assistant' : 'Start AI Assistant'"
          >
            <i
              class="bi"
              :class="assistantRunning ? 'bi-power' : 'bi-power'"
            ></i>
          </button>

          <span class="power-label">
            {{
              isLoading
                ? 'LOADING'
                : isToggling
                  ? 'PLEASE WAIT'
                  : assistantRunning
                    ? 'STOP AI'
                    : 'START AI'
            }}
          </span>

          <span class="power-description">
            {{ assistantRunning
              ? 'Your assistant is running'
              : 'Your assistant is stopped'
            }}
          </span>

        </div>
        <p v-if="apiError" class="api-error" role="alert">
          {{ apiError }}
        </p>
      </section>

      <!-- Usage & Free Minutes -->
      <section class="usage-card">

        <div class="usage-header">
          <div>
            <h2>Usage & Minutes</h2>
            <p>Your free conversation allowance</p>
          </div>

          <span class="free-badge">FREE PLAN</span>
        </div>

        <div class="usage-stats">

          <div class="usage-stat">
            <span class="usage-label">Remaining Minutes</span>
            <strong>
              {{ usageAvailable ? remainingMinutes + ' min' : '—' }}
            </strong>
          </div>
          <div class="usage-stat">
            <span class="usage-label">Used Minutes</span>
            <strong>
              {{ usageAvailable ? usedMinutes + ' min' : '—' }}
            </strong>
          </div>
        </div>
        <div class="usage-progress">
          <div
            class="usage-progress-bar"
            :style="{ width: usagePercentage + '%' }"
          ></div>
        </div>
        <div class="usage-footer">
          <span>Free allowance: 100 minutes</span>
          <span>
            {{ usageAvailable ? usagePercentage + '% used' : 'Usage tracking pending' }}
          </span>
        </div>
        <!-- Service Timer -->
        <div class="service-timer">
          <div>
            <span class="usage-label">Call Duration Tracking</span>
            <strong>Not connected yet</strong>
          </div>
          <i class="bi bi-stopwatch"></i>
        </div>
        <!-- Package Button -->
        <button
          type="button"
          class="package-button"
          @click="goToPackages"
        >
          <i class="bi bi-box-seam"></i>
          Buy a Package
        </button>

      </section>

      <!-- Control Center -->
      <section class="section-heading">
        <div>
          <h2>Control Center</h2>
          <p>Your assistant management tools</p>
        </div>
      </section>

      <!-- Feature Cards -->
      <section class="feature-grid">

        <article class="feature-card">
          <div class="feature-icon purple">
            <i class="bi bi-telephone-inbound"></i>
          </div>

          <div class="feature-content">
            <h3>Call Management</h3>
            <p>
              Manage incoming calls, conversations
              and customer queues.
            </p>
            <span class="feature-status">
              API integration required
            </span>
          </div>
        </article>

        <article class="feature-card">
          <div class="feature-icon blue">
            <i class="bi bi-database"></i>
          </div>

          <div class="feature-content">
            <h3>Knowledge Base</h3>
            <p>
              Manage the information used by
              your AI answering assistant.
            </p>

            <button
              type="button"
              class="text-link"
              @click="scrollToPosts"
            >
              View content
              <i class="bi bi-arrow-right"></i>
            </button>
          </div>
        </article>

        <article class="feature-card">
          <div class="feature-icon green">
            <i class="bi bi-soundwave"></i>
          </div>

          <div class="feature-content">
            <h3>Voice Management</h3>
            <p>
              Manage voices and audio responses
              for your AI assistant.
            </p>
            <span class="feature-status">
              API integration required
            </span>
          </div>
        </article>

        <article class="feature-card">
          <div class="feature-icon orange">
            <i class="bi bi-chat-square-text"></i>
          </div>

          <div class="feature-content">
            <h3>AI Answers</h3>
            <p>
              Organize questions and answers
              used by the answering engine.
            </p>
            <span class="feature-status">
              API integration required
            </span>
          </div>
        </article>

      </section>

      <!-- Existing Posts -->
      <section
        id="knowledge-base"
        class="posts-section"
      >
        <div class="section-heading">
          <div>
            <h2>Content Management</h2>
            <p>Manage your existing posts and content</p>
          </div>

          <span class="section-icon">
            <i class="bi bi-collection"></i>
          </span>
        </div>

        <div class="posts-container">
          <AllPosts />
        </div>
      </section>

    </main>

    <!-- Footer -->
    <footer class="dashboard-footer">
      <span>AnsweringMashin</span>
      <span>AI Phone Assistant Platform</span>
    </footer>

  </div>
</template>

<script setup>

import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'

import Logout from '@/components/Logout.vue'
import AllPosts from '@/components/post/AllPosts.vue'
import { sendApi } from '@/plugins/api'

const router = useRouter()

// Assistant status
const assistantRunning = ref(false)
const isToggling = ref(false)
const isLoading = ref(true)
const apiError = ref('')

// Usage: waiting for the real call-usage API
const totalFreeMinutes = 100
const usageAvailable = ref(false)
const usedMinutes = ref(null)
const remainingMinutes = ref(null)

const usagePercentage = computed(() => {
  if (!usageAvailable.value) return 0

  return Math.min(
    100,
    Math.round((usedMinutes.value / totalFreeMinutes) * 100)
  )
})

// API helper
async function requestApi(options) {
  const result = await sendApi({
    ...options,
    autoCheckToken: true
  })

  if (
    !result ||
    result.error ||
    result.success === false
  ) {
    throw new Error(
      typeof result?.message === 'string'
        ? result.message
        : typeof result?.error === 'string'
          ? result.error
          : 'Request failed'
    )
  }

  return result
}

// Load current assistant status
async function loadAssistantStatus() {
  isLoading.value = true
  apiError.value = ''

  try {
    const result = await requestApi({
      method: 'get',
      url: '/answering/service/status'
    })

    if (!result.data) {
      throw new Error('Invalid service status response')
    }

    assistantRunning.value = Boolean(result.data.active)
  } catch (error) {
    apiError.value =
      error.message || 'Could not load assistant status'
  } finally {
    isLoading.value = false
  }
}

// Start / Stop
async function toggleAssistant() {
  if (isToggling.value || isLoading.value) return

  const shouldStart = !assistantRunning.value

  isToggling.value = true
  apiError.value = ''

  try {
    const result = await requestApi({
      method: 'post',
      url: shouldStart
        ? '/answering/service/start'
        : '/answering/service/stop',
      data: {}
    })

    if (!result.data) {
      throw new Error('Invalid service status response')
    }

    assistantRunning.value = Boolean(result.data.active)
  } catch (error) {
    apiError.value =
      error.message || 'Could not change assistant status'
  } finally {
    isToggling.value = false
  }
}

// Packages
function goToPackages() {
  router.push('/packages')
}

// Knowledge Base
function scrollToPosts() {
  document
    .getElementById('knowledge-base')
    ?.scrollIntoView({
      behavior: 'smooth',
      block: 'start'
    })
}

// Initial load
onMounted(() => {
  loadAssistantStatus()
})
</script>
<style scoped>
.dashboard {
  min-height: 100vh;
  width: 100%;
  color: #e8edff;
  background: #101426;
  font-family: inherit;
}

/* Header */

.dashboard-header {
  min-height: 76px;
  padding: 12px 18px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  background: #171d35;
  border-bottom: 1px solid rgba(255,255,255,.07);
}

.brand {
  display: flex;
  align-items: center;
  gap: 11px;
  min-width: 0;
}

.brand-logo {
  width: 43px;
  height: 43px;
  flex-shrink: 0;
  display: grid;
  place-items: center;
  border-radius: 13px;
  color: white;
  font-size: 15px;
  font-weight: 800;
  background: linear-gradient(135deg, #818cf8, #4f46e5);
  box-shadow: 0 5px 18px #6366f144;
}

.brand-info {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.brand-info strong {
  color: white;
  font-size: 13px;
}

.brand-info span {
  color: #929bb8;
  font-size: 10px;
}

.header-actions {
  display: flex;
  align-items: center;
  gap: 10px;
}

.icon-button {
  width: 37px;
  height: 37px;
  display: grid;
  place-items: center;
  border-radius: 10px;
  color: #c7d2fe;
  background: #252e50;
  text-decoration: none;
  transition: .2s;
}

.icon-button:hover {
  color: white;
  background: #4f46e5;
}

/* Main */

.dashboard-content {
  width: 100%;
  max-width: 1100px;
  margin: auto;
  padding: 20px 16px;
}

/* Welcome Card */

.welcome-card {
  position: relative;
  overflow: hidden;
  min-height: 230px;
  padding: 25px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 15px;
  border: 1px solid rgba(129,140,248,.2);
  border-radius: 18px;
  background:
    radial-gradient(
      circle at 90% 20%,
      #5148a4 0,
      transparent 35%
    ),
    linear-gradient(130deg, #252e58, #191e3c 70%);
}

.welcome-text {
  position: relative;
  z-index: 2;
  max-width: 470px;
}

.eyebrow {
  display: flex;
  align-items: center;
  gap: 8px;
  color: #a5b4fc;
  font-size: 9px;
  font-weight: 800;
  letter-spacing: 1.5px;
}

.live-dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  background: #818cf8;
  box-shadow: 0 0 10px #818cf8;
}

.welcome-card h1 {
  margin: 15px 0 10px;
  color: white;
  font-size: clamp(21px, 5vw, 30px);
  line-height: 1.3;
  font-weight: 800;
}

.welcome-card h1 span {
  display: block;
  color: #a5b4fc;
}

.welcome-card p {
  max-width: 390px;
  margin-bottom: 18px;
  color: #c1c9e3;
  font-size: 12px;
  line-height: 1.8;
}

.primary-button {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  padding: 10px 14px;
  border-radius: 9px;
  color: white;
  background: #6366f1;
  text-decoration: none;
  font-size: 11px;
  font-weight: 700;
  transition: .2s;
}

.primary-button:hover {
  color: white;
  background: #4f46e5;
  transform: translateY(-2px);
}

/* AI Assistant Power Control */

.assistant-control {
  position: relative;
  z-index: 2;
  width: 170px;
  flex-shrink: 0;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 11px;
}

.assistant-status {
  display: flex;
  align-items: center;
  gap: 7px;
  color: #cbd5e1;
  font-size: 10px;
  font-weight: 800;
  letter-spacing: 1px;
}

.status-dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: #ef4444;
  box-shadow: 0 0 10px #ef444466;
}

.status-dot.online {
  background: #22c55e;
  box-shadow: 0 0 12px #22c55e;
}

.power-button {
  width: 88px;
  height: 88px;
  display: grid;
  place-items: center;
  border: 5px solid #ef444455;
  border-radius: 50%;
  color: white;
  background: linear-gradient(145deg, #dc2626, #991b1b);
  box-shadow: 0 0 30px #ef444433;
  font-size: 36px;
  cursor: pointer;
  transition: .25s;
}

.power-button:hover:not(:disabled) {
  transform: scale(1.06);
}

.power-button:disabled {
  opacity: .65;
  cursor: wait;
}

.power-button.active {
  border-color: #22c55e66;
  background: linear-gradient(145deg, #22c55e, #15803d);
  box-shadow: 0 0 35px #22c55e55;
}

.power-label {
  color: white;
  font-size: 12px;
  font-weight: 900;
  letter-spacing: 1px;
}

.power-description {
  color: #b8c2df;
  font-size: 9px;
  text-align: center;
}

/* Usage Card */

.usage-card {
  margin-top: 18px;
  padding: 20px;
  border: 1px solid rgba(129,140,248,.18);
  border-radius: 16px;
  background: #191f38;
}

.usage-header,
.usage-stats,
.usage-footer {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 12px;
}

.usage-header h2 {
  margin: 0 0 5px;
  color: #f1f5ff;
  font-size: 16px;
}

.usage-header p {
  margin: 0;
  color: #929bb8;
  font-size: 11px;
}

.free-badge {
  padding: 6px 10px;
  border-radius: 20px;
  color: #86efac;
  background: #16a34a22;
  font-size: 9px;
  font-weight: 800;
}

.usage-stats {
  margin-top: 22px;
}

.usage-stat {
  display: flex;
  flex-direction: column;
  gap: 7px;
}

.usage-label {
  color: #929bb8;
  font-size: 10px;
}

.usage-stat strong {
  color: white;
  font-size: 24px;
}

.usage-progress {
  height: 9px;
  margin-top: 18px;
  overflow: hidden;
  border-radius: 20px;
  background: #303957;
}

.usage-progress-bar {
  height: 100%;
  border-radius: 20px;
  background: linear-gradient(90deg, #6366f1, #22c55e);
  transition: width .3s;
}

.usage-footer {
  margin-top: 9px;
  color: #929bb8;
  font-size: 9px;
}

.service-timer {
  margin-top: 20px;
  padding: 14px;
  display: flex;
  justify-content: space-between;
  align-items: center;
  border: 1px solid #818cf833;
  border-radius: 11px;
  background: #252e50;
}

.service-timer div {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.service-timer strong {
  color: white;
  font-size: 22px;
  font-variant-numeric: tabular-nums;
}

.service-timer > i {
  color: #a5b4fc;
  font-size: 25px;
}

.package-button {
  width: 100%;
  margin-top: 15px;
  padding: 12px;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  border: 0;
  border-radius: 9px;
  color: white;
  background: #6366f1;
  font-size: 11px;
  font-weight: 800;
  cursor: pointer;
  transition: .2s;
}

.package-button:hover {
  background: #4f46e5;
}

/* Sections */

.section-heading {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin: 27px 0 14px;
}

.section-heading h2 {
  margin: 0 0 5px;
  color: #f1f5ff;
  font-size: 16px;
  font-weight: 800;
}

.section-heading p {
  margin: 0;
  color: #929bb8;
  font-size: 11px;
}

/* Feature Grid */

.feature-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px;
}

.feature-card {
  min-width: 0;
  padding: 15px;
  display: flex;
  flex-direction: column;
  gap: 12px;
  border: 1px solid rgba(255,255,255,.07);
  border-radius: 14px;
  background: #191f38;
  transition: .2s;
}

.feature-card:hover {
  border-color: #818cf866;
  transform: translateY(-2px);
}

.feature-icon {
  width: 39px;
  height: 39px;
  display: grid;
  place-items: center;
  border-radius: 11px;
  font-size: 18px;
}

.feature-icon.purple {
  color: #c4b5fd;
  background: #6d45b533;
}

.feature-icon.blue {
  color: #93c5fd;
  background: #2563eb33;
}

.feature-icon.green {
  color: #86efac;
  background: #16a34a33;
}

.feature-icon.orange {
  color: #fdba74;
  background: #ea580c33;
}

.feature-content h3 {
  margin: 0 0 7px;
  color: #f1f5ff;
  font-size: 12px;
  font-weight: 800;
}

.feature-content p {
  min-height: 48px;
  margin: 0;
  color: #a7b0ca;
  font-size: 10px;
  line-height: 1.7;
}

.feature-status {
  display: inline-block;
  margin-top: 9px;
  color: #fbbf24;
  font-size: 9px;
}

.text-link {
  margin-top: 10px;
  padding: 0;
  border: 0;
  color: #a5b4fc;
  background: transparent;
  font-size: 10px;
  cursor: pointer;
}

.text-link:hover {
  color: white;
}

/* Posts */

.posts-section {
  margin-top: 30px;
  scroll-margin-top: 15px;
}

.section-icon {
  width: 35px;
  height: 35px;
  display: grid;
  place-items: center;
  border-radius: 10px;
  color: #a5b4fc;
  background: #6366f122;
}

.posts-container {
  overflow: hidden;
  padding: 15px;
  border: 1px solid rgba(255,255,255,.07);
  border-radius: 14px;
  background: #191f38;
}

/* Footer */

.dashboard-footer {
  padding: 18px;
  display: flex;
  justify-content: space-between;
  gap: 10px;
  border-top: 1px solid rgba(255,255,255,.06);
  color: #737e9e;
  font-size: 9px;
}
.api-error {
  width: 100%;
  margin: 12px 0 0;
  padding: 10px 12px;
  border: 1px solid #ef444455;
  border-radius: 9px;
  color: #fca5a5;
  background: #ef444418;
  font-size: 11px;
  line-height: 1.6;
}
/* Responsive */

@media (max-width: 420px) {
  .dashboard-header {
    padding: 10px 12px;
  }

  .dashboard-content {
    padding: 14px 11px;
  }

  .welcome-card {
    min-height: 210px;
    padding: 17px;
  }

  .assistant-control {
    width: 105px;
  }

  .power-button {
    width: 70px;
    height: 70px;
    font-size: 29px;
  }

  .usage-card {
    padding: 14px;
  }

  .feature-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 8px;
  }

  .feature-card {
    padding: 11px;
  }

  .feature-content p {
    font-size: 9px;
  }

  .dashboard-footer {
    flex-direction: column;
    text-align: center;
  }
}

@media (max-width: 320px) {
  .assistant-control {
    width: 85px;
  }

  .welcome-visual {
    display: none;
  }

  .feature-grid {
    grid-template-columns: 1fr;
  }
}
</style>