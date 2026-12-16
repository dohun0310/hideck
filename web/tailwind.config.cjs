/** @type {import('tailwindcss').Config} */

// Palette and type come from the d3h1 design system (d3h1-Resume/app/globals.css).
const purple = {
  50: '#F7F1FF',
  100: '#ECE2FF',
  200: '#D8C7FF',
  300: '#C1A6FF',
  400: '#A97FFF',
  500: '#9747FF',
  600: '#7E35DB',
  700: '#6425B8',
  800: '#491A8A',
  900: '#2F115C',
  950: '#1E0B3D'
}

module.exports = {
  content: ['./index.html', './src/**/*.{vue,js,ts,jsx,tsx}'],
  darkMode: 'class',
  theme: {
    extend: {
      colors: {
        background: 'var(--ui-bg)',
        foreground: 'var(--ui-text)',
        primary: purple,
        purple,
        gray: {
          50: '#F5F5F5',
          100: '#E8E8E8',
          200: '#D4D4D4',
          300: '#BFBFBF',
          400: '#A8A8A8',
          500: '#919191',
          600: '#777777',
          700: '#5C5C5C',
          800: '#383838',
          900: '#1A1A1A',
          950: '#151515'
        },
        red: {
          50: '#FFF5F5', 100: '#FFE3E3', 200: '#FFC1C1', 300: '#FF9A9A', 400: '#FF6E6E',
          500: '#FC4F4F', 600: '#E23C3C', 700: '#C92B2B', 800: '#A92020', 900: '#6D1313'
        },
        orange: {
          50: '#FFF8EF', 100: '#FFEFD9', 200: '#FFDFB5', 300: '#FFCC8A', 400: '#FFB85F',
          500: '#FF9F43', 600: '#EB8B31', 700: '#D47622', 800: '#A85A18', 900: '#6F3A0E'
        },
        green: {
          50: '#F2FCF5', 100: '#E1F9E7', 200: '#C1F1CF', 300: '#98E6B2', 400: '#6BD88E',
          500: '#4AD871', 600: '#38BA5A', 700: '#299344', 800: '#1D6C32', 900: '#124722'
        },
        cyan: {
          50: '#E6FBFF', 100: '#CCF5FF', 200: '#99EAFA', 300: '#66D7EE', 400: '#33C2DE',
          500: '#00A5C2', 600: '#008EAB', 700: '#00758D', 800: '#005368', 900: '#003844'
        },
        blue: {
          50: '#F3F7FF', 100: '#E3EDFF', 200: '#C1D7FF', 300: '#9BBEFF', 400: '#74A5FF',
          500: '#599BFF', 600: '#407DEB', 700: '#2D63C9', 800: '#1D4996', 900: '#122D61'
        }
      },
      fontFamily: {
        sans: [
          '"Pretendard Variable"',
          'Pretendard',
          '-apple-system',
          'BlinkMacSystemFont',
          'system-ui',
          '"Apple SD Gothic Neo"',
          '"Noto Sans KR"',
          'sans-serif'
        ],
        mono: ['ui-monospace', 'SFMono-Regular', 'Menlo', 'Consolas', 'monospace']
      }
    }
  },
  plugins: []
}
