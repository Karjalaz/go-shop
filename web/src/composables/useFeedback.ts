import { ref } from "vue";
import { useRoute, useRouter } from "vue-router";
import { ApiError, errorMessage } from "../api";
import { setUser } from "../session";

export function useFeedback() {
  const error = ref("");
  const note = ref("");
  const route = useRoute();
  const router = useRouter();

  function reset() {
    error.value = "";
    note.value = "";
  }

  async function report(cause: unknown) {
    if (cause instanceof ApiError && cause.status === 401) {
      setUser(null);
      await router.push({ path: "/login", query: { redirect: route.fullPath, expired: "1" } });
      return;
    }
    error.value = errorMessage(cause);
  }

  return { error, note, reset, report };
}
