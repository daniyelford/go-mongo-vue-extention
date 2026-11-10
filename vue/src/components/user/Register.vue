<template>
  <main class="register-page">
    <div class="register-glow"></div>

    <section class="register-card">
      <div class="brand">
        <div class="brand-icon">
          <i class="bi bi-headset"></i>
        </div>
        <span>Answering<span class="brand-accent">Mashin</span></span>
      </div>

      <div class="register-intro">
        <div class="intro-icon">
          <i class="bi bi-person-plus"></i>
        </div>
        <span class="eyebrow">COMPLETE YOUR ACCOUNT</span>
        <h1>Create your profile</h1>
        <p>
          Just a few details before you start using
          your AI phone assistant.
        </p>
      </div>

      <form class="register-form" @submit.prevent="handleRegister">
        <div class="photo-section">
          <button
            type="button"
            class="photo-picker"
            :disabled="loading"
            aria-label="Choose profile photo"
            @click="fileInput?.click()"
          >
            <img
              v-if="preview"
              :src="preview"
              alt="Profile preview"
              class="photo-preview"
            />

            <div v-else class="photo-placeholder">
              <i class="bi bi-person"></i>
            </div>

            <span class="photo-camera">
              <i class="bi bi-camera-fill"></i>
            </span>
          </button>

          <input
            ref="fileInput"
            type="file"
            accept="image/*"
            hidden
            @change="onFileChange"
          />

          <strong>Profile photo</strong>
          <span class="photo-hint">Optional · JPG, PNG or WebP</span>

          <button
            v-if="preview"
            type="button"
            class="remove-photo"
            @click="removePhoto"
          >
            Remove photo
          </button>
        </div>

        <div class="register-fields">
          <div class="field-group">
            <label for="register-name">First name</label>
            <div class="input-wrapper">
              <i class="bi bi-person"></i>
              <input
                id="register-name"
                v-model.trim="form.name"
                type="text"
                autocomplete="given-name"
                placeholder="Enter your first name"
                required
                maxlength="80"
              />
            </div>
          </div>

          <div class="field-group">
            <label for="register-family">Last name</label>
            <div class="input-wrapper">
              <i class="bi bi-person-vcard"></i>
              <input
                id="register-family"
                v-model.trim="form.family"
                type="text"
                autocomplete="family-name"
                placeholder="Enter your last name"
                required
                maxlength="80"
              />
            </div>
          </div>
        </div>

        <div v-if="error" class="register-error" role="alert">
          <i class="bi bi-exclamation-circle-fill"></i>
          <span>{{ error }}</span>
        </div>

        <div v-if="success" class="register-success">
          <i class="bi bi-check-circle-fill"></i>
          <span>{{ success }}</span>
        </div>

        <button
          type="submit"
          class="register-button"
          :disabled="loading || !form.name || !form.family"
        >
          <i v-if="loading" class="bi bi-arrow-repeat spinning"></i>
          <i v-else class="bi bi-check2-circle"></i>

          {{ loading ? 'Creating your profile...' : 'Complete registration' }}
        </button>
      </form>

      <div class="register-footer">
        <i class="bi bi-shield-lock"></i>
        Your profile information is securely stored.
      </div>
    </section>
  </main>
</template>

<script setup>
import { ref, onUnmounted } from 'vue'
import { useRouter } from 'vue-router'
import { sendApi } from '@/plugins/api'

const router = useRouter()

const error = ref('')
const success = ref('')
const loading = ref(false)

const form = ref({
  name: '',
  family: '',
  photo: null
})

const preview = ref(null)
const fileInput = ref(null)

let previewUrl = null

function clearPreview() {
  if (previewUrl) {
    URL.revokeObjectURL(previewUrl)
    previewUrl = null
  }
}

function compressImage(file, maxWidth = 800, quality = 0.75) {
  return new Promise((resolve, reject) => {
    const image = new Image()
    const reader = new FileReader()

    reader.onerror = () => reject(new Error('Could not read the image.'))

    reader.onload = () => {
      image.onerror = () => reject(new Error('Invalid image file.'))
      image.src = reader.result
    }

    image.onload = () => {
      try {
        const canvas = document.createElement('canvas')
        const context = canvas.getContext('2d')

        if (!context) {
          reject(new Error('Image processing is not supported.'))
          return
        }

        const scale = Math.min(1, maxWidth / image.width)
        const width = Math.round(image.width * scale)
        const height = Math.round(image.height * scale)

        canvas.width = width
        canvas.height = height

        context.drawImage(image, 0, 0, width, height)

        canvas.toBlob(
          (blob) => {
            if (!blob) {
              reject(new Error('Image compression failed.'))
              return
            }

            const compressedFile = new File(
              [blob],
              'profile-photo.jpg',
              { type: 'image/jpeg' }
            )

            resolve(compressedFile)
          },
          'image/jpeg',
          quality
        )
      } catch (err) {
        reject(err)
      }
    }

    reader.readAsDataURL(file)
  })
}

async function onFileChange(event) {
  const file = event.target.files?.[0]
  if (!file) return

  error.value = ''
  success.value = ''

  if (!file.type.startsWith('image/')) {
    error.value = 'Please choose a valid image file.'
    event.target.value = ''
    return
  }

  if (file.size > 10 * 1024 * 1024) {
    error.value = 'Image size must be less than 10 MB.'
    event.target.value = ''
    return
  }

  try {
    const compressed = await compressImage(file)

    clearPreview()
    form.value.photo = compressed
    previewUrl = URL.createObjectURL(compressed)
    preview.value = previewUrl
  } catch (err) {
    console.error('Image compression error:', err)
    error.value = err.message || 'Image processing failed.'
  }
}

function removePhoto() {
  clearPreview()
  preview.value = null
  form.value.photo = null

  if (fileInput.value) {
    fileInput.value.value = ''
  }
}

function getErrorMessage(value) {
  if (typeof value === 'string') return value

  if (value && typeof value === 'object') {
    return value.message || value.error || 'Registration failed.'
  }

  return 'Registration failed. Please try again.'
}

async function handleRegister() {
  if (loading.value) return

  error.value = ''
  success.value = ''

  if (!form.value.name.trim() || !form.value.family.trim()) {
    error.value = 'Please enter your first and last name.'
    return
  }

  loading.value = true

  try {
    const data = new FormData()

    data.append('name', form.value.name.trim())
    data.append('family', form.value.family.trim())

    if (form.value.photo) {
      data.append('photo', form.value.photo)
    }

    const res = await sendApi({
      method: 'POST',
      url: '/register/save',
      data,
      autoCheckToken: true
    })

    if (res?.error || res?.success !== true) {
      throw new Error(
        getErrorMessage(res?.message || res?.error)
      )
    }

    success.value = 'Your profile has been created successfully.'

    clearPreview()

    form.value = {
      name: '',
      family: '',
      photo: null
    }

    preview.value = null

    if (fileInput.value) {
      fileInput.value.value = ''
    }

    await router.replace({ name: 'home' })
  } catch (err) {
    console.error('Registration failed:', err)

    error.value = getErrorMessage(
      err?.response?.data?.message || err.message
    )
  } finally {
    loading.value = false
  }
}

onUnmounted(() => {
  clearPreview()
})
</script>

<style scoped>
.register-page {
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

.register-glow {
  position: absolute;
  top: -140px;
  left: 50%;
  width: 320px;
  height: 320px;
  border-radius: 50%;
  background: rgba(99, 102, 241, .17);
  filter: blur(110px);
  transform: translateX(-50%);
  pointer-events: none;
}

.register-card {
  position: relative;
  z-index: 1;
  width: 100%;
  max-width: 440px;
  padding: 29px;
  border: 1px solid rgba(148, 163, 184, .16);
  border-radius: 22px;
  background: rgba(18, 27, 45, .97);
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

.register-intro {
  margin: 25px 0 18px;
  text-align: center;
}

.intro-icon {
  display: grid;
  width: 52px;
  height: 52px;
  margin: 0 auto 12px;
  place-items: center;
  border: 1px solid rgba(129, 140, 248, .2);
  border-radius: 16px;
  color: #a5b4fc;
  background: rgba(99, 102, 241, .13);
  font-size: 23px;
}

.eyebrow {
  color: #818cf8;
  font-size: 9px;
  font-weight: 850;
  letter-spacing: 2px;
}

.register-intro h1 {
  margin: 7px 0;
  color: #fff;
  font-size: 24px;
  font-weight: 850;
}

.register-intro p {
  max-width: 310px;
  margin: 0 auto;
  color: #91a0b8;
  font-size: 11px;
  line-height: 1.7;
}

.photo-section {
  display: flex;
  align-items: center;
  flex-direction: column;
  margin: 20px 0 23px;
}

.photo-picker {
  position: relative;
  width: 94px;
  height: 94px;
  padding: 0;
  border: 0;
  border-radius: 50%;
  background: transparent;
  cursor: pointer;
}

.photo-picker:disabled {
  opacity: .5;
  cursor: not-allowed;
}

.photo-preview,
.photo-placeholder {
  width: 100%;
  height: 100%;
  overflow: hidden;
  border: 3px solid rgba(129, 140, 248, .55);
  border-radius: 50%;
}

.photo-preview {
  object-fit: cover;
}

.photo-placeholder {
  display: grid;
  place-items: center;
  color: #a5b4fc;
  background: #202b42;
  font-size: 42px;
}

.photo-camera {
  position: absolute;
  right: 0;
  bottom: 0;
  display: grid;
  width: 30px;
  height: 30px;
  place-items: center;
  border: 3px solid #121b2d;
  border-radius: 50%;
  color: #fff;
  background: #6366f1;
  font-size: 11px;
}

.photo-section > strong {
  margin-top: 10px;
  color: #e2e8f0;
  font-size: 12px;
}

.photo-hint {
  margin-top: 4px;
  color: #71819b;
  font-size: 10px;
}

.remove-photo {
  margin-top: 7px;
  padding: 0;
  border: 0;
  color: #fca5a5;
  background: transparent;
  font-size: 10px;
  cursor: pointer;
}

.register-fields {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 12px;
}

.field-group label {
  display: block;
  margin-bottom: 8px;
  color: #cbd5e1;
  font-size: 11px;
  font-weight: 650;
}

.input-wrapper {
  display: flex;
  min-height: 45px;
  align-items: center;
  gap: 9px;
  padding: 0 11px;
  border: 1px solid #33415b;
  border-radius: 10px;
  color: #8796af;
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
  font-size: 11px;
}

.input-wrapper input::placeholder {
  color: #66758f;
}

.register-error,
.register-success {
  display: flex;
  align-items: flex-start;
  gap: 8px;
  margin-top: 14px;
  padding: 10px 12px;
  border-radius: 9px;
  font-size: 11px;
  line-height: 1.6;
}

.register-error {
  border: 1px solid rgba(248, 113, 113, .2);
  color: #fecaca;
  background: rgba(239, 68, 68, .1);
}

.register-success {
  color: #bbf7d0;
  background: rgba(34, 197, 94, .1);
}

.register-button {
  display: flex;
  width: 100%;
  min-height: 46px;
  align-items: center;
  justify-content: center;
  gap: 9px;
  margin-top: 20px;
  border: 0;
  border-radius: 10px;
  color: #fff;
  background: linear-gradient(135deg, #6366f1, #4f46e5);
  font-size: 12px;
  font-weight: 750;
  cursor: pointer;
  transition: opacity .2s, transform .2s;
}

.register-button:hover:not(:disabled) {
  transform: translateY(-2px);
}

.register-button:disabled {
  opacity: .45;
  cursor: not-allowed;
}

.register-footer {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 7px;
  margin-top: 23px;
  padding-top: 16px;
  border-top: 1px solid rgba(148, 163, 184, .12);
  color: #71819b;
  font-size: 10px;
}

.register-footer i {
  color: #6ee7b7;
}

.spinning {
  animation: spin 1s linear infinite;
}

@keyframes spin {
  to { transform: rotate(360deg); }
}

@media (max-width: 420px) {
  .register-card {
    padding: 23px 17px;
    border-radius: 18px;
  }

  .register-fields {
    grid-template-columns: 1fr;
    gap: 13px;
  }

  .register-intro h1 {
    font-size: 22px;
  }
}
</style>