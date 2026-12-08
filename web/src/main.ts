import { createApp } from "vue";
import App from "./App.vue";
import router from "./router";
import "./styles.css";

const app = createApp(App);
app.use(router);
// Первая страница появляется после проверки cookie через GET /me.
router.isReady().then(() => app.mount("#app"));
