import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

declare const process: { env: Record<string, string | undefined> }

// O front chama /api/... e o Vite repassa para o backend em Go.
// Para apontar para outro backend: $env:HADEZBOX_API = 'http://127.0.0.1:8081'
const apiTarget = process.env.HADEZBOX_API ?? 'http://127.0.0.1:8080'

export default defineConfig({
  plugins: [react()],
  server: {
    // 5173 já é usada por outro projeto nesta máquina.
    port: 5180,
    strictPort: true,
    proxy: {
      '/api': apiTarget,
    },
  },
})
