import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'
import tailwindcss from '@tailwindcss/vite'

const api = process.env.API_PROXY ?? 'http://localhost:8080'

export default defineConfig({
  plugins: [react(), tailwindcss()],
  server: {
    port: 3000,
    // Mesmas rotas que o nginx encaminha em produção.
    proxy: { '/api': api, '/.well-known': api, '/swagger': api },
  },
})
