import type { Config } from "tailwindcss";

const config: Config = {
  content: ["./index.html", "./src/**/*.{ts,tsx}"],
  theme: {
    extend: {
      colors: {
        petal: {
          bg: "#f4f6ed",
          surface: "#fffdf8",
          accent: "#1d6f5f",
          warm: "#f4b266",
          ink: "#243b2f",
        },
      },
      boxShadow: {
        clock: "0 20px 45px rgba(36, 59, 47, 0.18)",
      },
      fontFamily: {
        display: ["'Alegreya Sans SC'", "sans-serif"],
        body: ["'Work Sans'", "sans-serif"],
      },
    },
  },
  plugins: [],
};

export default config;
