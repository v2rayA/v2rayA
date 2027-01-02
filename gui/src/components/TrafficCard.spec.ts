// @vitest-environment happy-dom
import { afterEach, describe, expect, test } from "vitest";
import type { VueWrapper } from "@vue/test-utils";
import { mountWithApp } from "@/test/mount";
import TrafficCard from "./TrafficCard.vue";

const props = {
  up: 1536,
  down: 1.25 * 1024 ** 2,
  upTotal: 2 * 1024 ** 3,
  downTotal: 3.5 * 1024 ** 3,
  upSeries: [0, 1024, 1536],
  downSeries: [1024, 2 * 1024 ** 2, 1.25 * 1024 ** 2],
};
const originalWidth = window.innerWidth;
let wrapper: VueWrapper | undefined;

afterEach(() => {
  wrapper?.unmount();
  window.innerWidth = originalWidth;
  window.dispatchEvent(new Event("resize"));
});

describe("traffic card", () => {
  test.each([
    [14, "10 KiB/s"],
    [15, "20 KiB/s"],
    [849, "800 KiB/s"],
    [850, "900 KiB/s"],
    [1024, "1 MiB/s"],
    [1536, "2 MiB/s"],
  ] as const)("rounds the upper guide at %i KiB/s", (peak, expected) => {
    wrapper = mountWithApp(TrafficCard, {
      props: { ...props, upSeries: [0, 0], downSeries: [0, peak * 1024] },
    });
    expect(wrapper.get(".traffic-guide").text()).toBe(expected);
  });

  test("shares a zero-based rate grid between both series", async () => {
    wrapper = mountWithApp(TrafficCard, { props });
    const labels = () =>
      wrapper!.findAll(".traffic-guide").map((tick) => tick.text());
    expect(labels()).toEqual(["2 MiB/s", "1 MiB/s"]);
    await wrapper.setProps({ downSeries: [0, 0], upSeries: [0, 949 * 1024] });
    expect(labels()).toEqual(["900 KiB/s", "450 KiB/s"]);
    await wrapper.setProps({ upSeries: [0, 950 * 1024] });
    expect(labels()).toEqual(["1 MiB/s", "512 KiB/s"]);
    const top = wrapper.get<HTMLElement>(".traffic-guide").element;
    expect(parseFloat(top.style.bottom)).toBeCloseTo(80);
    await wrapper.setProps({ upSeries: [0, 999 * 1024] });
    expect(labels()).toEqual(["1 MiB/s", "512 KiB/s"]);
    expect(wrapper.get(".traffic-chart__up").attributes("d")).toBe(
      "M0,40 L100,8.78125",
    );
    await wrapper.setProps({ upSeries: [0, 0] });
    expect(labels()).toEqual(["10 B/s", "5 B/s"]);
    expect(wrapper.get(".traffic-chart__up").attributes("d")).toBe(
      "M0,40 L100,40",
    );
  });

  test("shows formatted rates and totals and updates with incoming props", async () => {
    wrapper = mountWithApp(TrafficCard, { props });
    expect(wrapper.text()).toContain("1.5 KiB/s");
    expect(wrapper.text()).toContain("1.3 MiB/s");
    expect(wrapper.text()).toContain("2.0 GiB");
    expect(wrapper.text()).toContain("3.5 GiB");
    const chart = wrapper.get("svg.traffic-chart");
    const path = chart.get(".traffic-chart__down").attributes("d");
    await wrapper.setProps({
      down: 512,
      downTotal: 4 * 1024 ** 3,
      downSeries: [0, 256, 512],
    });
    expect(wrapper.text()).toContain("512.0 B/s");
    expect(wrapper.text()).toContain("4.0 GiB");
    expect(chart.get(".traffic-chart__down").attributes("d")).not.toBe(path);
  });
});
