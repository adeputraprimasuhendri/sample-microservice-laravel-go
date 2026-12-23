// https://nuxt.com/docs/api/configuration/nuxt-config
import tailwindcss from "@tailwindcss/vite";

export default defineNuxtConfig({
  compatibilityDate: '2025-07-15',
  devtools: { enabled: true },
    css: ['~/assets/css/main.css'],
    vite: {
        plugins: [
            tailwindcss(),
        ],
    },
  runtimeConfig: {
    // Server-side (SSR) uses internal Docker network
    apiBaseUrl: 'http://kong:8000/api',
    public: {
      // Client-side (browser) uses host machine
      apiBaseUrl: 'http://127.0.0.1:8000/api',
    },
  },
})
