/** @type {import('tailwindcss').Config} */
export default {
  content: ['./index.html', './src/**/*.{vue,js,ts,jsx,tsx}'],
  darkMode: 'class',
  theme: {
    extend: {
      colors: {
        log: {
          debug: '#6b7280',
          info: '#3b82f6',
          warn: '#f59e0b',
          error: '#ef4444',
          fatal: '#7c3aed',
        },
      },
    },
  },
  plugins: [],
}
