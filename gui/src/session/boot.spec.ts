// @vitest-environment happy-dom
import { afterEach, expect, test, vi } from "vitest";
import en from "@/locales/en";

vi.mock("@/AppShell.vue", () => ({ default: () => "shell" }));

afterEach(() => {
  vi.restoreAllMocks();
  vi.resetModules();
  localStorage.clear();
});

async function render() {
  const { buildApp } = await import("./boot");
  const root = document.createElement("div");
  const app = buildApp();
  app.mount(root);
  const text = root.textContent;
  app.unmount();
  return text;
}

test("blocked site data shows a message in the browser language", async () => {
  vi.spyOn(window, "localStorage", "get").mockImplementation(() => {
    throw new DOMException("Access denied", "SecurityError");
  });
  expect(await render()).toBe(en.common.storageBlocked);
});

test("available storage keeps the saved language and starts the shell", async () => {
  localStorage.setItem("_lang", "ru");
  expect(await render()).toBe("shell");
  expect(document.documentElement.lang).toBe("ru");
});

test.each([
  new DOMException("Unexpected error", "InvalidStateError"),
  Object.assign(new Error("Unexpected error"), { name: "SecurityError" }),
])("unrelated storage errors propagate: %s", async (error) => {
  vi.spyOn(window, "localStorage", "get").mockImplementation(() => {
    throw error;
  });
  await expect(render()).rejects.toBe(error);
});
