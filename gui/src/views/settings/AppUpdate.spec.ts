// @vitest-environment happy-dom
import { expect, test, vi } from "vitest";
import { flushPromises } from "@vue/test-utils";
import { appUpdate } from "@/api";
import { mountWithApp } from "@/test/mount";
import AppUpdate from "./AppUpdate.vue";

vi.mock("@/api", () => ({ appUpdate: vi.fn() }));

test.each(["on", "off", "unknown"] as const)(
  "reports Kill Switch %s independently of auto-install",
  async (guard) => {
    vi.mocked(appUpdate).mockResolvedValue({
      guard,
      enabled: false,
      current: "1",
      remote: "",
      checked: "",
      status: "",
      result: "",
    });
    const wrapper = mountWithApp(AppUpdate);
    try {
      await flushPromises();
      expect(wrapper.get("strong").text()).toBe(
        { on: "On", off: "Off", unknown: "Protection unverified" }[guard],
      );
      expect(wrapper.text()).not.toContain("public IP");
      await wrapper
        .get('button[aria-label="Kill Switch status"]')
        .trigger("click");
      await vi.waitFor(() => {
        expect(document.body.textContent).toContain("direct TCP and UDP");
        expect(document.body.textContent?.includes("public IP")).toBe(
          guard === "on",
        );
      });
    } finally {
      wrapper.unmount();
    }
  },
);

test("saves the opt-in independently and requests a signed feed check", async () => {
  const state = {
    enabled: false,
    current: "2026.12.04-r1",
    remote: "2026.12.04-r2",
    status: "available",
    checked: "1796418031",
    result: "restored",
  };
  vi.mocked(appUpdate).mockImplementation(async (_, enabled) => ({
    ...state,
    enabled: enabled ?? state.enabled,
  }));
  const wrapper = mountWithApp(AppUpdate);
  try {
    await flushPromises();
    expect(wrapper.text()).toContain("Previous version restored");
    expect(wrapper.text()).toContain(state.remote);
    const toggle = wrapper.get(
      'input[aria-label="Automatically update the application"]',
    );
    await toggle.setValue(true);
    await flushPromises();
    expect(appUpdate).toHaveBeenCalledWith("put", true);
    await wrapper.get("button.v-btn--variant-tonal").trigger("click");
    await flushPromises();
    expect(appUpdate).toHaveBeenCalledWith("post", undefined);
  } finally {
    wrapper.unmount();
  }
});

test.each([false, true])(
  "installs once with auto-update %s",
  async (enabled) => {
    const api = vi.mocked(appUpdate);
    api.mockClear();
    api.mockResolvedValue({
      enabled,
      current: "1",
      remote: "2",
      checked: "",
      status: "available",
      result: "",
    });
    const wrapper = mountWithApp(AppUpdate);
    try {
      await flushPromises();
      const install = wrapper
        .findAll("button")
        .find((b) => b.text() === "Update now");
      expect(install).toBeDefined();
      await install!.trigger("click");
      await flushPromises();
      expect(api.mock.calls).toEqual([
        ["get", undefined],
        ["install", undefined],
      ]);
      expect(wrapper.text()).not.toContain("Update now");
    } finally {
      wrapper.unmount();
    }
  },
);
