import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

// O front chama /api/... e o Vite repassa para o backend em Go.
export default defineConfig({
  plugins: [react()],
  server: {
    // 5173 já é usada por outro projeto nesta máquina.
    port: 5180,
    strictPort: true,
    proxy: {
      '/api': 'http://127.0.0.1:8080',
    },
  },
})
