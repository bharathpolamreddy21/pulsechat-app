import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

export default defineConfig({
  plugins: [react()],
  server: {
    host: "0.0.0.0",
    port: 5173,
    allowedHosts: ['pulse.local'],
    hmr: {
      host: 'pulse.local',  // ✅ add this
      protocol: 'ws',
    },
    proxy: {
      '/api': {
        target: 'http://backend-service:8080',  // ✅ use k8s service name
        changeOrigin: true,
      },
      '/ws': {
        target: 'ws://backend-service:8080',    // ✅ use k8s service name
        ws: true,
      },
    },
  },
})