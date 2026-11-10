<template>
  <div class="settings-page">
    <header class="settings-header">
      <RouterLink to="/home" class="back-link">
        <i class="bi bi-arrow-left"></i>
        <span>Back to Dashboard</span>
      </RouterLink>

      <div class="header-title">
        <span class="eyebrow">ACCOUNT PREFERENCES</span>
        <h1>Settings</h1>
        <p>Manage your profile and personal information.</p>
      </div>
    </header>

    <section class="settings-card">
      <div class="card-heading">
        <div class="heading-icon">
          <i class="bi bi-person-gear"></i>
        </div>
        <div>
          <h2>Profile Information</h2>
          <p>Update your personal profile details.</p>
        </div>
      </div>

      <div class="profile-section">
        <div class="avatar-wrapper" @click="chooseImage">
          <img
            v-if="form.image"
            :src="form.image"
            alt="Profile picture"
            class="profile-avatar"
          />
          <div v-else class="profile-placeholder">
            <i class="bi bi-person"></i>
          </div>

          <span class="avatar-edit">
            <i class="bi bi-camera-fill"></i>
          </span>

          <input
            ref="inputImage"
            type="file"
            accept="image/*"
            hidden
            @change="onFileChange"
          />
        </div>

        <div class="profile-caption">
          <strong>Profile photo</strong>
          <span>Click the image to upload a new photo</span>
          <button
            v-if="selectedFile || form.image"
            type="button"
            class="remove-photo"
            @click="removeImage"
          >
            Remove photo
          </button>
        </div>
      </div>

      <div class="form-grid">
        <div class="form-field">
          <label for="firstName">First name</label>
          <div class="input-wrapper">
            <i class="bi bi-person"></i>
            <input
              id="firstName"
              v-model.trim="form.name"
              type="text"
              placeholder="Enter your first name"
              autocomplete="given-name"
            />
          </div>
        </div>

        <div class="form-field">
          <label for="lastName">Last name</label>
          <div class="input-wrapper">
            <i class="bi bi-person-vcard"></i>
            <input
              id="lastName"
              v-model.trim="form.family"
              type="text"
              placeholder="Enter your last name"
              autocomplete="family-name"
            />
          </div>
        </div>
      </div>

      <div v-if="errorMessage" class="feedback error-feedback">
        <i class="bi bi-exclamation-circle"></i>
        {{ errorMessage }}
      </div>

      <div v-if="successMessage" class="feedback success-feedback">
        <i class="bi bi-check-circle"></i>
        {{ successMessage }}
      </div>

      <div class="form-actions">
        <button
          type="button"
          class="save-button"
          :disabled="loading || !hasChanges"
          @click="saveProfile"
        >
          <i v-if="loading" class="bi bi-arrow-repeat spinning"></i>
          <i v-else class="bi bi-check2-circle"></i>
          {{ loading ? 'Saving...' : 'Save Changes' }}
        </button>
      </div>
    </section>

    <section class="settings-card security-card">
      <div class="card-heading">
        <div class="heading-icon security-icon">
          <i class="bi bi-shield-lock"></i>
        </div>
        <div>
          <h2>Biometric Security</h2>
          <p>Manage your fingerprint authentication.</p>
        </div>
      </div>

      <div class="fingerprint-content">
        <div class="fingerprint-icon">
          <i class="bi bi-fingerprint"></i>
        </div>
        <div class="fingerprint-info">
          <strong>Fingerprint registration</strong>
          <span>Register or manage your fingerprint authentication.</span>
        </div>
      </div>

      <div class="fingerprint-component">
        <FingerRegister />
      </div>
    </section>

    <p class="settings-footer">
      <i class="bi bi-lock"></i>
      Your account information is securely managed by AnsweringMashin.
    </p>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { sendApi } from '@/plugins/api'
import FingerRegister from './finger/FingerRegister.vue'

const inputImage = ref(null)

const form = ref({
  name: '',
  family: '',
  image: ''
})

const original = ref({
  name: '',
  family: '',
  image: ''
})

const selectedFile = ref(null)
const removePhoto = ref(false)
const loading = ref(false)
const errorMessage = ref('')
const successMessage = ref('')

let previewUrl = null

const hasChanges = computed(() => {
  return (
    form.value.name !== original.value.name ||
    form.value.family !== original.value.family ||
    selectedFile.value !== null ||
    removePhoto.value
  )
})

function chooseImage() {
  inputImage.value?.click()
}

function onFileChange(event) {
  const file = event.target.files?.[0]
  if (!file) return

  if (!file.type.startsWith('image/')) {
    errorMessage.value = 'Please select a valid image file.'
    return
  }

  // محدودیت اولیه برای جلوگیری از آپلود فایل بسیار بزرگ
  if (file.size > 5 * 1024 * 1024) {
    errorMessage.value = 'Image size must be less than 5 MB.'
    event.target.value = ''
    return
  }

  clearPreviewUrl()

  selectedFile.value = file
  removePhoto.value = false
  previewUrl = URL.createObjectURL(file)
  form.value.image = previewUrl

  errorMessage.value = ''
  successMessage.value = ''
}

function removeImage() {
  clearPreviewUrl()
  selectedFile.value = null
  removePhoto.value = true
  form.value.image = ''
  if (inputImage.value) inputImage.value.value = ''
  successMessage.value = ''
}

function clearPreviewUrl() {
  if (previewUrl) {
    URL.revokeObjectURL(previewUrl)
    previewUrl = null
  }
}

function getErrorMessage(error, fallback) {
  return (
    error?.response?.data?.message ||
    error?.message ||
    fallback
  )
}

async function loadProfile() {
  loading.value = true
  errorMessage.value = ''

  try {
    const res = await sendApi({
      method: 'GET',
      url: '/user/info',
      autoCheckToken: true
    })

    if (!res?.success || !res.user) {
      throw new Error(res?.message || 'Could not load profile information.')
    }

    const user = res.user

    form.value.name = user.name ?? ''
    form.value.family = user.family ?? ''
    form.value.image = user.image ?? ''

    original.value = {
      name: form.value.name,
      family: form.value.family,
      image: form.value.image
    }

    selectedFile.value = null
    removePhoto.value = false
  } catch (error) {
    errorMessage.value = getErrorMessage(
      error,
      'Failed to load your profile.'
    )
  } finally {
    loading.value = false
  }
}

async function saveProfile() {
  if (loading.value || !hasChanges.value) return

  loading.value = true
  errorMessage.value = ''
  successMessage.value = ''

  try {
    const fd = new FormData()

    fd.append('name', form.value.name)
    fd.append('family', form.value.family)

    if (selectedFile.value) {
      fd.append('photo', selectedFile.value)
    } else if (removePhoto.value) {
      // این مقدار باید در بک‌اند پشتیبانی شود.
      fd.append('removePhoto', 'true')
    }

    const res = await sendApi({
      method: 'PUT',
      url: '/user/update',
      data: fd,
      autoCheckToken: true
    })

    if (res?.error || res?.success === false) {
      throw new Error(res?.message || 'Profile update failed.')
    }

    // اگر سرور عکس جدید را برگرداند، آدرس اصلی را جایگزین می‌کنیم.
    const serverImage = res?.user?.image || res?.image

    if (serverImage) {
      form.value.image = serverImage
    } else if (selectedFile.value) {
      // اگر سرور URL برنگرداند، پیش‌نمایش محلی را نگه می‌داریم.
      form.value.image = previewUrl || form.value.image
    } else if (removePhoto.value) {
      form.value.image = ''
    }

    original.value = {
      name: form.value.name,
      family: form.value.family,
      image: form.value.image
    }

    selectedFile.value = null
    removePhoto.value = false

    // اگر آدرس عکس سرور جایگزین پیش‌نمایش شد، URL محلی آزاد می‌شود.
    if (serverImage) clearPreviewUrl()

    successMessage.value = res?.message || 'Profile updated successfully.'
  } catch (error) {
    errorMessage.value = getErrorMessage(
      error,
      'Failed to update your profile.'
    )
  } finally {
    loading.value = false
  }
}

onMounted(loadProfile)

onUnmounted(() => {
  clearPreviewUrl()
})
</script>

<style scoped>
.settings-page {
  min-height: 100vh;
  padding: 28px 22px 36px;
  color: #e8edf8;
  background: #0b1120;
}

.settings-header {
  max-width: 850px;
  margin: 0 auto 25px;
}

.back-link {
  display: inline-flex;
  align-items: center;
  gap: 9px;
  margin-bottom: 25px;
  color: #aab7d0;
  font-size: 13px;
  text-decoration: none;
  transition: color .2s;
}

.back-link:hover {
  color: #fff;
}

.header-title .eyebrow {
  color: #818cf8;
  font-size: 10px;
  font-weight: 800;
  letter-spacing: 2px;
}

.header-title h1 {
  margin: 7px 0;
  color: #fff;
  font-size: 30px;
  font-weight: 800;
}

.header-title p {
  margin: 0;
  color: #8996ad;
  font-size: 13px;
}

.settings-card {
  max-width: 850px;
  margin: 0 auto 18px;
  padding: 25px;
  border: 1px solid rgba(148, 163, 184, .13);
  border-radius: 19px;
  background: #121b2d;
  box-shadow: 0 12px 35px rgba(0, 0, 0, .13);
}

.card-heading {
  display: flex;
  align-items: center;
  gap: 13px;
  padding-bottom: 20px;
  border-bottom: 1px solid rgba(148, 163, 184, .12);
}

.heading-icon {
  display: grid;
  width: 43px;
  height: 43px;
  flex-shrink: 0;
  place-items: center;
  border-radius: 13px;
  color: #a5b4fc;
  background: rgba(99, 102, 241, .15);
  font-size: 20px;
}

.card-heading h2 {
  margin: 0 0 5px;
  color: #f8fafc;
  font-size: 16px;
  font-weight: 750;
}

.card-heading p {
  margin: 0;
  color: #8996ad;
  font-size: 12px;
}

.profile-section {
  display: flex;
  align-items: center;
  gap: 18px;
  padding: 24px 0;
}

.avatar-wrapper {
  position: relative;
  width: 94px;
  height: 94px;
  flex-shrink: 0;
  cursor: pointer;
}

.profile-avatar,
.profile-placeholder {
  width: 100%;
  height: 100%;
  border: 3px solid rgba(129, 140, 248, .5);
  border-radius: 50%;
  object-fit: cover;
}

.profile-placeholder {
  display: grid;
  place-items: center;
  color: #a5b4fc;
  background: #202b42;
  font-size: 37px;
}

.avatar-edit {
  position: absolute;
  right: 0;
  bottom: 1px;
  display: grid;
  width: 29px;
  height: 29px;
  place-items: center;
  border: 3px solid #121b2d;
  border-radius: 50%;
  color: #fff;
  background: #6366f1;
  font-size: 11px;
}

.profile-caption {
  display: flex;
  flex-direction: column;
  gap: 5px;
}

.profile-caption strong {
  color: #f1f5f9;
  font-size: 14px;
}

.profile-caption span {
  color: #8996ad;
  font-size: 12px;
}

.remove-photo {
  width: fit-content;
  padding: 0;
  border: 0;
  color: #fca5a5;
  background: transparent;
  font-size: 11px;
  cursor: pointer;
}

.form-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 16px;
}

.form-field label {
  display: block;
  margin-bottom: 8px;
  color: #cbd5e1;
  font-size: 12px;
  font-weight: 650;
}

.input-wrapper {
  display: flex;
  align-items: center;
  gap: 10px;
  min-height: 47px;
  padding: 0 13px;
  border: 1px solid #2a3851;
  border-radius: 11px;
  color: #8493ae;
  background: #0d1627;
  transition: border-color .2s, box-shadow .2s;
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
  font-size: 13px;
}

.input-wrapper input::placeholder {
  color: #66758f;
}

.feedback {
  display: flex;
  align-items: center;
  gap: 9px;
  margin-top: 17px;
  padding: 11px 13px;
  border-radius: 9px;
  font-size: 12px;
}

.error-feedback {
  color: #fecaca;
  background: rgba(239, 68, 68, .12);
}

.success-feedback {
  color: #bbf7d0;
  background: rgba(34, 197, 94, .12);
}

.form-actions {
  display: flex;
  justify-content: flex-end;
  margin-top: 22px;
}

.save-button {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 9px;
  min-height: 43px;
  padding: 0 20px;
  border: 0;
  border-radius: 10px;
  color: #fff;
  background: linear-gradient(135deg, #6366f1, #4f46e5);
  font-size: 12px;
  font-weight: 750;
  cursor: pointer;
  transition: transform .2s, opacity .2s;
}

.save-button:hover:not(:disabled) {
  transform: translateY(-2px);
}

.save-button:disabled {
  opacity: .45;
  cursor: not-allowed;
}

.security-card {
  margin-top: 18px;
}

.security-icon {
  color: #6ee7b7;
  background: rgba(16, 185, 129, .13);
}

.fingerprint-content {
  display: flex;
  align-items: center;
  gap: 14px;
  padding: 21px 0 12px;
}

.fingerprint-icon {
  display: grid;
  width: 48px;
  height: 48px;
  flex-shrink: 0;
  place-items: center;
  border-radius: 14px;
  color: #6ee7b7;
  background: rgba(16, 185, 129, .1);
  font-size: 25px;
}

.fingerprint-info {
  display: flex;
  flex-direction: column;
  gap: 5px;
}

.fingerprint-info strong {
  color: #f1f5f9;
  font-size: 13px;
}

.fingerprint-info span {
  color: #8996ad;
  font-size: 11px;
}

.fingerprint-component {
  padding-top: 10px;
}

.settings-footer {
  display: flex;
  justify-content: center;
  align-items: center;
  gap: 7px;
  max-width: 850px;
  margin: 22px auto 0;
  color: #64748b;
  font-size: 11px;
  text-align: center;
}

.spinning {
  animation: spin 1s linear infinite;
}

@keyframes spin {
  to { transform: rotate(360deg); }
}

@media (max-width: 560px) {
  .settings-page {
    padding: 20px 13px 28px;
  }

  .settings-card {
    padding: 19px 15px;
    border-radius: 15px;
  }

  .header-title h1 {
    font-size: 26px;
  }

  .form-grid {
    grid-template-columns: 1fr;
    gap: 13px;
  }

  .profile-section {
    padding: 20px 0;
  }

  .form-actions {
    justify-content: stretch;
  }

  .save-button {
    width: 100%;
  }
}
</style>