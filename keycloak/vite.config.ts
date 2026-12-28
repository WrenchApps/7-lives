import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";
import tailwind from "@tailwindcss/vite";
import { keycloakify } from "keycloakify/vite-plugin";
export default defineConfig({
  plugins: [
    react(),
    tailwind(),
    keycloakify({
      themeName: "seven",
      accountThemeImplementation: "none",
      keycloakVersionTargets: { "22-to-25": false, "all-other-versions": true },
    }),
  ],
});
