
import { fileURLToPath, URL } from 'node:url'
import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import vueDevTools from 'vite-plugin-vue-devtools'

export default defineConfig(({ mode }) => {
  const isExtension = mode === 'extension'

  return {
    base: isExtension ? './' : '/',

    plugins: [
      vue(),
      ...(!isExtension ? [vueDevTools()] : []),
    ],

    resolve: {
      alias: {
        '@': fileURLToPath(new URL('./src', import.meta.url)),
      },
    },

    // فایل‌های ثابت Extension فقط در Build مخصوص آن کپی می‌شوند.
    publicDir: isExtension ? 'extension-public' : 'public',

    build: {
      outDir: isExtension ? '../extention' : 'dist',
      emptyOutDir: true,
    },
  }
})
