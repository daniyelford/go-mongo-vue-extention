<template>
  <form class="mobile-form" @submit.prevent="$emit('submit')">
    <div class="form-heading">
      <h3>Enter your phone number</h3>
      <p>We'll send you a one-time verification code.</p>
    </div>

    <div class="phone-fields">
      <div class="field-group country-field">
        <label for="country-select">Country code</label>
        <div class="select-wrapper">
          <v-select
            id="country-select"
            v-model="innerCountry"
            :options="props.countriesCode"
            :reduce="option => option.value"
            label="text"
            :searchable="true"
            :clearable="false"
            placeholder="Code"
          />
        </div>
      </div>

      <div class="field-group mobile-field">
        <label for="mobile-input">Mobile number</label>
        <div class="input-wrapper">
          <i class="bi bi-phone"></i>
          <input
            id="mobile-input"
            v-model="innerMobile"
            type="tel"
            inputmode="tel"
            autocomplete="tel-national"
            placeholder="Enter mobile number"
            required
          />
        </div>
      </div>
    </div>

    <button
      type="submit"
      class="primary-auth-button"
      :disabled="props.loading || props.disableSend || !innerMobile.trim()"
    >
      <i v-if="props.loading" class="bi bi-arrow-repeat spinning"></i>
      <i v-else class="bi bi-send"></i>

      <span>
        {{
          props.loading
            ? 'Sending code...'
            : props.disableSend
              ? `Try again in ${props.timerEnd || 0}s`
              : 'Send verification code'
        }}
      </span>
    </button>

    <p class="form-hint">
      <i class="bi bi-shield-check"></i>
      Your phone number is only used for account verification.
    </p>
  </form>
</template>

<script setup>
import { ref, watch } from 'vue'
import vSelect from 'vue-select'
import 'vue-select/dist/vue-select.css'

const props = defineProps({
  countriesCode: {
    type: Array,
    default: () => []
  },
  country: {
    type: String,
    default: '+98'
  },
  mobile: {
    type: String,
    default: ''
  },
  loading: Boolean,
  disableSend: Boolean,
  timerEnd: Number
})

const emit = defineEmits([
  'update:country',
  'update:mobile',
  'submit'
])

const innerCountry = ref(props.country)
const innerMobile = ref(props.mobile)

watch(() => props.country, (value) => {
  innerCountry.value = value
})

watch(() => props.mobile, (value) => {
  innerMobile.value = value
})

watch(innerCountry, (value) => {
  emit('update:country', value)
})

watch(innerMobile, (value) => {
  emit('update:mobile', value)
})
</script>

<style scoped>
.mobile-form {
  width: 100%;
}

.form-heading {
  margin-bottom: 19px;
}

.form-heading h3 {
  margin: 0 0 6px;
  color: #f1f5f9;
  font-size: 14px;
  font-weight: 750;
}

.form-heading p {
  margin: 0;
  color: #8996ad;
  font-size: 11px;
  line-height: 1.6;
}

.phone-fields {
  display: grid;
  grid-template-columns: minmax(105px, .85fr) minmax(0, 1.5fr);
  gap: 10px;
  margin-bottom: 18px;
}

.field-group label {
  display: block;
  margin-bottom: 8px;
  color: #cbd5e1;
  font-size: 11px;
  font-weight: 650;
}

.input-wrapper,
.select-wrapper {
  min-height: 46px;
  border: 1px solid #33415b;
  border-radius: 10px;
  background: #0d1627;
}

.input-wrapper {
  display: flex;
  align-items: center;
  gap: 9px;
  padding: 0 11px;
  color: #8796af;
}

.input-wrapper:focus-within {
  border-color: #818cf8;
  box-shadow: 0 0 0 3px rgba(99, 102, 241, .12);
}

.input-wrapper input {
  width: 100%;
  min-width: 0;
  border: 0;
  outline: 0;
  color: #f8fafc;
  background: transparent;
  font-size: 12px;
}

.input-wrapper input::placeholder {
  color: #66758f;
}

.select-wrapper {
  display: flex;
  align-items: center;
  padding: 0 7px;
}

.primary-auth-button {
  display: flex;
  width: 100%;
  min-height: 46px;
  align-items: center;
  justify-content: center;
  gap: 9px;
  border: 0;
  border-radius: 10px;
  color: #fff;
  background: linear-gradient(135deg, #6366f1, #4f46e5);
  font-size: 12px;
  font-weight: 750;
  cursor: pointer;
  transition: opacity .2s, transform .2s;
}

.primary-auth-button:hover:not(:disabled) {
  transform: translateY(-2px);
}

.primary-auth-button:disabled {
  opacity: .45;
  cursor: not-allowed;
}

.form-hint {
  display: flex;
  align-items: flex-start;
  gap: 7px;
  margin: 13px 0 0;
  color: #71819b;
  font-size: 10px;
  line-height: 1.6;
}

.form-hint i {
  color: #6ee7b7;
}

.spinning {
  animation: spin 1s linear infinite;
}

@keyframes spin {
  to { transform: rotate(360deg); }
}
</style>

<style>
/* Dark theme for vue-select */
.auth-card .vs__dropdown-toggle {
  min-height: 44px;
  padding: 0 5px;
  border: 0;
  border-radius: 9px;
  color: #f8fafc;
}

.auth-card .vs__selected,
.auth-card .vs__search {
  color: #f8fafc;
  font-size: 12px;
}

.auth-card .vs__search::placeholder {
  color: #71819b;
}

.auth-card .vs__actions {
  padding-right: 2px;
}

.auth-card .vs__open-indicator {
  fill: #94a3b8;
}

.auth-card .vs__dropdown-menu {
  max-height: 190px;
  border: 1px solid #33415b;
  border-radius: 9px;
  color: #e2e8f0;
  background: #18243a;
  font-size: 12px;
}

.auth-card .vs__dropdown-option {
  color: #e2e8f0;
}

.auth-card .vs__dropdown-option--highlight {
  color: #fff;
  background: #4f46e5;
}

.auth-card .vs__no-options {
  color: #94a3b8;
}
</style>