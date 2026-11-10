
<template>
  <section class="call-page">
    <div class="page-glow glow-one"></div>
    <div class="page-glow glow-two"></div>

    <!-- Header -->
    <header class="topbar">
      <div class="brand">
        <div class="brand-icon">
          <i class="bi bi-soundwave"></i>
        </div>
        <div>
          <strong>AnsweringMashin</strong>
          <span>AI Voice Platform</span>
        </div>
      </div>

      <button class="back-button" @click="goWelcome">
        <i class="bi bi-arrow-left"></i>
        <span>Back to Welcome</span>
      </button>
    </header>

    <!-- Hero -->
    <div class="hero">
      <div class="hero-label">
        <span class="live-dot"></span>
        SMART COMMUNICATION
      </div>

      <h1>
        Intelligent Call
        <span>Management</span>
      </h1>

      <p>
        Manage every conversation intelligently.
        Prioritize urgent calls and keep your communication organized.
      </p>
    </div>

    <!-- Overview -->
    <div class="overview">
      <div class="overview-item">
        <div class="overview-icon purple">
          <i class="bi bi-telephone"></i>
        </div>
        <div>
          <strong>Call History</strong>
          <span>Organized conversations</span>
        </div>
      </div>

      <div class="overview-item">
        <div class="overview-icon orange">
          <i class="bi bi-shield-exclamation"></i>
        </div>
        <div>
          <strong>Priority Control</strong>
          <span>Urgent call handling</span>
        </div>
      </div>
    </div>

    <!-- Features -->
    <div class="section-heading">
      <div>
        <span>PLATFORM CAPABILITIES</span>
        <h2>Everything under control</h2>
      </div>
      <i class="bi bi-grid"></i>
    </div>

    <div class="management-grid">
      <article class="management-card">
        <div class="card-icon purple">
          <i class="bi bi-clock-history"></i>
        </div>
        <div class="card-tag">RECORDS</div>
        <h3>Call History</h3>
        <p>
          Keep track of conversations, call activity and related information
          in one organized place.
        </p>
        <div class="card-footer">
          <span>Conversation tracking</span>
          <i class="bi bi-arrow-up-right"></i>
        </div>
      </article>

      <article class="management-card urgent">
        <div class="card-icon orange">
          <i class="bi bi-exclamation-triangle"></i>
        </div>
        <div class="card-tag">HIGH PRIORITY</div>
        <h3>Emergency Priority</h3>
        <p>
          Identify urgent requests and give critical calls higher priority
          for faster attention.
        </p>
        <div class="card-footer">
          <span>Priority management</span>
          <i class="bi bi-arrow-up-right"></i>
        </div>
      </article>

      <article class="management-card">
        <div class="card-icon blue">
          <i class="bi bi-chat-square-dots"></i>
        </div>
        <div class="card-tag">AI CONTEXT</div>
        <h3>Conversation Context</h3>
        <p>
          Maintain meaningful conversations using previous messages
          and stored contextual information.
        </p>
        <div class="card-footer">
          <span>Context awareness</span>
          <i class="bi bi-arrow-up-right"></i>
        </div>
      </article>

      <article class="management-card">
        <div class="card-icon green">
          <i class="bi bi-activity"></i>
        </div>
        <div class="card-tag">REAL TIME</div>
        <h3>Live Call Processing</h3>
        <p>
          Process incoming voice, recognize caller intent and generate
          responses throughout active calls.
        </p>
        <div class="card-footer">
          <span>Real-time AI processing</span>
          <i class="bi bi-arrow-up-right"></i>
        </div>
      </article>
    </div>

    <!-- Notice -->
    <div class="notice">
      <div class="notice-icon">
        <i class="bi bi-info-circle"></i>
      </div>
      <div>
        <strong>System information</strong>
        <p>
          Available call management features depend on the services
          and configuration enabled by the system administrator.
        </p>
      </div>
    </div>

    <footer class="page-footer">
      <span>AnsweringMashin</span>
      <span>Intelligent communication experience</span>
    </footer>
  </section>
</template>

<script setup>
import { useRouter } from 'vue-router'

const router = useRouter()

function goWelcome() {
  router.push({ name: 'welcome' })
}
</script>

<style scoped>
.call-page {
  position: relative;
  min-height: 100vh;
  overflow: hidden;
  width: 360px;
  padding: 28px clamp(18px, 5%, 55px);
  background: #0c1227;
  color: #f8faff;
  isolation: isolate;
}

.page-glow {
  position: absolute;
  z-index: -1;
  width: 320px;
  height: 320px;
  border-radius: 50%;
  filter: blur(100px);
  opacity: .16;
  pointer-events: none;
}

.glow-one {
  top: 80px;
  right: -120px;
  background: #7258ff;
}

.glow-two {
  top: 450px;
  left: -150px;
  background: #168bff;
}

/* Header */
.topbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  padding-bottom: 32px;
  border-bottom: 1px solid rgba(255,255,255,.08);
}

.brand {
  display: flex;
  align-items: center;
  gap: 12px;
}

.brand-icon {
  display: grid;
  place-items: center;
  width: 43px;
  height: 43px;
  border-radius: 13px;
  background: linear-gradient(135deg,#7965ff,#4433c7);
  font-size: 22px;
  box-shadow: 0 7px 25px rgba(102,83,255,.25);
}

.brand strong,
.brand span {
  display: block;
}

.brand strong {
  font-size: 14px;
  letter-spacing: .2px;
}

.brand span {
  margin-top: 4px;
  color: #929bb8;
  font-size: 11px;
}

.back-button {
  display: flex;
  align-items: center;
  gap: 9px;
  padding: 11px 15px;
  border: 1px solid rgba(255,255,255,.12);
  border-radius: 11px;
  background: rgba(255,255,255,.05);
  color: #e4e8ff;
  font-size: 12px;
  cursor: pointer;
  transition: .25s;
}

.back-button:hover {
  background: rgba(115,94,255,.2);
  border-color: #7965ff;
  transform: translateY(-2px);
}

/* Hero */
.hero {
  max-width: 650px;
  margin: 58px auto 42px;
  text-align: center;
}

.hero-label {
  display: inline-flex;
  align-items: center;
  gap: 9px;
  padding: 8px 13px;
  border: 1px solid rgba(133,112,255,.25);
  border-radius: 30px;
  background: rgba(116,95,255,.1);
  color: #a99aff;
  font-size: 10px;
  font-weight: 800;
  letter-spacing: 1.7px;
}

.live-dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  background: #8d7aff;
  box-shadow: 0 0 12px #8d7aff;
}

.hero h1 {
  margin: 22px 0 14px;
  font-size: clamp(30px,5vw,48px);
  font-weight: 850;
  line-height: 1.15;
  letter-spacing: -1.5px;
}

.hero h1 span {
  display: block;
  background: linear-gradient(90deg,#a18aff,#61b9ff);
  background-clip: text;
  -webkit-background-clip: text;
  color: transparent;
}

.hero p {
  max-width: 480px;
  margin: auto;
  color: #9ba5c1;
  font-size: 14px;
  line-height: 1.9;
}

/* Overview */
.overview {
  display: grid;
  grid-template-columns: repeat(2,minmax(0,1fr));
  gap: 14px;
  max-width: 850px;
  margin: 0 auto 52px;
}

.overview-item {
  display: flex;
  align-items: center;
  gap: 14px;
  padding: 18px;
  border: 1px solid rgba(255,255,255,.09);
  border-radius: 16px;
  background: rgba(255,255,255,.045);
  backdrop-filter: blur(12px);
}

.overview-item strong,
.overview-item span {
  display: block;
}

.overview-item strong {
  font-size: 13px;
}

.overview-item span {
  margin-top: 5px;
  color: #8d97b2;
  font-size: 11px;
}

.overview-icon,
.card-icon {
  display: grid;
  place-items: center;
  flex-shrink: 0;
  border-radius: 13px;
}

.overview-icon {
  width: 43px;
  height: 43px;
  font-size: 19px;
}

.purple {
  color: #a997ff;
  background: rgba(132,108,255,.15);
}

.orange {
  color: #ffad76;
  background: rgba(255,139,78,.13);
}

.blue {
  color: #71bdff;
  background: rgba(65,160,255,.13);
}

.green {
  color: #65e1b0;
  background: rgba(65,214,157,.13);
}

/* Feature cards */
.section-heading {
  display: flex;
  align-items: center;
  justify-content: space-between;
  max-width: 1050px;
  margin: 0 auto 22px;
}

.section-heading span {
  color: #858fb0;
  font-size: 10px;
  font-weight: 800;
  letter-spacing: 1.5px;
}

.section-heading h2 {
  margin: 8px 0 0;
  font-size: 21px;
  font-weight: 750;
}

.section-heading > i {
  color: #9b8bff;
  font-size: 22px;
}

.management-grid {
  display: grid;
  grid-template-columns: repeat(2,minmax(0,1fr));
  gap: 17px;
  max-width: 1050px;
  margin: auto;
}

.management-card {
  position: relative;
  padding: 23px;
  overflow: hidden;
  border: 1px solid rgba(255,255,255,.09);
  border-radius: 17px;
  background: linear-gradient(145deg,rgba(255,255,255,.075),rgba(255,255,255,.025));
  transition: transform .25s,border-color .25s,background .25s;
}

.management-card:hover {
  transform: translateY(-5px);
  border-color: rgba(151,132,255,.4);
  background: linear-gradient(145deg,rgba(123,103,255,.13),rgba(255,255,255,.035));
}

.card-icon {
  width: 48px;
  height: 48px;
  margin-bottom: 19px;
  font-size: 22px;
}

.card-tag {
  margin-bottom: 9px;
  color: #929dbb;
  font-size: 9px;
  font-weight: 800;
  letter-spacing: 1.3px;
}

.management-card h3 {
  margin: 0 0 10px;
  font-size: 17px;
  font-weight: 750;
}

.management-card p {
  min-height: 65px;
  margin: 0;
  color: #9ba5c1;
  font-size: 12px;
  line-height: 1.8;
}

.card-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  margin-top: 18px;
  padding-top: 14px;
  border-top: 1px solid rgba(255,255,255,.08);
  color: #9b8bff;
  font-size: 10px;
}

.card-footer i {
  font-size: 14px;
}

.management-card.urgent {
  border-color: rgba(255,151,105,.2);
  background: linear-gradient(145deg,rgba(255,130,80,.09),rgba(255,255,255,.025));
}

.management-card.urgent:hover {
  border-color: rgba(255,151,105,.5);
}

.management-card.urgent .card-footer {
  color: #ffad76;
}

/* Notice */
.notice {
  display: flex;
  align-items: flex-start;
  gap: 13px;
  max-width: 1050px;
  margin: 25px auto 0;
  padding: 17px;
  border: 1px solid rgba(110,153,255,.15);
  border-radius: 14px;
  background: rgba(78,113,210,.08);
}

.notice-icon {
  color: #83aaff;
  font-size: 19px;
}

.notice strong {
  font-size: 12px;
}

.notice p {
  margin: 6px 0 0;
  color: #9ba5c1;
  font-size: 11px;
  line-height: 1.8;
}

.page-footer {
  display: flex;
  justify-content: space-between;
  gap: 12px;
  max-width: 1050px;
  margin: 35px auto 0;
  padding-top: 18px;
  border-top: 1px solid rgba(255,255,255,.07);
  color: #75809e;
  font-size: 10px;
}

/* Responsive */
@media (max-width: 600px) {
  .call-page {
    padding: 20px 16px;
  }

  .topbar {
    padding-bottom: 23px;
  }

  .brand strong {
    font-size: 12px;
  }

  .back-button {
    padding: 10px;
    font-size: 11px;
  }

  .hero {
    margin: 42px auto 32px;
  }

  .hero p {
    font-size: 12px;
  }

  .overview {
    grid-template-columns: 1fr;
    margin-bottom: 38px;
  }

  .management-grid {
    grid-template-columns: 1fr;
  }

  .management-card p {
    min-height: auto;
  }

  .page-footer {
    flex-direction: column;
  }
}
</style>
