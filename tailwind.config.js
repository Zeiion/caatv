/** @type {import('tailwindcss').Config} */
module.exports = {
  content: [
    "./ui/static/**/*.html",
    "./ui/static/assets/**/*.js",
  ],
  theme: {
    extend: {
      colors: {
        caa: {
          bg: "oklch(var(--caa-bg) / <alpha-value>)",
          surface: "oklch(var(--caa-surface) / <alpha-value>)",
          strong: "oklch(var(--caa-raised) / <alpha-value>)",
          line: "oklch(var(--caa-line) / .12)",
          lineStrong: "oklch(var(--caa-line) / .2)",
          text: "oklch(var(--caa-text) / <alpha-value>)",
          muted: "oklch(var(--caa-muted) / <alpha-value>)",
          accent: "oklch(var(--caa-accent) / <alpha-value>)",
          cool: "oklch(var(--caa-accent) / <alpha-value>)",
          danger: "oklch(var(--caa-danger) / <alpha-value>)",
          ok: "oklch(var(--caa-accent) / <alpha-value>)",
        },
      },
      fontFamily: {
        body: ["-apple-system", "BlinkMacSystemFont", "Segoe UI Variable", "Segoe UI", "system-ui", "sans-serif"],
        display: ["-apple-system", "BlinkMacSystemFont", "Segoe UI Variable", "Segoe UI", "system-ui", "sans-serif"],
      },
      boxShadow: {
        panel: "0 8px 24px oklch(var(--caa-line) / .06)",
      },
      keyframes: {
        rise: {
          "0%": { opacity: "0", transform: "translateY(8px)" },
          "100%": { opacity: "1", transform: "translateY(0)" },
        },
        sheet: {
          "0%": { opacity: "0", transform: "translateY(16px) scale(0.98)" },
          "100%": { opacity: "1", transform: "translateY(0) scale(1)" },
        },
        feedback: {
          "0%": { transform: "translateY(0) scale(1)" },
          "42%": { transform: "translateY(-1px) scale(0.985)" },
          "100%": { transform: "translateY(0) scale(1)" },
        },
      },
      animation: {
        rise: "rise 220ms ease",
        sheet: "sheet 180ms ease",
        feedback: "feedback 360ms ease",
      },
    },
  },
  plugins: [],
};
