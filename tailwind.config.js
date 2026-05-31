/** @type {import('tailwindcss').Config} */
module.exports = {
  content: [
    "./ui/static/**/*.html",
    "./ui/static/assets/**/*.js",
    "./ui/static/assets/app.tailwind.css",
  ],
  theme: {
    extend: {
      colors: {
        caa: {
          bg: "oklch(14.5% 0.018 235 / <alpha-value>)",
          surface: "rgba(18,24,31,0.82)",
          strong: "rgba(20,27,35,0.96)",
          line: "rgba(223,233,240,0.10)",
          lineStrong: "rgba(223,233,240,0.18)",
          text: "oklch(96% 0.009 190 / <alpha-value>)",
          muted: "oklch(72% 0.026 230 / <alpha-value>)",
          accent: "oklch(75% 0.15 62 / <alpha-value>)",
          cool: "oklch(77% 0.13 185 / <alpha-value>)",
          danger: "oklch(68% 0.18 32 / <alpha-value>)",
          ok: "oklch(82% 0.13 152 / <alpha-value>)",
        },
      },
      fontFamily: {
        body: ["-apple-system", "BlinkMacSystemFont", "Segoe UI Variable", "Segoe UI", "system-ui", "sans-serif"],
        display: ["-apple-system", "BlinkMacSystemFont", "Segoe UI Variable", "Segoe UI", "system-ui", "sans-serif"],
      },
      boxShadow: {
        panel: "0 22px 70px rgba(0,0,0,0.38)",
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
