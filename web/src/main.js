import { createApp } from "vue";
import Layout from "../../shared/Layout.vue";
import Register from "./modules/sales/Register.vue";
createApp(Layout, { view: Register }).mount("#app");
