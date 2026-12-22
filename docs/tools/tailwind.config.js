/** Site CSS'i (frontend/assets/site.css) için Tailwind yapılandırması; `npm run css` ile derlenir. */
module.exports = {
  darkMode: 'class',
  content: ['../../docs/pages/index.tmpl.html'],
  theme: {
    extend: {
      fontFamily: { sans: ['Inter', 'sans-serif'], serif: ['Source Serif 4', 'serif'] },
      colors: {
        brand: { 50: '#ecfeff', 100: '#cffafe', 200: '#a5f3fc', 300: '#67e8f9', 400: '#22d3ee', 500: '#14b8a6', 600: '#0d9488', 700: '#0f766e', 800: '#115e59', 900: '#134e4a' },
        navy: { 50: '#f0f6fc', 100: '#d9e7f5', 200: '#b3cfe9', 300: '#7fa9d4', 400: '#4a7daf', 500: '#2b5a8a', 600: '#1e4268', 700: '#173553', 800: '#0f2a43', 900: '#0a1f33' },
        violet: { 500: '#7c3aed', 600: '#6d28d9', 700: '#5b21b6' },
      },
    },
  },
};
