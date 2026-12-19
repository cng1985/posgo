import { createApp } from "vue";
import Layout from "../shared/Layout.vue";
import Management from "./Management.vue";
import "element-plus/dist/index.css";
createApp(Layout, { view: Management }).mount("#app");
