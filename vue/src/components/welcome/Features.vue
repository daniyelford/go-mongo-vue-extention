
<template>
  <section class="features-page">
    <div class="ambient ambient-one"></div>
    <div class="ambient ambient-two"></div>

    <!-- Header -->
    <header class="topbar">
      <div class="brand">
        <div class="brand-icon">
          <i class="bi bi-stars"></i>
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
        <i class="bi bi-stars"></i>
        POWERED BY ARTIFICIAL INTELLIGENCE
      </div>

      <h1>
        Meet the Future of
        <span>Phone Communication</span>
      </h1>

      <p>
        Powerful AI technology working together to transform
        ordinary phone calls into intelligent conversations.
      </p>

      <div class="hero-decoration">
        <span></span>
        <i class="bi bi-soundwave"></i>
        <span></span>
      </div>
    </div>

    <!-- Feature heading -->
    <div class="section-heading">
      <div>
        <span>EXPLORE THE PLATFORM</span>
        <h2>Built for smarter conversations</h2>
      </div>

      <div class="feature-count">
        <strong>{{ features.length }}</strong>
        <span>Core Features</span>
      </div>
    </div>

    <!-- Features -->
    <div class="features-grid">
      <article
        v-for="(item, index) in features"
        :key="item.title"
        class="feature-card"
        :style="{ '--delay': `${index * 70}ms` }"
      >
        <div class="card-top">
          <div class="feature-icon" :class="item.color">
            <i :class="item.icon"></i>
          </div>

          <span class="feature-number">
            {{ String(index + 1).padStart(2, '0') }}
          </span>
        </div>

        <span class="feature-category">{{ item.category }}</span>

        <h3>{{ item.title }}</h3>

        <p>{{ item.description }}</p>

        <div class="card-line"></div>
      </article>
    </div>

    <!-- Bottom banner -->
    <div class="bottom-banner">
      <div class="banner-icon">
        <i class="bi bi-cpu"></i>
      </div>

      <div class="banner-content">
        <strong>One intelligent platform. Endless possibilities.</strong>
        <p>
          Combining speech recognition, AI processing and natural voice
          generation into one seamless experience.
        </p>
      </div>

      <i class="bi bi-stars banner-decoration"></i>
    </div>

    <footer class="page-footer">
      <span>AnsweringMashin</span>
      <span>Powered by intelligent technology</span>
    </footer>
  </section>
</template>

<script setup>
import { useRouter } from 'vue-router'

const router = useRouter()

function goWelcome() {
  router.push({ name: 'welcome' })
}

const features = [
  {
    icon: 'bi bi-telephone-inbound',
    title: 'Automatic Call Answering',
    category: 'CALL AUTOMATION',
    color: 'purple',
    description:
      'Answer incoming calls automatically and provide callers with an intelligent first point of contact.'
  },
  {
    icon: 'bi bi-soundwave',
    title: 'Speech Recognition',
    category: 'VOICE INTELLIGENCE',
    color: 'blue',
    description:
      'Transform spoken words into text and identify what callers are asking for.'
  },
  {
    icon: 'bi bi-brain',
    title: 'AI Conversations',
    category: 'ARTIFICIAL INTELLIGENCE',
    color: 'pink',
    description:
      'Generate intelligent, natural and context-aware responses throughout conversations.'
  },
  {
    icon: 'bi bi-volume-up',
    title: 'Natural Voice Response',
    category: 'VOICE GENERATION',
    color: 'green',
    description:
      'Convert AI-generated answers into audio and deliver spoken responses to callers.'
  },
  {
    icon: 'bi bi-database',
    title: 'Knowledge Integration',
    category: 'SMART KNOWLEDGE',
    color: 'orange',
    description:
      'Use stored information and conversation history to provide more relevant answers.'
  },
  {
    icon: 'bi bi-shield-check',
    title: 'Priority Call Handling',
    category: 'SMART MANAGEMENT',
    color: 'cyan',
    description:
      'Recognize urgent requests and help prioritize important calls for appropriate attention.'
  }
]
</script>

<style scoped>
.features-page {
  width: 360px;
  position: relative;
  min-height: 100vh;
  padding: 28px clamp(18px, 5%, 55px);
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
  top: 550px;
  left: -150px;
  background: #168bff;
}

/* Header */
.topbar {
  display: flex;
  justify-content: space-between;
  align-items: center;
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
  margin: 65px auto 65px;
  text-align: center;
}

.hero-label {
  display: inline-flex;
  align-items: center;
  gap: 9px;
  padding: 9px 14px;
  border: 1px solid rgba(133,112,255,.25);
  border-radius: 30px;
  background: rgba(116,95,255,.1);
  color: #ad9dff;
  font-size: 10px;
  font-weight: 800;
  letter-spacing: 1.4px;
}

.hero h1 {
  margin: 25px 0 16px;
  font-size: clamp(30px,5vw,48px);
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
  max-width: 510px;
  margin: auto;
  color: #9ba5c1;
  font-size: 14px;
  line-height: 1.9;
}

.hero-decoration {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 15px;
  margin-top: 30px;
  color: #a18cff;
  font-size: 24px;
}

.hero-decoration span {
  width: 55px;
  height: 1px;
  background: linear-gradient(90deg,transparent,#7867e9);
}

.hero-decoration span:last-child {
  transform: rotate(180deg);
}

/* Section heading */
.section-heading {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 15px;
  max-width: 1050px;
  margin: 0 auto 23px;
}

.section-heading > div:first-child > span {
  color: #8994b2;
  font-size: 10px;
  font-weight: 800;
  letter-spacing: 1.5px;
}

.section-heading h2 {
  margin: 8px 0 0;
  font-size: 21px;
  font-weight: 750;
}

.feature-count {
  display: flex;
  align-items: center;
  gap: 9px;
  padding: 9px 13px;
  border: 1px solid rgba(255,255,255,.09);
  border-radius: 12px;
  background: rgba(255,255,255,.04);
}

.feature-count strong {
  color: #a997ff;
  font-size: 20px;
}

.feature-count span {
  color: #a4aec9;
  font-size: 10px;
}

/* Cards */
.features-grid {
  display: grid;
  grid-template-columns: repeat(3,minmax(0,1fr));
  gap: 17px;
  max-width: 1050px;
  margin: auto;
}

.feature-card {
  position: relative;
  padding: 23px;
  overflow: hidden;
  border: 1px solid rgba(255,255,255,.09);
  border-radius: 18px;
  background: linear-gradient(145deg,rgba(255,255,255,.075),rgba(255,255,255,.025));
  animation: card-enter .5s both;
  animation-delay: var(--delay);
  transition: transform .25s,border-color .25s,background .25s;
}

.feature-card::before {
  position: absolute;
  top: 0;
  left: 0;
  width: 0;
  height: 2px;
  content: '';
  background: linear-gradient(90deg,#8b72ff,#58c3ff);
  transition: width .35s;
}

.feature-card:hover {
  transform: translateY(-6px);
  border-color: rgba(151,132,255,.4);
  background: linear-gradient(145deg,rgba(123,103,255,.13),rgba(255,255,255,.035));
}

.feature-card:hover::before {
  width: 100%;
}

.card-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 23px;
}

.feature-icon {
  display: grid;
  place-items: center;
  width: 49px;
  height: 49px;
  border-radius: 14px;
  font-size: 22px;
  transition: transform .25s;
}

.feature-card:hover .feature-icon {
  transform: scale(1.08) rotate(-4deg);
}

.feature-number {
  color: rgba(255,255,255,.22);
  font-size: 23px;
  font-weight: 800;
}

.purple {
  color: #ad9aff;
  background: rgba(132,108,255,.15);
}

.blue {
  color: #71bdff;
  background: rgba(65,160,255,.13);
}

.pink {
  color: #ff91c8;
  background: rgba(255,100,175,.13);
}

.green {
  color: #65e1b0;
  background: rgba(65,214,157,.13);
}

.orange {
  color: #ffad76;
  background: rgba(255,139,78,.13);
}

.cyan {
  color: #6be2e6;
  background: rgba(65,210,220,.13);
}

.feature-category {
  color: #929dbb;
  font-size: 9px;
  font-weight: 800;
  letter-spacing: 1.2px;
}

.feature-card h3 {
  margin: 10px 0;
  font-size: 16px;
  font-weight: 750;
}

.feature-card p {
  min-height: 66px;
  margin: 0;
  color: #9ba5c1;
  font-size: 12px;
  line-height: 1.85;
}

.card-line {
  width: 35px;
  height: 3px;
  margin-top: 20px;
  border-radius: 5px;
  background: linear-gradient(90deg,#806aff,#5ab9ff);
  opacity: .65;
  transition: width .3s;
}

.feature-card:hover .card-line {
  width: 70px;
}

/* Bottom banner */
.bottom-banner {
  position: relative;
  display: flex;
  align-items: center;
  gap: 17px;
  max-width: 1050px;
  margin: 27px auto 0;
  padding: 22px;
  overflow: hidden;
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

.banner-content strong {
  font-size: 13px;
}

.banner-content p {
  margin: 6px 0 0;
  color: #a0aac5;
  font-size: 11px;
  line-height: 1.8;
}

.banner-decoration {
  margin-left: auto;
  color: rgba(163,145,255,.3);
  font-size: 36px;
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

@keyframes card-enter {
  from {
    opacity: 0;
    transform: translateY(12px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}

/* Responsive */
@media (max-width: 850px) {
  .features-grid {
    grid-template-columns: repeat(2,minmax(0,1fr));
  }
}

@media (max-width: 550px) {
  .features-page {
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
    margin: 45px auto 45px;
  }

  .hero h1 {
    font-size: 32px;
  }

  .hero p {
    font-size: 12px;
  }

  .features-grid {
    grid-template-columns: 1fr;
  }

  .feature-card p {
    min-height: auto;
  }

  .section-heading h2 {
    font-size: 17px;
  }

  .bottom-banner {
    align-items: flex-start;
    padding: 17px;
  }

  .banner-decoration {
    display: none;
  }

  .page-footer {
    flex-direction: column;
  }
}

@media (prefers-reduced-motion: reduce) {
  .feature-card {
    animation: none;
    transition: none;
  }
}
</style>
