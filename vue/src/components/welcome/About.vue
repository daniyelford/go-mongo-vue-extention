
<template>
  <section id="about" class="about-page">
    <div class="background-glow glow-one"></div>
    <div class="background-glow glow-two"></div>

    <div class="about-container">
      <!-- Header -->
      <header class="page-header">
        <div class="brand">
          <div class="brand-icon">
            <i class="bi bi-telephone-forward-fill"></i>
          </div>
          <span>Answering<span class="brand-highlight">Mashin</span></span>
        </div>

        <button class="back-button" @click="goWelcome">
          <i class="bi bi-arrow-left"></i>
          <span>Back to Welcome</span>
        </button>
      </header>

      <!-- Hero -->
      <main class="about-content">
        <div class="hero-section">
          <div class="hero-icon">
            <i class="bi bi-telephone-forward-fill"></i>
            <span class="icon-pulse"></span>
          </div>

          <span class="eyebrow">
            <i class="bi bi-stars"></i>
            ABOUT THE PROJECT
          </span>

          <h1>
            Meet <span>AnsweringMashin</span>
          </h1>

          <p class="hero-description">
            The future of phone communication is intelligent,
            automated, and always ready to answer.
          </p>
        </div>

        <!-- Main Description -->
        <div class="description-card">
          <div class="card-label">
            <i class="bi bi-cpu"></i>
            OUR VISION
          </div>

          <h2>Making Every Call Smarter</h2>

          <p class="lead">
            An AI-powered phone answering platform designed to make
            communication smarter, faster, and more accessible.
          </p>

          <p class="description-text">
            AnsweringMashin brings together voice processing, speech
            recognition, artificial intelligence, and speech synthesis
            to create a seamless automated phone conversation experience.
            It helps transform ordinary phone calls into intelligent
            interactions.
          </p>
        </div>

        <!-- Principles -->
        <div class="principles-section">
          <div class="section-heading">
            <span class="eyebrow">WHAT DRIVES US</span>
            <h2>Our Core Principles</h2>
            <p>Three ideas behind a smarter communication experience.</p>
          </div>

          <div class="principles">
            <article class="principle-card efficiency">
              <div class="principle-icon">
                <i class="bi bi-lightning-charge-fill"></i>
              </div>
              <h3>Efficiency</h3>
              <p>Automated call handling</p>
              <span class="card-number">01</span>
            </article>

            <article class="principle-card intelligence">
              <div class="principle-icon">
                <i class="bi bi-cpu"></i>
              </div>
              <h3>Intelligence</h3>
              <p>Context-aware responses</p>
              <span class="card-number">02</span>
            </article>

            <article class="principle-card communication">
              <div class="principle-icon">
                <i class="bi bi-chat-dots-fill"></i>
              </div>
              <h3>Communication</h3>
              <p>Natural voice interaction</p>
              <span class="card-number">03</span>
            </article>
          </div>
        </div>

        <!-- Technology -->
        <div class="technology-card">
          <div class="technology-icon">
            <i class="bi bi-diagram-3-fill"></i>
          </div>
          <div>
            <h3>Technology Meets Communication</h3>
            <p>
              From recognizing speech to understanding context and
              generating natural voice responses, multiple AI technologies
              work together to make every interaction meaningful.
            </p>
          </div>
        </div>

        <footer class="about-footer">
          <div class="footer-line"></div>
          <span>
            <i class="bi bi-stars"></i>
            Smarter conversations start here.
          </span>
          <div class="footer-line"></div>
        </footer>
      </main>
    </div>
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
.about-page {
  width: 360px;
  position: relative;
  min-height: 100vh;
  overflow: hidden;
  padding: 30px 24px 55px;
  color: #f5f6ff;
  background: #0c1227;
  isolation: isolate;
}

.background-glow {
  position: absolute;
  z-index: -1;
  width: 430px;
  height: 430px;
  border-radius: 50%;
  filter: blur(110px);
  opacity: 0.17;
  pointer-events: none;
}

.glow-one {
  top: 80px;
  left: -220px;
  background: #635bff;
}

.glow-two {
  top: 430px;
  right: -230px;
  background: #168bff;
}

.about-container {
  width: 100%;
  max-width: 1100px;
  margin: 0 auto;
}

/* Header */

.page-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 20px;
  margin-bottom: 65px;
}

.brand {
  display: flex;
  align-items: center;
  gap: 11px;
  font-size: 19px;
  font-weight: 800;
  letter-spacing: -0.5px;
}

.brand-icon {
  width: 39px;
  height: 39px;
  display: grid;
  place-items: center;
  border-radius: 12px;
  color: white;
  background: linear-gradient(135deg, #7167ff, #328aff);
  box-shadow: 0 5px 22px #635bff45;
}

.brand-highlight {
  color: #8d91ff;
}

.back-button {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 9px;
  padding: 11px 18px;
  color: #dce0ff;
  background: #ffffff09;
  border: 1px solid #ffffff1c;
  border-radius: 12px;
  font-size: 13px;
  font-weight: 650;
  cursor: pointer;
  transition: 0.25s ease;
}

.back-button:hover {
  color: white;
  background: #7167ff25;
  border-color: #8178ff80;
  transform: translateX(-3px);
}

/* Hero */

.about-content {
  max-width: 900px;
  margin: 0 auto;
}

.hero-section {
  text-align: center;
  margin-bottom: 55px;
  animation: fade-up 0.7s ease both;
}

.hero-icon {
  position: relative;
  width: 85px;
  height: 85px;
  display: grid;
  place-items: center;
  margin: 0 auto 27px;
  border: 1px solid #8278ff50;
  border-radius: 26px;
  background: linear-gradient(145deg, #7167ff30, #328aff18);
  box-shadow: 0 0 45px #7167ff20;
  color: #a49cff;
  font-size: 35px;
}

.icon-pulse {
  position: absolute;
  inset: -7px;
  border: 1px solid #8178ff45;
  border-radius: 30px;
  animation: pulse 2.5s infinite;
}

.eyebrow {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  color: #9c96ff;
  font-size: 11px;
  font-weight: 800;
  letter-spacing: 2.5px;
}

.hero-section h1 {
  margin: 16px 0;
  color: #f5f6ff;
  font-size: clamp(30px, 5vw, 48px);
  font-weight: 850;
  letter-spacing: -1.5px;
}

.hero-section h1 span {
  color: #9992ff;
}

.hero-description {
  max-width: 570px;
  margin: 0 auto;
  color: #a6aec8;
  font-size: 15px;
  line-height: 1.9;
}

/* Description */

.description-card {
  position: relative;
  overflow: hidden;
  padding: 35px 38px;
  border: 1px solid #ffffff13;
  border-radius: 22px;
  background: linear-gradient(135deg, #171f3a, #131b32);
  box-shadow: 0 20px 55px #00000020;
  animation: fade-up 0.8s ease both;
}

.description-card::after {
  content: '';
  position: absolute;
  top: 0;
  right: 0;
  width: 180px;
  height: 180px;
  background: radial-gradient(circle, #7167ff19, transparent 70%);
  pointer-events: none;
}

.card-label {
  display: flex;
  align-items: center;
  gap: 9px;
  margin-bottom: 17px;
  color: #9992ff;
  font-size: 10px;
  font-weight: 800;
  letter-spacing: 2px;
}

.description-card h2 {
  margin: 0 0 17px;
  color: #f2f3ff;
  font-size: 25px;
  font-weight: 800;
}

.description-card p {
  position: relative;
  z-index: 1;
  line-height: 1.9;
}

.description-card .lead {
  color: #c5c9e4;
  font-size: 16px;
}

.description-text {
  margin-bottom: 0;
  color: #929bb9;
  font-size: 13px;
}

/* Principles */

.principles-section {
  margin-top: 65px;
  animation: fade-up 0.9s ease both;
}

.section-heading {
  margin-bottom: 25px;
  text-align: center;
}

.section-heading h2 {
  margin: 12px 0 8px;
  color: #f3f4ff;
  font-size: 27px;
  font-weight: 800;
}

.section-heading p {
  color: #929bb9;
  font-size: 13px;
}

.principles {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 18px;
}

.principle-card {
  position: relative;
  overflow: hidden;
  min-height: 190px;
  padding: 25px 20px;
  border: 1px solid #ffffff13;
  border-radius: 19px;
  background: #151e37;
  transition: 0.3s ease;
}

.principle-card:hover {
  transform: translateY(-7px);
  border-color: #8278ff70;
  box-shadow: 0 15px 35px #00000030;
}

.principle-icon {
  width: 48px;
  height: 48px;
  display: grid;
  place-items: center;
  margin-bottom: 20px;
  border-radius: 14px;
  font-size: 22px;
}

.efficiency .principle-icon {
  color: #ffc66d;
  background: #ffc66d18;
}

.intelligence .principle-icon {
  color: #a49cff;
  background: #8278ff20;
}

.communication .principle-icon {
  color: #66c8ff;
  background: #328aff20;
}

.principle-card h3 {
  margin: 0 0 7px;
  color: #f2f3ff;
  font-size: 16px;
  font-weight: 750;
}

.principle-card p {
  margin: 0;
  color: #929bb9;
  font-size: 12px;
}

.card-number {
  position: absolute;
  top: 18px;
  right: 19px;
  color: #ffffff20;
  font-size: 25px;
  font-weight: 850;
}

/* Technology */

.technology-card {
  display: flex;
  align-items: center;
  gap: 22px;
  margin-top: 30px;
  padding: 25px 28px;
  border: 1px solid #7167ff35;
  border-radius: 19px;
  background: linear-gradient(110deg, #7167ff13, #328aff0b);
}

.technology-icon {
  flex-shrink: 0;
  width: 55px;
  height: 55px;
  display: grid;
  place-items: center;
  border-radius: 17px;
  color: #a49cff;
  background: #7167ff20;
  font-size: 25px;
}

.technology-card h3 {
  margin: 0 0 8px;
  color: #e9eaff;
  font-size: 16px;
  font-weight: 750;
}

.technology-card p {
  margin: 0;
  color: #929bb9;
  font-size: 12px;
  line-height: 1.8;
}

/* Footer */

.about-footer {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 18px;
  margin-top: 55px;
}

.about-footer span {
  flex-shrink: 0;
  display: flex;
  align-items: center;
  gap: 8px;
  color: #929bb9;
  font-size: 11px;
}

.about-footer span i {
  color: #9992ff;
}

.footer-line {
  width: 100%;
  max-width: 120px;
  height: 1px;
  background: linear-gradient(90deg, transparent, #ffffff25, transparent);
}

/* Animations */

@keyframes fade-up {
  from {
    opacity: 0;
    transform: translateY(18px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}

@keyframes pulse {
  0%, 100% {
    transform: scale(1);
    opacity: 0.7;
  }
  50% {
    transform: scale(1.12);
    opacity: 0;
  }
}

/* Responsive */

@media (max-width: 650px) {
  .about-page {
    padding: 20px 15px 40px;
  }

  .page-header {
    margin-bottom: 48px;
  }

  .brand {
    font-size: 16px;
  }

  .brand-icon {
    width: 35px;
    height: 35px;
  }

  .back-button {
    padding: 10px 12px;
    font-size: 11px;
  }

  .hero-section {
    margin-bottom: 40px;
  }

  .description-card {
    padding: 27px 22px;
  }

  .description-card h2 {
    font-size: 21px;
  }

  .principles {
    grid-template-columns: 1fr;
    gap: 12px;
  }

  .principle-card {
    min-height: auto;
    padding: 20px;
  }

  .principle-icon {
    margin-bottom: 13px;
  }

  .technology-card {
    align-items: flex-start;
    gap: 15px;
    padding: 21px 18px;
  }

  .technology-icon {
    width: 45px;
    height: 45px;
    font-size: 21px;
  }

  .about-footer {
    gap: 10px;
  }

  .about-footer span {
    font-size: 10px;
  }
}

@media (prefers-reduced-motion: reduce) {
  *,
  *::before,
  *::after {
    animation-duration: 0.01ms !important;
    animation-iteration-count: 1 !important;
    transition-duration: 0.01ms !important;
  }
}
</style>
