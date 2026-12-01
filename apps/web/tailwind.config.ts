import type { Config } from 'tailwindcss';

const config: Config = {
  content: [
    './src/pages/**/*.{js,ts,jsx,tsx,mdx}',
    './src/components/**/*.{js,ts,jsx,tsx,mdx}',
    './src/app/**/*.{js,ts,jsx,tsx,mdx}',
  ],
  theme: {
    extend: {
      fontFamily: {
        sans: [
          'Pretendard',
          '-apple-system',
          "'Apple SD Gothic Neo'",
          "'Noto Sans KR'",
          'sans-serif',
        ],
      },
      colors: {
        brand: {
          primary: 'var(--pt-colors-brand-primary, #2563EB)',
          'primary-hover': 'var(--pt-colors-brand-primary-hover, #1D4ED8)',
          'primary-soft': 'var(--pt-colors-brand-primary-soft, #EFF6FF)',
        },
        deal: {
          sale: 'var(--pt-colors-deal-type-sale, #1E40AF)',
          jeonse: 'var(--pt-colors-deal-type-jeonse, #0D9488)',
          monthly: 'var(--pt-colors-deal-type-monthly, #D97706)',
        },
        safety: {
          safe: 'var(--pt-colors-safety-signal-safe, #16A34A)',
          caution: 'var(--pt-colors-safety-signal-caution, #EAB308)',
          danger: 'var(--pt-colors-safety-signal-danger, #DC2626)',
        },
        surface: {
          canvas: 'var(--pt-colors-surface-canvas, #F1F5F9)',
          panel: 'var(--pt-colors-surface-panel, #FFFFFF)',
          'panel-muted': 'var(--pt-colors-surface-panel-muted, #F8FAFC)',
          border: 'var(--pt-colors-surface-border, #E2E8F0)',
          'text-primary': 'var(--pt-colors-surface-text-primary, #0F172A)',
          'text-secondary': 'var(--pt-colors-surface-text-secondary, #475569)',
          'text-muted': 'var(--pt-colors-surface-text-muted, #64748B)',
        },
      },
      zIndex: {
        'map-canvas': '10',
        'map-controls': '900',
        'left-drawer': '1050',
        'top-header': '1100',
        'right-drawer': '1200',
        'app-hub': '1310',
        'system-modal': '1400',
      },
      borderRadius: {
        modal: '16px',
        drawer: '16px',
        card: '10px',
        input: '10px',
        pill: '9999px',
      },
      spacing: {
        header: '56px',
        'left-drawer': '380px',
        'right-drawer': '440px',
        touch: '44px',
      },
    },
  },
  plugins: [],
};

export default config;
