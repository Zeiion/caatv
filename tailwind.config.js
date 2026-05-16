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
          bg: "#070b0f",
          surface: "rgba(18,24,31,0.82)",
          strong: "rgba(20,27,35,0.96)",
          line: "rgba(223,233,240,0.10)",
          lineStrong: "rgba(223,233,240,0.18)",
          text: "#f3f7f6",
          muted: "#94a3ad",
          accent: "#f6a144",
          cool: "#31d7c6",
          danger: "#ff6f61",
          ok: "#8df0bd",
        },
      },
      fontFamily: {
        body: ["IBM Plex Sans", "Avenir Next", "Segoe UI Variable", "sans-serif"],
        display: ["Space Grotesk", "Avenir Next", "Segoe UI Variable", "sans-serif"],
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
