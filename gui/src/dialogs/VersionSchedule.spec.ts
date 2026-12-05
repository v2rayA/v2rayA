// @vitest-environment happy-dom
import { expect, test, vi } from "vitest";
import { flushPromises } from "@vue/test-utils";
import { mountWithApp } from "@/test/mount";
import {
  getVersionSchedule,
  previewVersionSchedule,
  saveVersionSchedule,
} from "@/api/versionSchedule";
import VersionSchedule from "./VersionSchedule.vue";

vi.mock("@/api/versionSchedule", () => ({
  getVersionSchedule: vi.fn(),
  previewVersionSchedule: vi.fn(),
  saveVersionSchedule: vi.fn(),
}));

test("previewing cron does not save it and invalid input blocks saving", async () => {
  vi.useFakeTimers();
  const defaults = { enabled: true, startup: true, cron: "" };
  vi.mocked(getVersionSchedule).mockResolvedValue(defaults);
  vi.mocked(previewVersionSchedule)
    .mockResolvedValueOnce({ next: "2026-12-07T03:00", zone: "MSK (UTC+3)" })
    .mockRejectedValueOnce(new Error("invalid"));
  const wrapper = mountWithApp(VersionSchedule);
  try {
    await flushPromises();
    expect(wrapper.text()).toContain("every 7 days");
    await wrapper.get("#edit").trigger("click");
    await vi.advanceTimersByTimeAsync(300);
    expect(wrapper.text()).toContain("Server time — Moscow (UTC+3)");
    expect(saveVersionSchedule).not.toHaveBeenCalled();
    await wrapper.get("#expression").setValue("60 3 * * *");
    await vi.advanceTimersByTimeAsync(300);
    expect(wrapper.get("#save").attributes("disabled")).toBeDefined();
    expect(wrapper.text()).toContain("Check the cron expression.");
    await wrapper.get(".reset").trigger("click");
    await wrapper.get("#save").trigger("click");
    expect(saveVersionSchedule).toHaveBeenCalledWith(defaults);
  } finally {
    wrapper.unmount();
    vi.useRealTimers();
  }
});
