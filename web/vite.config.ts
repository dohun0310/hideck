import { defineConfig, loadEnv } from 'vite'
import vue from '@vitejs/plugin-vue'
import AutoImport from 'unplugin-auto-import/vite'
import Components from 'unplugin-vue-components/vite'

export default defineConfig(({ mode }) => {
  const env = loadEnv(mode, process.cwd(), '')
  const apiProxyTarget = env.VITE_API_PROXY_TARGET || 'http://127.0.0.1:7575'

  return {
    plugins: [
      vue(),
      AutoImport({
        dts: 'src/auto-imports.d.ts',
        imports: ['vue', 'vue-router', 'pinia']
      }),
      Components({
        dts: 'src/components.d.ts'
      })
    ],
    build: {
      rollupOptions: {
        output: {
          manualChunks(id) {
            if (id.includes('/src/views/Proxy.vue') || id.includes('/src/stores/proxy') || id.includes('/src/services/proxy')) return 'route-proxy'
            if (id.includes('/src/views/Devices.vue') || id.includes('/src/stores/devices') || id.includes('/src/services/devices')) return 'route-devices'
            if (id.includes('/src/views/Sms.vue') || id.includes('/src/stores/sms') || id.includes('/src/services/sms')) return 'route-sms'
            if (id.includes('/src/views/Logs.vue') || id.includes('/src/stores/logs') || id.includes('/src/services/logs')) return 'route-logs'
            if (id.includes('/src/views/Commands.vue') || id.includes('/src/components/commands') || id.includes('/src/services/commands')) return 'route-commands'
            if (!id.includes('node_modules')) return
            if (id.includes('echarts') || id.includes('zrender') || id.includes('vue-echarts')) return 'echarts'
            if (id.includes('@lucide/vue')) return 'icons'
            if (id.includes('vue-router') || id.includes('pinia') || id.includes('/vue/')) return 'vue-core'
            return 'vendor'
          }
        }
      }
    },
    optimizeDeps: {
      include: [
        '@lucide/vue',
        'echarts/core',
        'echarts/renderers',
        'echarts/charts',
        'echarts/components',
        'vue-echarts'
      ]
    },
    server: {
      host: '0.0.0.0',
      port: 5173,
      strictPort: true,
      watch: {
        ignored: ['**/dist/**', '**/.git/**']
      },
      proxy: {
        '/api': {
          target: apiProxyTarget,
          changeOrigin: true,
          timeout: 120000,
          proxyTimeout: 120000
        }
      }
    }
  }
})
