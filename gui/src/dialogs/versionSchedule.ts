import { useI18n } from "vue-i18n";
import type { VersionSchedule } from "@/api/versionSchedule";

export function useScheduleLabels() {
  const { t } = useI18n();
  function summary(s: VersionSchedule) {
    if (!s.enabled) return t("versionSchedule.off");
    if (!s.cron) return t("versionSchedule.weekly");
    const label =
      s.cron === "0 3 * * *"
        ? t("versionSchedule.daily")
        : s.cron === "0 3 * * 1"
          ? t("versionSchedule.monday")
          : s.cron;
    return s.startup ? t("versionSchedule.withStartup", { label }) : label;
  }
  return { summary };
}
