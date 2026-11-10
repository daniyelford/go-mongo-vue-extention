<template>
  <form class="code-form" @submit.prevent="$emit('submit')">
    <div class="code-heading">
      <div class="code-icon">
        <i class="bi bi-chat-square-dots"></i>
      </div>

      <h3>Verify your number</h3>
      <p>Enter the 6-digit code sent to</p>

      <div class="mobile-display">
        <i class="bi bi-phone"></i>
        <strong>{{ props.mobile }}</strong>
        <button
          type="button"
          class="edit-mobile"
          :disabled="props.loading"
          @click="editMobile"
        >
          Change
        </button>
      </div>
    </div>

    <div class="otp-section">
      <label>Verification code</label>

      <Vue3OtpInput
        ref="otpInput"
        v-model:value="localCode"
        :num-inputs="6"
        :should-auto-focus="true"
        input-classes="otp-input"
        separator=""
        @on-change="onCodeChange"
        @on-complete="onCodeComplete"
      />
    </div>

    <button
      type="button"
      class="resend-button"
      :disabled="props.disableResend || props.loading"
      @click="resendCode"
    >
        <i class="bi bi-arrow-clockwise"></i>

        { props.loading ? 'Please wait...': props.disableResend
            ? `Resend available in ${props.resendTimerEnd || 0}s`
            : 'Didn't receive the code? Resend'
        }
    </button>

    <button
      type="submit"
      class="verify-button"
      :disabled="props.loading || localCode.length !== 6"
    >
      <i v-if="props.loading" class="bi bi-arrow-repeat spinning"></i>
      <i v-else class="bi bi-shield-check"></i>

      {{ props.loading ? 'Verifying...' : 'Verify and Login' }}
    </button>

    <p class="code-hint">
      <i class="bi bi-info-circle"></i>
      The verification code is valid only for a limited time.
    </p>
  </form>
</template>

<script setup>
import { ref, watch, onMounted, onUnmounted } from 'vue'
import Vue3OtpInput from 'vue3-otp-input'

const props = defineProps({
  code: {
    type: String,
    default: ''
  },
  loading: Boolean,
  mobile: String,
  resendTimerEnd: Number,
  disableResend: Boolean
})

const emit = defineEmits([
  'update:code',
  'submit',
  'resend',
  'edit'
])

const otpInput = ref(null)
const localCode = ref(props.code || '')

let otpAbortController = null

watch(() => props.code, (value) => {
  const normalized = String(value || '').replace(/\D/g, '').slice(0, 6)
  if (normalized !== localCode.value) {
    localCode.value = normalized
  }
})

function onCodeChange(value) {
  const normalized = Array.isArray(value)
    ? value.join('')
    : String(value || '')

  localCode.value = normalized.replace(/\D/g, '').slice(0, 6)
  emit('update:code', localCode.value)
}

function onCodeComplete(value) {
  onCodeChange(value)

  if (localCode.value.length === 6 && !props.loading) {
    emit('submit')
  }
}

function resendCode() {
  emit('resend')
}

function editMobile() {
  emit('edit')
}

function applyOtp(value) {
  const normalized = String(value || '').replace(/\D/g, '').slice(0, 6)
  if (normalized.length !== 6) return

  localCode.value = normalized
  emit('update:code', normalized)
  emit('submit')
}

onMounted(() => {
  if (!('OTPCredential' in window) || !('credentials' in navigator)) {
    return
  }

  otpAbortController = new AbortController()

  navigator.credentials.get({
    otp: { transport: ['sms'] },
    signal: otpAbortController.signal
  })
    .then((credential) => {
      if (credential?.code) {
        applyOtp(credential.code)
      }
    })
    .catch((error) => {
      if (error?.name !== 'AbortError') {
        console.debug('WebOTP is unavailable:', error)
      }
    })
})

onUnmounted(() => {
  otpAbortController?.abort()
})
</script>

<style>
.auth-card .otp-input-container {
  display: flex !important;
  justify-content: space-between !important;
  gap: 7px !important;
  width: 100%;
}

.auth-card .otp-input {
  width: 100% !important;
  min-width: 0;
  height: 49px !important;
  border: 1px solid #33415b !important;
  border-radius: 10px !important;
  outline: none !important;
  color: #fff !important;
  background: #0d1627 !important;
  font-size: 19px !important;
  font-weight: 750;
  text-align: center;
  transition: border-color .2s, box-shadow .2s;
}

.auth-card .otp-input:focus {
  border-color: #818cf8 !important;
  box-shadow: 0 0 0 3px rgba(99, 102, 241, .13);
}

@media (max-width: 360px) {
  .auth-card .otp-input-container {
    gap: 4px !important;
  }

  .auth-card .otp-input {
    height: 43px !important;
    font-size: 16px !important;
  }
}
</style>

<style scoped>
.code-form {
  width: 100%;
}

.code-heading {
  text-align: center;
}

.code-icon {
  display: grid;
  width: 43px;
  height: 43px;
  margin: 0 auto 11px;
  place-items: center;
  border-radius: 13px;
  color: #a5b4fc;
  background: rgba(99, 102, 241, .13);
  font-size: 20px;
}

.code-heading h3 {
  margin: 0 0 6px;
  color: #f1f5f9;
  font-size: 14px;
  font-weight: 750;
}

.code-heading p {
  margin: 0;
  color: #8996ad;
  font-size: 11px;
}

.mobile-display {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  margin: 11px 0 20px;
  padding: 8px 11px;
  border: 1px solid rgba(129, 140, 248, .2);
  border-radius: 9px;
  color: #c7d2fe;
  background: rgba(99, 102, 241, .09);
  font-size: 11px;
}

.mobile-display strong {
  color: #e2e8f0;
  font-size: 11px;
}

.edit-mobile {
  padding: 0;
  border: 0;
  color: #a5b4fc;
  background: transparent;
  font-size: 10px;
  cursor: pointer;
}

.edit-mobile:disabled {
  opacity: .5;
  cursor: not-allowed;
}

.otp-section {
  margin-top: 3px;
}

.otp-section label {
  display: block;
  margin-bottom: 10px;
  color: #cbd5e1;
  font-size: 11px;
  font-weight: 650;
}

.resend-button {
  display: flex;
  width: 100%;
  align-items: center;
  justify-content: center;
  gap: 7px;
  margin: 15px 0;
  padding: 8px;
  border: 0;
  color: #a5b4fc;
  background: transparent;
  font-size: 11px;
  cursor: pointer;
}

.resend-button:disabled {
  color: #64748b;
  cursor: not-allowed;
}

.verify-button {
  display: flex;
  width: 100%;
  min-height: 46px;
  align-items: center;
  justify-content: center;
  gap: 9px;
  border: 0;
  border-radius: 10px;
  color: #fff;
  background: linear-gradient(135deg, #10b981, #059669);
  font-size: 12px;
  font-weight: 750;
  cursor: pointer;
  transition: opacity .2s, transform .2s;
}

.verify-button:hover:not(:disabled) {
  transform: translateY(-2px);
}

.verify-button:disabled {
  opacity: .45;
  cursor: not-allowed;
}

.code-hint {
  display: flex;
  align-items: flex-start;
  gap: 7px;
  margin: 13px 0 0;
  color: #71819b;
  font-size: 10px;
  line-height: 1.6;
}

.code-hint i {
  color: #a5b4fc;
}

.spinning {
  animation: spin 1s linear infinite;
}

@keyframes spin {
  to { transform: rotate(360deg); }
}
</style>