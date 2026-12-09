import { defineConfig } from 'vite'
import { svelte } from '@sveltejs/vite-plugin-svelte'

export default defineConfig(({ command }) => ({
  plugins: [svelte()],
  base: command === 'build' ? './' : '/',
  clearScreen: false,
  server: {
    host: '127.0.0.1',
    strictPort: false,
  },
}))
