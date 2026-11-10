<template>
  <section class="posts-section">
    <header class="posts-header">
      <div class="posts-heading">
        <div class="posts-heading-icon">
          <i class="bi bi-collection"></i>
        </div>
        <div>
          <h2>Knowledge Base</h2>
          <p>Manage the content used by your AnsweringMashin assistant.</p>
        </div>
      </div>

      <div class="posts-header-actions">
        <button
          type="button"
          class="refresh-button"
          title="Refresh posts"
          :disabled="refreshing"
          @click="refreshPosts"
        >
          <i class="bi bi-arrow-clockwise" :class="{ spinning: refreshing }"></i>
        </button>

        <button
          type="button"
          class="add-post-button"
          @click="addPost"
        >
          <i class="bi bi-plus-lg"></i>
          <span>Add Post</span>
        </button>
      </div>
    </header>

    <div class="posts-toolbar">
      <div class="toolbar-label">
        <span class="status-dot"></span>
        <span>Your content library</span>
      </div>
      <span class="posts-count">{{ posts.length }} loaded</span>
    </div>

    <div v-if="errorMessage" class="posts-error">
      <i class="bi bi-exclamation-circle"></i>
      <span>{{ errorMessage }}</span>
      <button type="button" @click="retryLoading">Try again</button>
    </div>

    <div v-if="posts.length" class="posts-grid">
      <article
        v-for="post in posts"
        :key="post._id"
        class="post-card"
      >
        <div v-if="post.media.length" class="post-media">
          <swiper
            :slides-per-view="1"
            :space-between="0"
            navigation
            pagination
            :modules="swiperModules"
          >
            <swiper-slide
              v-for="(item, index) in post.media"
              :key="`${post._id}-media-${index}`"
            >
              <img
                v-if="isImage(item)"
                :src="item.url"
                :alt="post.title || 'Post image'"
                class="post-image"
                loading="lazy"
              />

              <video
                v-else-if="isVideo(item)"
                :src="item.url"
                controls
                preload="metadata"
                class="post-video"
              />

              <div v-else class="unsupported-media">
                <i class="bi bi-file-earmark"></i>
                <span>Unsupported media</span>
              </div>
            </swiper-slide>
          </swiper>
        </div>

        <div v-else class="post-no-media">
          <i class="bi bi-file-text"></i>
          <span>Text content</span>
        </div>

        <div class="post-body">
          <div class="post-title-row">
            <h3>{{ post.title || 'Untitled post' }}</h3>
            <span v-if="post.self" class="own-post-badge">My post</span>
          </div>

          <p class="post-content">
            {{ post.content || 'No description available.' }}
          </p>

          <div class="post-footer">
            <span class="post-date">
              <i class="bi bi-clock"></i>
              {{ formatDate(post.createdAt) }}
            </span>

            <div v-if="post.self" class="post-actions">
              <button
                type="button"
                class="post-action edit-action"
                title="Edit post"
                @click="editPost(post)"
              >
                <i class="bi bi-pencil-square"></i>
              </button>

              <button
                type="button"
                class="post-action delete-action"
                title="Delete post"
                :disabled="deletingIds.includes(post._id)"
                @click="deletePost(post._id)"
              >
                <i
                  v-if="deletingIds.includes(post._id)"
                  class="bi bi-arrow-repeat spinning"
                ></i>
                <i v-else class="bi bi-trash3"></i>
              </button>
            </div>
          </div>
        </div>
      </article>
    </div>

    <div v-else-if="loading" class="posts-state">
      <div class="state-icon">
        <i class="bi bi-arrow-repeat spinning"></i>
      </div>
      <strong>Loading your content</strong>
      <span>Please wait while we fetch your posts.</span>
    </div>

    <div v-else-if="!errorMessage" class="posts-state">
      <div class="state-icon empty-icon">
        <i class="bi bi-inbox"></i>
      </div>
      <strong>Your knowledge base is empty</strong>
      <span>Add your first post to start building your assistant's knowledge.</span>
      <button type="button" class="empty-add-button" @click="addPost">
        <i class="bi bi-plus-lg"></i>
        Create your first post
      </button>
    </div>

    <div
      ref="infiniteScrollTrigger"
      class="infinite-trigger"
    >
      <span v-if="loading && posts.length" class="loading-more">
        <i class="bi bi-arrow-repeat spinning"></i>
        Loading more posts...
      </span>

      <span v-else-if="finished && posts.length" class="finished-label">
        <i class="bi bi-check-circle"></i>
        You have reached the end
      </span>

      <button
        v-else-if="!finished && posts.length && errorMessage"
        type="button"
        class="load-more-button"
        @click="retryLoading"
      >
        Load more
      </button>
    </div>

    <BaseModal
      v-model="showAdd"
      size="lg"
      title="Create a post"
    >
      <AddPost @add="add" />
    </BaseModal>

    <BaseModal
      v-model="showEdit"
      size="lg"
      title="Edit post"
    >
      <EditPost
        v-if="editingPost"
        :post-data="editingPost"
        @edit="edit"
      />
    </BaseModal>
  </section>
</template>

<script setup>
import { ref, onMounted, onUnmounted, nextTick } from 'vue'
import { sendApi } from '@/plugins/api'

import BaseModal from '@/components/tooles/BaseModal.vue'
import AddPost from '@/components/post/AddPost.vue'
import EditPost from '@/components/post/EditPost.vue'

import { Swiper, SwiperSlide } from 'swiper/vue'
import { Navigation, Pagination } from 'swiper/modules'

import 'swiper/css'
import 'swiper/css/navigation'
import 'swiper/css/pagination'

const swiperModules = [Navigation, Pagination]

const showAdd = ref(false)
const showEdit = ref(false)

const posts = ref([])
const page = ref(1)

const limit = 10
const loading = ref(false)
const refreshing = ref(false)
const finished = ref(false)

const errorMessage = ref('')
const editingPost = ref(null)
const deletingIds = ref([])

const infiniteScrollTrigger = ref(null)

let observer = null
let refreshInterval = null

function mapPosts(rawPosts = []) {
  if (!Array.isArray(rawPosts)) return []

  return rawPosts.map((p) => ({
    _id: p.ID ?? p.id ?? p._id,
    userID: p.UserID ?? p.userID ?? p.userId,
    title: p.Title ?? p.title ?? '',
    content: p.Content ?? p.content ?? '',
    media: Array.isArray(p.media)
      ? p.media
      : Array.isArray(p.Media)
        ? p.Media
        : [],
    self: p.self ?? p.Self ?? false,
    createdAt: p.CreatedAt ?? p.createdAt ?? null
  })).filter((post) => post._id)
}

function isImage(item) {
  return item?.type?.startsWith('image/')
}

function isVideo(item) {
  return item?.type?.startsWith('video/')
}

function formatDate(value) {
  if (!value) return ''

  const date = value instanceof Date ? value : new Date(value)

  if (Number.isNaN(date.getTime())) return ''

  return date.toLocaleString(undefined, {
    year: 'numeric',
    month: 'short',
    day: 'numeric',
    hour: '2-digit',
    minute: '2-digit'
  })
}

function addPost() {
  showAdd.value = true
}

function editPost(post) {
  editingPost.value = { ...post }
  showEdit.value = true
}

async function add() {
  showAdd.value = false
  await refreshPosts()
}

async function edit() {
  showEdit.value = false
  editingPost.value = null
  await refreshPosts()
}

async function deletePost(id) {
  if (!id || deletingIds.value.includes(id)) return

  if (!window.confirm('Are you sure you want to delete this post?')) {
    return
  }

  deletingIds.value.push(id)

  try {
    const res = await sendApi({
      url: '/posts/delete',
      data: { id },
      method: 'DELETE',
      autoCheckToken: true
    })

    if (res?.error || res?.success === false) {
      throw new Error(res?.message || 'Could not delete this post.')
    }

    posts.value = posts.value.filter((post) => post._id !== id)
  } catch (error) {
    console.error('Delete post failed:', error)
    errorMessage.value =
      error?.response?.data?.message ||
      error?.message ||
      'Failed to delete the post.'
  } finally {
    deletingIds.value = deletingIds.value.filter((item) => item !== id)
  }
}

async function loadPosts() {
  if (loading.value || finished.value) return

  loading.value = true
  errorMessage.value = ''

  try {
    const res = await sendApi({
      url: '/posts/all',
      method: 'POST',
      data: {
        page: page.value,
        limit
      },
      autoCheckToken: true
    })

    if (res?.error || res?.success === false) {
      throw new Error(res?.message || 'Could not load posts.')
    }

    const newPosts = mapPosts(res?.data || [])
    const existingIds = new Set(posts.value.map((post) => post._id))

    for (const post of newPosts) {
      if (!existingIds.has(post._id)) {
        posts.value.push(post)
        existingIds.add(post._id)
      }
    }

    if (newPosts.length < limit) {
      finished.value = true
    }

    page.value += 1
  } catch (error) {
    console.error('Load posts failed:', error)
    errorMessage.value =
      error?.response?.data?.message ||
      error?.message ||
      'Failed to load posts.'
  } finally {
    loading.value = false
  }
}

async function refreshPosts() {
  if (refreshing.value) return

  refreshing.value = true

  try {
    const requestedLimit = Math.max(page.value - 1, 1) * limit

    const res = await sendApi({
      url: '/posts/all',
      method: 'POST',
      data: {
        page: 1,
        limit: requestedLimit
      },
      autoCheckToken: true
    })

    if (res?.error || res?.success === false) {
      throw new Error(res?.message || 'Could not refresh posts.')
    }

    const freshPosts = mapPosts(res?.data || [])
    const currentMap = new Map(
      posts.value.map((post) => [post._id, post])
    )

    // ترتیب پاسخ سرور حفظ می‌شود و پست‌های جدید هم اضافه می‌شوند.
    const refreshed = freshPosts.map((post) => {
      const current = currentMap.get(post._id)
      return current ? { ...current, ...post } : post
    })

    const freshIds = new Set(refreshed.map((post) => post._id))

    // پست‌هایی که در صفحه‌های قبلی بودند اما در این پاسخ نیستند،
    // حذف نمی‌شوند؛ چون پاسخ ممکن است محدود به تعداد مشخصی باشد.
    const olderPosts = posts.value.filter(
      (post) => !freshIds.has(post._id)
    )

    posts.value = [...refreshed, ...olderPosts]
    errorMessage.value = ''
  } catch (error) {
    console.error('Refresh posts failed:', error)
    // خطای refresh نباید محتوای فعلی را از بین ببرد.
  } finally {
    refreshing.value = false
  }
}

function retryLoading() {
  errorMessage.value = ''
  loadPosts()
}

function startObserver() {
  if (!infiniteScrollTrigger.value) return

  observer = new IntersectionObserver(
    (entries) => {
      const entry = entries[0]

      if (
        entry?.isIntersecting &&
        !loading.value &&
        !finished.value
      ) {
        loadPosts()
      }
    },
    {
      root: null,
      rootMargin: '180px',
      threshold: 0
    }
  )

  observer.observe(infiniteScrollTrigger.value)
}

onMounted(async () => {
  await loadPosts()
  await nextTick()

  startObserver()

  // تازه‌سازی دوره‌ای بدون پاک کردن محتوای فعلی
  refreshInterval = window.setInterval(() => {
    if (!document.hidden) {
      refreshPosts()
    }
  }, 30000)
})

onUnmounted(() => {
  if (observer) {
    observer.disconnect()
    observer = null
  }

  if (refreshInterval) {
    clearInterval(refreshInterval)
    refreshInterval = null
  }
})
</script>

<style>
/* استایل Swiper */
.posts-section .swiper {
  width: 100%;
  height: 100%;
}

.posts-section .swiper-button-next,
.posts-section .swiper-button-prev {
  width: 31px;
  height: 31px;
  border-radius: 50%;
  color: #fff;
  background: rgba(15, 23, 42, .75);
}

.posts-section .swiper-button-next::after,
.posts-section .swiper-button-prev::after {
  font-size: 12px;
  font-weight: 900;
}

.posts-section .swiper-pagination-bullet {
  background: #fff;
  opacity: .65;
}

.posts-section .swiper-pagination-bullet-active {
  background: #818cf8;
  opacity: 1;
}
</style>

<style scoped>
.posts-section {
  width: 100%;
  padding: 23px;
  border: 1px solid rgba(148, 163, 184, .13);
  border-radius: 19px;
  color: #e8edf8;
  background: #121b2d;
  box-shadow: 0 12px 35px rgba(0, 0, 0, .13);
}

.posts-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 15px;
  flex-wrap: wrap;
}

.posts-heading {
  display: flex;
  align-items: center;
  gap: 13px;
}

.posts-heading-icon {
  display: grid;
  width: 44px;
  height: 44px;
  flex-shrink: 0;
  place-items: center;
  border-radius: 13px;
  color: #a5b4fc;
  background: rgba(99, 102, 241, .15);
  font-size: 20px;
}

.posts-heading h2 {
  margin: 0 0 5px;
  color: #f8fafc;
  font-size: 17px;
  font-weight: 800;
}

.posts-heading p {
  margin: 0;
  color: #8996ad;
  font-size: 11px;
}

.posts-header-actions {
  display: flex;
  align-items: center;
  gap: 9px;
}

.refresh-button,
.add-post-button {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  min-height: 39px;
  border-radius: 10px;
  cursor: pointer;
  transition: transform .2s, opacity .2s;
}

.refresh-button {
  width: 39px;
  border: 1px solid #33415b;
  color: #b6c2d8;
  background: #18243a;
  font-size: 15px;
}

.add-post-button {
  padding: 0 14px;
  border: 0;
  color: #fff;
  background: linear-gradient(135deg, #6366f1, #4f46e5);
  font-size: 12px;
  font-weight: 750;
}

.refresh-button:hover:not(:disabled),
.add-post-button:hover {
  transform: translateY(-2px);
}

.refresh-button:disabled {
  opacity: .5;
  cursor: wait;
}

.posts-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin: 22px 0 16px;
  padding: 12px 0;
  border-top: 1px solid rgba(148, 163, 184, .1);
  border-bottom: 1px solid rgba(148, 163, 184, .1);
}

.toolbar-label {
  display: flex;
  align-items: center;
  gap: 8px;
  color: #b9c5d9;
  font-size: 11px;
  font-weight: 650;
}

.status-dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  background: #34d399;
  box-shadow: 0 0 9px rgba(52, 211, 153, .5);
}

.posts-count {
  color: #8492aa;
  font-size: 11px;
}

.posts-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 15px;
}

.post-card {
  min-width: 0;
  overflow: hidden;
  border: 1px solid #29364d;
  border-radius: 14px;
  background: #0e1728;
  transition: transform .2s, border-color .2s, box-shadow .2s;
}

.post-card:hover {
  transform: translateY(-3px);
  border-color: rgba(129, 140, 248, .55);
  box-shadow: 0 10px 25px rgba(0, 0, 0, .16);
}

.post-media {
  height: 175px;
  overflow: hidden;
  background: #18243a;
}

.post-image,
.post-video {
  display: block;
  width: 100%;
  height: 175px;
  object-fit: cover;
  background: #0b1120;
}

.unsupported-media,
.post-no-media {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 9px;
  height: 175px;
  color: #8d9bb3;
  background: linear-gradient(135deg, #17243a, #111b2e);
  font-size: 12px;
}

.unsupported-media i,
.post-no-media i {
  font-size: 23px;
}

.post-body {
  padding: 14px;
}

.post-title-row {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 8px;
}

.post-title-row h3 {
  display: -webkit-box;
  min-width: 0;
  overflow: hidden;
  margin: 0;
  color: #f1f5f9;
  font-size: 13px;
  font-weight: 750;
  line-height: 1.5;
  line-clamp: 2;
  -webkit-box-orient: vertical;
  -webkit-line-clamp: 2;
}

.own-post-badge {
  flex-shrink: 0;
  padding: 4px 7px;
  border-radius: 6px;
  color: #a5b4fc;
  background: rgba(99, 102, 241, .13);
  font-size: 9px;
  font-weight: 700;
}

.post-content {
  display: -webkit-box;
  min-height: 48px;
  overflow: hidden;
  margin: 10px 0 14px;
  color: #94a3b8;
  font-size: 11px;
  line-height: 1.7;
  white-space: pre-line;
  line-clamp: 3;
  -webkit-box-orient: vertical;
  -webkit-line-clamp: 3;
}

.post-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  padding-top: 11px;
  border-top: 1px solid rgba(148, 163, 184, .1);
}

.post-date {
  display: flex;
  align-items: center;
  gap: 6px;
  color: #71819b;
  font-size: 10px;
}

.post-actions {
  display: flex;
  align-items: center;
  gap: 7px;
}

.post-action {
  display: grid;
  width: 30px;
  height: 30px;
  place-items: center;
  border: 1px solid transparent;
  border-radius: 8px;
  background: transparent;
  cursor: pointer;
  transition: background .2s, color .2s;
}

.post-action:disabled {
  opacity: .5;
  cursor: wait;
}

.edit-action {
  border-color: rgba(251, 191, 36, .2);
  color: #fbbf24;
  background: rgba(251, 191, 36, .08);
}

.edit-action:hover {
  background: rgba(251, 191, 36, .17);
}

.delete-action {
  border-color: rgba(248, 113, 113, .2);
  color: #f87171;
  background: rgba(248, 113, 113, .08);
}

.delete-action:hover {
  background: rgba(248, 113, 113, .17);
}

.posts-state {
  display: flex;
  align-items: center;
  flex-direction: column;
  padding: 42px 15px;
  text-align: center;
}

.state-icon {
  display: grid;
  width: 59px;
  height: 59px;
  margin-bottom: 14px;
  place-items: center;
  border-radius: 18px;
  color: #a5b4fc;
  background: rgba(99, 102, 241, .13);
  font-size: 25px;
}

.empty-icon {
  color: #94a3b8;
  background: rgba(148, 163, 184, .1);
}

.posts-state strong {
  margin-bottom: 7px;
  color: #e2e8f0;
  font-size: 14px;
}

.posts-state > span {
  max-width: 330px;
  color: #8996ad;
  font-size: 11px;
  line-height: 1.7;
}

.empty-add-button {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  margin-top: 18px;
  padding: 10px 15px;
  border: 0;
  border-radius: 9px;
  color: #fff;
  background: #4f46e5;
  font-size: 11px;
  font-weight: 700;
  cursor: pointer;
}

.posts-error {
  display: flex;
  align-items: center;
  gap: 9px;
  margin: 13px 0;
  padding: 11px 13px;
  border: 1px solid rgba(248, 113, 113, .2);
  border-radius: 9px;
  color: #fecaca;
  background: rgba(239, 68, 68, .1);
  font-size: 11px;
}

.posts-error span {
  flex: 1;
}

.posts-error button,
.load-more-button {
  padding: 6px 10px;
  border: 1px solid rgba(248, 113, 113, .25);
  border-radius: 7px;
  color: #fecaca;
  background: transparent;
  font-size: 10px;
  cursor: pointer;
}

.infinite-trigger {
  display: flex;
  justify-content: center;
  min-height: 35px;
  padding-top: 17px;
}

.loading-more,
.finished-label {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  color: #8190a9;
  font-size: 11px;
}

.finished-label {
  color: #6ee7b7;
}

.spinning {
  animation: spin 1s linear infinite;
}

@keyframes spin {
  to { transform: rotate(360deg); }
}

@media (max-width: 650px) {
  .posts-section {
    padding: 17px 13px;
  }

  .posts-grid {
    grid-template-columns: 1fr;
  }

  .post-media,
  .post-image,
  .post-video {
    height: 195px;
  }
}

@media (max-width: 420px) {
  .posts-header {
    align-items: flex-start;
  }

  .posts-heading p {
    max-width: 210px;
    line-height: 1.5;
  }

  .posts-header-actions {
    width: 100%;
    justify-content: flex-end;
  }
}
</style>