
<template>
  <section class="workflow-page">
    <div class="ambient ambient-one"></div>
    <div class="ambient ambient-two"></div>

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
        THE PROCESS
      </div>

      <h1>
        How AnsweringMashin
        <span>Works</span>
      </h1>

      <p>
        From the first ring to an intelligent voice response,
        discover how every part of the conversation works together.
      </p>
    </div>

    <!-- Workflow -->
    <div class="workflow-heading">
      <div>
        <span>THE CONVERSATION JOURNEY</span>
        <h2>Four steps. One intelligent experience.</h2>
      </div>
      <div class="workflow-badge">
        <i class="bi bi-diagram-3"></i>
        AI WORKFLOW
      </div>
    </div>

    <div class="steps">
      <article
        v-for="(step, index) in steps"
        :key="step.title"
        class="step-card"
        :class="step.color"
        :style="{ '--delay': `${index * 100}ms` }"
      >
        <div class="step-top">
          <span class="step-number">
            {{ String(index + 1).padStart(2, '0') }}
          </span>
          <span class="step-label">{{ step.label }}</span>
        </div>

        <div class="step-icon">
          <i :class="step.icon"></i>
        </div>

        <h3>{{ step.title }}</h3>
        <p>{{ step.description }}</p>

        <div class="step-bottom">
          <span>{{ step.output }}</span>
          <i class="bi bi-arrow-right"></i>
        </div>
      </article>
    </div>

    <!-- Flow visualization -->
    <section class="flow-section">
      <div class="flow-heading">
        <div>
          <span>BEHIND THE SCENES</span>
          <h2>From voice to intelligence and back</h2>
        </div>
        <i class="bi bi-cpu flow-heading-icon"></i>
      </div>

      <div class="flow">
        <div class="flow-node">
          <i class="bi bi-telephone-inbound"></i>
          <strong>Incoming Call</strong>
          <span>Caller connects</span>
        </div>

        <div class="flow-connector">
          <i class="bi bi-arrow-right"></i>
        </div>

        <div class="flow-node">
          <i class="bi bi-mic"></i>
          <strong>STT</strong>
          <span>Speech to text</span>
        </div>

        <div class="flow-connector">
          <i class="bi bi-arrow-right"></i>
        </div>

        <div class="flow-node ai-node">
          <i class="bi bi-brain"></i>
          <strong>AI Engine</strong>
          <span>Understand & respond</span>
        </div>

        <div class="flow-connector">
          <i class="bi bi-arrow-right"></i>
        </div>

        <div class="flow-node">
          <i class="bi bi-volume-up"></i>
          <strong>TTS</strong>
          <span>Text to speech</span>
        </div>

        <div class="flow-connector">
          <i class="bi bi-arrow-right"></i>
        </div>

        <div class="flow-node">
          <i class="bi bi-headset"></i>
          <strong>Caller</strong>
          <span>Hears response</span>
        </div>
      </div>

      <div class="flow-caption">
        <span class="caption-dot"></span>
        <span>
          The conversation can continue through repeated voice input
          and AI responses during the active call.
        </span>
      </div>
    </section>

    <!-- Bottom banner -->
    <div class="bottom-banner">
      <div class="banner-icon">
        <i class="bi bi-stars"></i>
      </div>

      <div>
        <strong>Every call becomes an intelligent conversation.</strong>
        <p>
          Voice recognition, contextual AI processing and natural
          speech generation work together in one connected process.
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

const steps = [
  {
    icon: 'bi bi-telephone-inbound',
    title: 'Incoming Call',
    label: 'CALL CONNECTION',
    output: 'Active call session',
    color: 'purple',
    description:
      'The system receives an incoming phone call, establishes the connection and starts an AI-powered session.'
  },
  {
    icon: 'bi bi-mic',
    title: 'Voice Recognition',
    label: 'SPEECH TO TEXT',
    output: 'Recognized text',
    color: 'blue',
    description:
      'The caller speaks and the speech recognition engine converts incoming audio into text.'
  },
  {
    icon: 'bi bi-cpu',
    title: 'AI Processing',
    label: 'INTELLIGENT ANALYSIS',
    output: 'AI-generated answer',
    color: 'pink',
    description:
      'The AI analyzes the request, uses available context and generates a relevant response.'
  },
  {
    icon: 'bi bi-volume-up',
    title: 'Voice Response',
    label: 'TEXT TO SPEECH',
    output: 'Audio response',
    color: 'green',
    description:
      'Text-to-speech converts the generated answer into audio and delivers it back to the caller.'
  }
]
</script>

<style scoped>
.workflow-page {
  width: 360px;
  position: relative;
  min-height: 100vh;
  padding: 28px clamp(18px,5%,55px);
  overflow: hidden;
  isolation: isolate;
  color: #f7f8ff;
  background: #0c1227;
}

.ambient {
  position: absolute;
  z-index: -1;
  width: 340px;
  height: 340px;
  border-radius: 50%;
  filter: blur(110px);
  opacity: .16;
  pointer-events: none;
}

.ambient-one {
  top: 50px;
  right: -130px;
  background: #7959ff;
}

.ambient-two {
  top: 500px;
  left: -150px;
  background: #168bff;
}

/* Header */
.topbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  padding-bottom: 30px;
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
  background: linear-gradient(135deg,#8b72ff,#4935c8);
  box-shadow: 0 7px 25px rgba(102,83,255,.25);
  font-size: 21px;
}

.brand strong,
.brand span {
  display: block;
}

.brand strong {
  font-size: 14px;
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
  max-width: 720px;
  margin: 65px auto 60px;
  text-align: center;
}

.hero-label {
  display: inline-flex;
  align-items: center;
  gap: 9px;
  padding: 9px 15px;
  border: 1px solid rgba(133,112,255,.25);
  border-radius: 30px;
  background: rgba(116,95,255,.1);
  color: #ad9dff;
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
  margin: 24px 0 15px;
  font-size: clamp(32px,5vw,48px);
  font-weight: 850;
  line-height: 1.2;
  letter-spacing: -1.5px;
}

.hero h1 span {
  display: block;
  background: linear-gradient(90deg,#a58aff,#61c3ff);
  background-clip: text;
  -webkit-background-clip: text;
  color: transparent;
}

.hero p {
  max-width: 520px;
  margin: auto;
  color: #9ba5c1;
  font-size: 14px;
  line-height: 1.9;
}

/* Workflow heading */
.workflow-heading,
.flow-heading {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 15px;
  max-width: 1050px;
  margin: 0 auto 23px;
}

.workflow-heading span,
.flow-heading span {
  color: #8994b2;
  font-size: 10px;
  font-weight: 800;
  letter-spacing: 1.5px;
}

.workflow-heading h2,
.flow-heading h2 {
  margin: 8px 0 0;
  font-size: 21px;
  font-weight: 750;
}

.workflow-badge {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 10px 13px;
  border: 1px solid rgba(255,255,255,.1);
  border-radius: 12px;
  background: rgba(255,255,255,.04);
  color: #a997ff;
  font-size: 10px;
  font-weight: 800;
  letter-spacing: 1px;
}

/* Steps */
.steps {
  display: grid;
  grid-template-columns: repeat(4,minmax(0,1fr));
  gap: 15px;
  max-width: 1050px;
  margin: auto;
}

.step-card {
  position: relative;
  padding: 22px 19px;
  overflow: hidden;
  border: 1px solid rgba(255,255,255,.09);
  border-radius: 17px;
  background: linear-gradient(145deg,rgba(255,255,255,.075),rgba(255,255,255,.025));
  animation: enter .5s both;
  animation-delay: var(--delay);
  transition: .25s;
}

.step-card:hover {
  transform: translateY(-6px);
  border-color: rgba(151,132,255,.4);
  background: linear-gradient(145deg,rgba(123,103,255,.13),rgba(255,255,255,.035));
}

.step-top {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 8px;
}

.step-number {
  color: rgba(255,255,255,.3);
  font-size: 23px;
  font-weight: 850;
}

.step-label {
  color: #929dbb;
  font-size: 8px;
  font-weight: 800;
  letter-spacing: .9px;
  text-align: right;
}

.step-icon {
  display: grid;
  place-items: center;
  width: 55px;
  height: 55px;
  margin: 24px 0 20px;
  border-radius: 16px;
  font-size: 24px;
  transition: transform .25s;
}

.step-card:hover .step-icon {
  transform: scale(1.08) rotate(-4deg);
}

.purple .step-icon {
  color: #ad9aff;
  background: rgba(132,108,255,.15);
}

.blue .step-icon {
  color: #71bdff;
  background: rgba(65,160,255,.13);
}

.pink .step-icon {
  color: #ff91c8;
  background: rgba(255,100,175,.13);
}

.green .step-icon {
  color: #65e1b0;
  background: rgba(65,214,157,.13);
}

.step-card h3 {
  margin: 0 0 11px;
  font-size: 16px;
  font-weight: 750;
}

.step-card p {
  min-height: 110px;
  margin: 0;
  color: #9ba5c1;
  font-size: 11px;
  line-height: 1.9;
}

.step-bottom {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 8px;
  margin-top: 18px;
  padding-top: 14px;
  border-top: 1px solid rgba(255,255,255,.08);
  color: #a997ff;
  font-size: 10px;
}

.step-bottom i {
  font-size: 14px;
}

/* Flow */
.flow-section {
  max-width: 1050px;
  margin: 55px auto 0;
  padding: 25px;
  border: 1px solid rgba(255,255,255,.09);
  border-radius: 19px;
  background: rgba(255,255,255,.035);
}

.flow-heading {
  margin-bottom: 27px;
}

.flow-heading-icon {
  color: #a997ff;
  font-size: 25px;
}

.flow {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 10px;
}

.flow-node {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 8px;
  min-width: 110px;
  padding: 17px 10px;
  border: 1px solid rgba(255,255,255,.09);
  border-radius: 14px;
  background: rgba(255,255,255,.045);
  text-align: center;
  transition: .25s;
}

.flow-node:hover {
  transform: translateY(-4px);
  border-color: rgba(151,132,255,.4);
}

.flow-node > i {
  color: #a997ff;
  font-size: 23px;
}

.flow-node strong {
  font-size: 11px;
}

.flow-node span {
  color: #8994b2;
  font-size: 9px;
}

.ai-node {
  border-color: rgba(151,132,255,.3);
  background: rgba(123,103,255,.12);
}

.ai-node > i {
  color: #c0aaff;
}

.flow-connector {
  color: #8878e9;
  font-size: 17px;
}

.flow-caption {
  display: flex;
  align-items: center;
  gap: 10px;
  margin-top: 22px;
  padding-top: 17px;
  border-top: 1px solid rgba(255,255,255,.07);
  color: #9ba5c1;
  font-size: 11px;
  line-height: 1.8;
}

.caption-dot {
  width: 7px;
  height: 7px;
  flex-shrink: 0;
  border-radius: 50%;
  background: #8d7aff;
  box-shadow: 0 0 10px #8d7aff;
}

/* Banner */
.bottom-banner {
  display: flex;
  align-items: center;
  gap: 17px;
  max-width: 1050px;
  margin: 25px auto 0;
  padding: 21px;
  border: 1px solid rgba(135,116,255,.2);
  border-radius: 17px;
  background: linear-gradient(110deg,rgba(112,88,255,.15),rgba(56,149,255,.07));
}

.banner-icon {
  display: grid;
  place-items: center;
  flex-shrink: 0;
  width: 48px;
  height: 48px;
  border-radius: 14px;
  background: rgba(139,116,255,.18);
  color: #ad9aff;
  font-size: 22px;
}

.bottom-banner strong {
  font-size: 13px;
}

.bottom-banner p {
  margin: 6px 0 0;
  color: #a0aac5;
  font-size: 11px;
  line-height: 1.8;
}

/* Footer */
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

@keyframes enter {
  from {
    opacity: 0;
    transform: translateY(13px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}

/* Responsive */
@media (max-width: 950px) {
  .steps {
    grid-template-columns: repeat(2,minmax(0,1fr));
  }

  .step-card p {
    min-height: 75px;
  }

  .flow {
    flex-wrap: wrap;
  }

  .flow-node {
    min-width: 105px;
  }
}

@media (max-width: 550px) {
  .workflow-page {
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
    margin: 45px auto;
  }

  .hero h1 {
    font-size: 32px;
  }

  .hero p {
    font-size: 12px;
  }

  .workflow-heading h2,
  .flow-heading h2 {
    font-size: 17px;
  }

  .workflow-badge {
    padding: 9px;
    font-size: 9px;
  }

  .steps {
    grid-template-columns: 1fr;
  }

  .step-card p {
    min-height: auto;
  }

  .flow-section {
    padding: 17px;
  }

  .flow {
    display: grid;
    grid-template-columns: 1fr;
    gap: 7px;
  }

  .flow-node {
    flex-direction: row;
    justify-content: flex-start;
    min-width: 0;
    padding: 12px;
    text-align: left;
  }

  .flow-node > i {
    width: 30px;
  }

  .flow-node span {
    margin-left: auto;
  }

  .flow-connector {
    transform: rotate(90deg);
    text-align: center;
  }

  .bottom-banner {
    align-items: flex-start;
    padding: 17px;
  }

  .page-footer {
    flex-direction: column;
  }
}

@media (prefers-reduced-motion: reduce) {
  .step-card {
    animation: none;
    transition: none;
  }
}
</style>
