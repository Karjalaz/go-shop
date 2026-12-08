import { reactive } from "vue";
import { api, ApiError, errorMessage } from "./api";
import type { User } from "./types";

export const session = reactive({
  user: null as User | null,
  ready: false,
  error: "",
});

let pending: Promise<void> | null = null;

export function setUser(user: User | null): void {
  session.user = user;
  session.ready = true;
  session.error = "";
}

export async function restoreSession(force = false): Promise<void> {
  if (pending) return pending;
  if (session.ready && !force) return;

  pending = (async () => {
    session.error = "";
    try {
      setUser(await api<User>("/me"));
    } catch (error) {
      setUser(null);
      if (!(error instanceof ApiError && error.status === 401)) {
        session.error = errorMessage(error);
      }
    } finally {
      session.ready = true;
    }
  })();

  try {
    await pending;
  } finally {
    pending = null;
  }
}
