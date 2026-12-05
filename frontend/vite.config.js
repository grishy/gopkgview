import react from "@vitejs/plugin-react";
import { defineConfig } from "vite";

export default defineConfig({
  plugins: [react()],
  server: {
    // The dev server gets the graph from gopkgview. Start it with: go run . --addr 127.0.0.1:3000 --skip-browser
    proxy: { "/data": "http://127.0.0.1:3000" },
  },
});
