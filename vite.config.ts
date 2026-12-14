import { defineConfig, loadEnv } from 'vite'
import vue from '@vitejs/plugin-vue'

// https://vite.dev/config/
export default defineConfig(({ mode }) => {
  const env = loadEnv(mode, process.cwd(), '')

  return {
    root: 'web',
    publicDir: 'public',
    plugins: [vue()],
    base: env.VITE_BASE_PATH || '/',
    build: {
      outDir: '../public',
      emptyOutDir: false,
      minify: true,
      rollupOptions: {
        output: {
          manualChunks(id) {
            if (!id.includes('node_modules')) return
            if (id.includes('/echarts/') || id.includes('/zrender/')) return 'vendor-echarts'
            if (id.includes('/vue/') || id.includes('/@vue/')) return 'vendor-vue'
            if (id.includes('/crypto-js/')) return 'vendor-crypto'
          },
        },
      },
    },
    server: {
      proxy: {
        '/api': {
          target: env.VITE_API_TARGET || 'http://127.0.0.1:8080',
          changeOrigin: true,
        },
      },
    },
  }
})
