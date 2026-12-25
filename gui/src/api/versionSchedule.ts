import { call } from "./client";

export interface VersionSchedule {
  enabled: boolean;
  startup: boolean;
  cron: string;
}

export interface VersionPreview {
  next: string;
  zone: string;
}

export function getVersionSchedule() {
  return call<VersionSchedule>({ url: "versionSchedule" });
}

export function previewVersionSchedule(data: VersionSchedule) {
  return call<VersionPreview>({ url: "versionSchedule", method: "post", data });
}

export function saveVersionSchedule(data: VersionSchedule) {
  return call<VersionPreview>({ url: "versionSchedule", method: "put", data });
}
