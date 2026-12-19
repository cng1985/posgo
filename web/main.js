import { createApp } from "vue";
import Layout from "../shared/Layout.vue";
import Register from "./Register.vue";
createApp(Layout, { view: Register }).mount("#app");
