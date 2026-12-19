import vue from "@vitejs/plugin-vue";
import { fileURLToPath } from "node:url";
const local = (name) =>
  fileURLToPath(new URL("./node_modules/" + name, import.meta.url));
export default {
  base: "/admin/",
  plugins: [vue()],
  resolve: {
    alias: {
      vue: local("vue/dist/vue.runtime.esm-bundler.js"),
      "lucide-vue-next": local("lucide-vue-next"),
    },
  },
};
