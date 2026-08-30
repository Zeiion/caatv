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
          bg: "rgb(11 11 12 / <alpha-value>)",
          surface: "rgba(21,21,23,0.88)",
          strong: "rgba(28,28,30,0.97)",
          line: "rgba(255,255,255,0.09)",
          lineStrong: "rgba(255,255,255,0.16)",
          text: "rgb(245 245 247 / <alpha-value>)",
          muted: "rgb(180 180 187 / <alpha-value>)",
          accent: "rgb(50 213 131 / <alpha-value>)",
          cool: "rgb(102 224 176 / <alpha-value>)",
          danger: "rgb(255 69 58 / <alpha-value>)",
          ok: "rgb(50 213 131 / <alpha-value>)",
        },
      },
      fontFamily: {
        body: ["-apple-system", "BlinkMacSystemFont", "Segoe UI Variable", "Segoe UI", "system-ui", "sans-serif"],
        display: ["-apple-system", "BlinkMacSystemFont", "Segoe UI Variable", "Segoe UI", "system-ui", "sans-serif"],
      },
      boxShadow: {
        panel: "0 18px 50px rgba(0,0,0,0.34)",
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
