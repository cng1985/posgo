import { createApp } from "vue";
import Layout from "../../shared/Layout.vue";
import Management from "./modules/system/Management.vue";
import "element-plus/dist/index.css";
createApp(Layout, { view: Management }).mount("#app");
