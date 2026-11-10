<template>
  <main class="auth-page">
    <div class="auth-glow glow-one"></div>
    <div class="auth-glow glow-two"></div>

    <section class="auth-card">
      <div class="brand">
        <div class="brand-icon">
          <i class="bi bi-headset"></i>
        </div>
        <span>Answering<span class="brand-accent">Mashin</span></span>
      </div>

      <div class="auth-intro">
        <div class="intro-icon">
          <i class="bi bi-shield-check"></i>
        </div>
        <span class="eyebrow">SECURE ACCESS</span>
        <h1>Welcome back</h1>
        <p>
          Sign in to manage your AI phone assistant
          and your knowledge base.
        </p>
      </div>

      <div class="step-indicator">
        <div class="step-item" :class="{ active: step === 1, completed: step === 2 }">
          <span class="step-number">
            <i v-if="step === 2" class="bi bi-check"></i>
            <template v-else>1</template>
          </span>
          <span>Phone number</span>
        </div>

        <div class="step-line" :class="{ completed: step === 2 }"></div>

        <div class="step-item" :class="{ active: step === 2 }">
          <span class="step-number">2</span>
          <span>Verification</span>
        </div>
      </div>

      <div v-if="error" class="auth-error" role="alert">
        <i class="bi bi-exclamation-circle-fill"></i>
        <span>{{ error }}</span>
      </div>

      <div class="auth-form">
        <Transition name="auth-step" mode="out-in">
          <LoginMobileInput
            v-if="step === 1"
            key="mobile"
            :countries-code="countriesCode"
            :country="country"
            :mobile="mobile"
            :loading="loading"
            :disable-send="disableSend"
            :timer-end="sendTimerEnd"
            @update:country="country = $event"
            @update:mobile="mobile = $event"
            @submit="sendMobile"
          />

          <LoginMobileCode
            v-else
            key="code"
            :code="code"
            :loading="loading"
            :resend-timer-end="resendTimerEnd"
            :disable-resend="resendDisabled"
            :mobile="country + ' ' + mobile"
            @update:code="code = $event"
            @submit="verifyCode"
            @resend="resendCode"
            @edit="editMobile"
          />
        </Transition>
      </div>

      <div
        v-if="loading || disableSend"
        class="security-note"
      >
        <i class="bi bi-info-circle"></i>
        <span>
          Please wait before requesting another verification code.
        </span>
      </div>

      <div v-if="step === 1" class="finger-login-section">
        <div class="divider-label">
          <span></span>
          <small>OR USE BIOMETRICS</small>
          <span></span>
        </div>
        <FingerLogin :mobile="country + mobile" />
      </div>

      <footer class="auth-footer">
        <i class="bi bi-lock-fill"></i>
        Your connection is protected and encrypted.
      </footer>
    </section>

    <p class="outside-caption">
      Intelligent call answering. Available whenever you need it.
    </p>
  </main>
</template>

<script setup>
import { ref, onMounted, onUnmounted } from 'vue'
import { useRouter } from 'vue-router'

import {
  sendApi,
  resetSessionExpiredState
} from '@/plugins/api'

import { setTokens } from '@/plugins/authStorage'
import { countriesCode } from '@/composables/countries'

import FingerLogin from '@/components/user/finger/FingerLogin.vue'
import LoginMobileInput from '@/components/user/login/LoginMobileInput.vue'
import LoginMobileCode from '@/components/user/login/LoginMobileCode.vue'

const router = useRouter()

const step = ref(1)
const country = ref('+98')
const mobile = ref('')
const code = ref('')

const error = ref('')
const loading = ref(false)

const disableSend = ref(false)
const resendDisabled = ref(false)

const sendTimerEnd = ref(null)
const resendTimerEnd = ref(null)

let sendTimerId = null
let resendTimerId = null

function getErrorMessage(message) {
  if (typeof message === 'string') return message

  if (message && typeof message === 'object') {
    return message.message || message.error || 'An unexpected error occurred.'
  }

  return 'An unexpected error occurred.'
}

function clearSendTimer() {
  if (sendTimerId !== null) {
    clearInterval(sendTimerId)
    sendTimerId = null
  }
}

function clearResendTimer() {
  if (resendTimerId !== null) {
    clearInterval(resendTimerId)
    resendTimerId = null
  }
}

function startSendTimer(durationMs = 15000) {
  clearSendTimer()

  const endTime = Date.now() + durationMs
  disableSend.value = true
  localStorage.setItem('sendTimerEnd', String(endTime))

  function updateTimer() {
    const remaining = Math.max(
      Math.ceil((endTime - Date.now()) / 1000),
      0
    )

    sendTimerEnd.value = remaining

    if (remaining <= 0) {
      clearSendTimer()
      disableSend.value = false
      sendTimerEnd.value = null
      localStorage.removeItem('sendTimerEnd')
    }
  }

  updateTimer()

  if (durationMs > 0) {
    sendTimerId = setInterval(updateTimer, 1000)
  }
}

function startResendTimer(durationMs = 60000) {
  clearResendTimer()

  const endTime = Date.now() + durationMs
  resendDisabled.value = true
  localStorage.setItem('resendTimerEnd', String(endTime))

  function updateTimer() {
    const remaining = Math.max(
      Math.ceil((endTime - Date.now()) / 1000),
      0
    )

    resendTimerEnd.value = remaining

    if (remaining <= 0) {
      clearResendTimer()
      resendDisabled.value = false
      resendTimerEnd.value = null
      localStorage.removeItem('resendTimerEnd')
    }
  }

  updateTimer()

  if (durationMs > 0) {
    resendTimerId = setInterval(updateTimer, 1000)
  }
}

async function sendMobile() {
  if (disableSend.value || loading.value) return

  error.value = ''

  if (!mobile.value.trim()) {
    error.value = 'Please enter your mobile number.'
    return
  }

  loading.value = true

  try {
    const res = await sendApi({
      method: 'POST',
      url: '/login/send',
      data: {
        country: country.value,
        mobile: mobile.value.trim()
      }
    })

    if (res?.error || res?.success === false) {
      error.value = getErrorMessage(res.message)

      if (error.value.toLowerCase().includes('please wait')) {
        startSendTimer(15000)
      }

      if (error.value.toLowerCase().includes('too many requests')) {
        startResendTimer(300000)
      }

      return
    }

    step.value = 2
    code.value = ''

    localStorage.setItem('loginStep', '2')
    localStorage.setItem('loginMobile', mobile.value)

    startSendTimer()
    startResendTimer()
  } catch (err) {
    error.value = getErrorMessage(err?.response?.data?.message || err.message)
  } finally {
    loading.value = false
  }
}

async function resendCode() {
  if (resendDisabled.value || loading.value) return

  if (!mobile.value.trim()) {
    step.value = 1
    code.value = ''
    localStorage.setItem('loginStep', '1')
    error.value = 'Please enter your mobile number.'
    return
  }

  error.value = ''
  loading.value = true

  try {
    const res = await sendApi({
      method: 'POST',
      url: '/login/send',
      data: {
        country: country.value,
        mobile: mobile.value.trim()
      }
    })

    if (res?.error || res?.success === false) {
      error.value = getErrorMessage(res.message)

      if (error.value.toLowerCase().includes('too many requests')) {
        startSendTimer(150000)
        startResendTimer(150000)
      }

      return
    }

    startResendTimer()
  } catch (err) {
    error.value = getErrorMessage(err?.response?.data?.message || err.message)
  } finally {
    loading.value = false
  }
}

async function verifyCode() {
  if (loading.value) return

  if (!/^\d{6}$/.test(code.value)) {
    error.value = 'Please enter the 6-digit verification code.'
    return
  }

  error.value = ''
  loading.value = true

  try {
    const res = await sendApi({
      method: 'POST',
      url: '/login/verify',
      data: {
        country: country.value,
        mobile: mobile.value,
        code: code.value
      }
    })

    if (res?.error || res?.success === false) {
      error.value = getErrorMessage(res.message)

      if (error.value.toLowerCase().includes('too many wrong attempts')) {
        step.value = 1
        code.value = ''
        localStorage.setItem('loginStep', '1')
        startSendTimer(120000)
      }

      return
    }

    if (!res?.accessToken || !res?.refreshToken) {
      error.value = 'Invalid authentication response from server.'
      return
    }

    await setTokens(res.accessToken, res.refreshToken)
    await resetSessionExpiredState()

    localStorage.setItem('loginStep', '1')
    localStorage.removeItem('loginMobile')
    localStorage.removeItem('sendTimerEnd')
    localStorage.removeItem('resendTimerEnd')

    clearSendTimer()
    clearResendTimer()

    disableSend.value = false
    resendDisabled.value = false

    if (res.newUser) {
      await router.replace({ name: 'register' })
    } else {
      await router.replace({ name: 'home' })
    }
  } catch (err) {
    error.value = getErrorMessage(err?.response?.data?.message || err.message)
  } finally {
    loading.value = false
  }
}

function editMobile() {
  if (loading.value) return

  step.value = 1
  code.value = ''
  localStorage.setItem('loginStep', '1')
  startSendTimer()
}

function restoreLoginState() {
  const savedStep = localStorage.getItem('loginStep')
  const savedMobile = localStorage.getItem('loginMobile')

  const savedSendEnd = Number(localStorage.getItem('sendTimerEnd'))
  const savedResendEnd = Number(localStorage.getItem('resendTimerEnd'))

  if (savedMobile) mobile.value = savedMobile

  step.value = savedStep === '2' && savedMobile ? 2 : 1

  if (savedSendEnd > Date.now()) {
    startSendTimer(savedSendEnd - Date.now())
  } else {
    localStorage.removeItem('sendTimerEnd')
    disableSend.value = false
  }

  if (savedResendEnd > Date.now()) {
    startResendTimer(savedResendEnd - Date.now())
  } else {
    localStorage.removeItem('resendTimerEnd')
    resendDisabled.value = false
  }
}

onMounted(restoreLoginState)

onUnmounted(() => {
  clearSendTimer()
  clearResendTimer()
})
</script>

<style scoped>
.auth-page {
  position: relative;
  display: flex;
  min-height: 100vh;
  align-items: center;
  justify-content: center;
  overflow: hidden;
  padding: 28px 16px;
  color: #e8edf8;
  background: #0b1120;
}

.auth-glow {
  position: absolute;
  width: 280px;
  height: 280px;
  border-radius: 50%;
  filter: blur(100px);
  pointer-events: none;
}

.glow-one {
  top: -120px;
  right: -90px;
  background: rgba(99, 102, 241, .18);
}

.glow-two {
  bottom: -140px;
  left: -100px;
  background: rgba(14, 165, 233, .1);
}

.auth-card {
  position: relative;
  z-index: 1;
  width: 100%;
  max-width: 430px;
  padding: 30px;
  border: 1px solid rgba(148, 163, 184, .16);
  border-radius: 22px;
  background: rgba(18, 27, 45, .96);
  box-shadow: 0 25px 80px rgba(0, 0, 0, .3);
}

.brand {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 10px;
  color: #f8fafc;
  font-size: 17px;
  font-weight: 850;
}

.brand-icon {
  display: grid;
  width: 38px;
  height: 38px;
  place-items: center;
  border-radius: 12px;
  color: #fff;
  background: linear-gradient(135deg, #818cf8, #4f46e5);
  font-size: 18px;
}

.brand-accent {
  color: #a5b4fc;
}

.auth-intro {
  margin: 27px 0 22px;
  text-align: center;
}

.intro-icon {
  display: grid;
  width: 55px;
  height: 55px;
  margin: 0 auto 13px;
  place-items: center;
  border: 1px solid rgba(129, 140, 248, .2);
  border-radius: 17px;
  color: #a5b4fc;
  background: rgba(99, 102, 241, .13);
  font-size: 25px;
}

.eyebrow {
  color: #818cf8;
  font-size: 9px;
  font-weight: 850;
  letter-spacing: 2px;
}

.auth-intro h1 {
  margin: 7px 0;
  color: #fff;
  font-size: 25px;
  font-weight: 850;
}

.auth-intro p {
  max-width: 300px;
  margin: 0 auto;
  color: #91a0b8;
  font-size: 12px;
  line-height: 1.7;
}

.step-indicator {
  display: flex;
  align-items: center;
  justify-content: center;
  margin: 23px 0;
}

.step-item {
  display: flex;
  align-items: center;
  gap: 7px;
  color: #71819b;
  font-size: 10px;
  white-space: nowrap;
}

.step-number {
  display: grid;
  width: 25px;
  height: 25px;
  place-items: center;
  border: 1px solid #39465e;
  border-radius: 50%;
  color: #94a3b8;
  background: #18243a;
  font-size: 11px;
  font-weight: 800;
}

.step-item.active {
  color: #c7d2fe;
}

.step-item.active .step-number,
.step-item.completed .step-number {
  border-color: #6366f1;
  color: #fff;
  background: #4f46e5;
}

.step-line {
  width: 35px;
  height: 1px;
  margin: 0 10px;
  background: #39465e;
}

.step-line.completed {
  background: #6366f1;
}

.auth-error {
  display: flex;
  align-items: flex-start;
  gap: 9px;
  margin: 14px 0;
  padding: 11px 12px;
  border: 1px solid rgba(248, 113, 113, .2);
  border-radius: 10px;
  color: #fecaca;
  background: rgba(239, 68, 68, .1);
  font-size: 11px;
  line-height: 1.6;
}

.auth-error i {
  margin-top: 1px;
}

.auth-form {
  min-height: 145px;
}

.security-note {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-top: 13px;
  color: #91a0b8;
  font-size: 10px;
  line-height: 1.5;
}

.security-note i {
  color: #a5b4fc;
}

.finger-login-section {
  margin-top: 22px;
}

.divider-label {
  display: flex;
  align-items: center;
  gap: 10px;
  margin-bottom: 17px;
}

.divider-label span {
  flex: 1;
  height: 1px;
  background: rgba(148, 163, 184, .17);
}

.divider-label small {
  color: #71819b;
  font-size: 9px;
  letter-spacing: 1px;
}

.auth-footer {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 7px;
  margin-top: 25px;
  padding-top: 17px;
  border-top: 1px solid rgba(148, 163, 184, .12);
  color: #71819b;
  font-size: 10px;
}

.auth-footer i {
  color: #6ee7b7;
}

.outside-caption {
  position: absolute;
  bottom: 12px;
  left: 12px;
  right: 12px;
  color: #52617a;
  font-size: 10px;
  text-align: center;
}

.auth-step-enter-active,
.auth-step-leave-active {
  transition: opacity .15s ease, transform .15s ease;
}

.auth-step-enter-from {
  opacity: 0;
  transform: translateY(8px);
}

.auth-step-leave-to {
  opacity: 0;
  transform: translateY(-8px);
}

@media (max-width: 480px) {
  .auth-card {
    padding: 24px 18px;
    border-radius: 18px;
  }

  .auth-intro h1 {
    font-size: 23px;
  }
}
</style>