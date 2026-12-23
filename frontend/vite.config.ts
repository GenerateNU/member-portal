import tailwindcss from '@tailwindcss/vite'
import react from '@vitejs/plugin-react'
import { defineConfig, loadEnv } from 'vite'

const envDir = '..'

export default defineConfig(({ mode }) => {
  const env = loadEnv(mode, envDir, '')
  return {
    plugins: [react(), tailwindcss()],
    envDir,
    server: {
      port: 5173,
      proxy: {
        '/api': `http://localhost:${env.PORT || '8080'}`,
      },
    },
  }
})
