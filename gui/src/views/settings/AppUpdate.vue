<script setup lang="ts">
import { mdiInformationOutline } from "@mdi/js";
import { onMounted, onUnmounted, ref } from "vue";
import { useI18n } from "vue-i18n";
import { appUpdate } from "@/api";
import { errorText } from "@/api/errors";
import { useNotify } from "@/composables";
import SettingRow from "./SettingRow.vue";

const { t, locale } = useI18n();
const notify = useNotify();
const state = ref<Awaited<ReturnType<typeof appUpdate>>>();
const busy = ref(false);
const active = ["checking", "download", "install", "health", "rollback"];
let timer: ReturnType<typeof setInterval>;
async function refresh(
  method: Parameters<typeof appUpdate>[0],
  enabled?: boolean,
) {
  if (busy.value) return;
  busy.value = true;
  try {
    state.value = await appUpdate(method, enabled);
    if (method === "post" || method === "install")
      state.value.status = "checking";
  } catch (err) {
    if (state.value) state.value.guard = "unknown";
    if (method !== "get") notify.warning(errorText(err));
  } finally {
    busy.value = false;
  }
}
onMounted(() => {
  void refresh("get");
  timer = setInterval(() => void refresh("get"), 4000);
});
onUnmounted(() => clearInterval(timer));
</script>

<template>
  <v-list
    v-if="state"
    class="mb-4"
    bg-color="surface-container-low"
    rounded="xl"
  >
    <v-list-subheader>v2rayA</v-list-subheader>
    <SettingRow :title="t('appUpdate.title')">
      <v-switch
        :model-value="state.enabled"
        :aria-label="t('appUpdate.title')"
        :disabled="busy"
        color="primary"
        hide-details
        @update:model-value="refresh('put', !!$event)"
      />
    </SettingRow>
    <div class="px-4 md3-body-medium text-on-surface-variant">
      <p>{{ t("appUpdate.hint") }}</p>
      <div class="d-flex align-center mt-2">
        <span role="status">
          {{ t("appUpdate.guardTitle") }} ·
          <strong :class="{ 'text-success': state.guard === 'on' }">
            {{ t(`appUpdate.${state.guard || "unknown"}`) }}
          </strong>
        </span>
        <v-tooltip
          :text="
            state.guard === 'on'
              ? t('appUpdate.guardSummary') + ' ' + t('appUpdate.guardHint')
              : t('appUpdate.guardHint')
          "
          max-width="min(360px, 90vw)"
          :open-on-hover="false"
          open-on-click
        >
          <template #activator="{ props }">
            <v-btn
              v-bind="props"
              :icon="mdiInformationOutline"
              :aria-label="t('appUpdate.guardTitle')"
              variant="text"
              size="small"
            />
          </template>
        </v-tooltip>
      </div>
      <p class="mt-2">
        {{ t("common.local") }} · {{ state.current }} ·
        {{ t("common.latest") }} · {{ state.remote || "—" }}
      </p>
      <p v-if="state.checked">
        {{ t("appUpdate.checked") }} ·
        {{ new Date(Number(state.checked) * 1000).toLocaleString(locale) }}
      </p>
      <p v-if="state.status" role="status">
        {{ t(`appUpdate.status.${state.status}`) }}
      </p>
      <p v-if="state.result">
        {{ t("appUpdate.result") }} ·
        {{ t(`appUpdate.status.${state.result}`) }}
      </p>
    </div>
    <v-btn
      variant="tonal"
      class="ma-4"
      :disabled="busy || active.includes(state.status)"
      @click="refresh('post')"
    >
      {{ t("appUpdate.check") }}
    </v-btn>
    <v-btn
      v-if="state.status === 'available'"
      class="ma-4"
      color="primary"
      :disabled="busy"
      @click="refresh('install')"
    >
      {{ t("appUpdate.installNow") }}
    </v-btn>
  </v-list>
</template>
