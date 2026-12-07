<script setup lang="ts">
import { computed, onMounted, ref, watch } from "vue";
import { useI18n } from "vue-i18n";
import {
  mdiClose,
  mdiPencilOutline,
  mdiCheck,
  mdiClockOutline,
  mdiChevronUp,
} from "@mdi/js";
import {
  getVersionSchedule,
  previewVersionSchedule,
  saveVersionSchedule,
  type VersionPreview,
  type VersionSchedule,
} from "@/api/versionSchedule";
import { errorText } from "@/api/errors";
import { useNotify } from "@/composables/useNotify";
import { useScheduleLabels } from "./versionSchedule";

defineProps<{ first?: boolean }>();
const emit = defineEmits<{ close: [saved?: VersionSchedule] }>();
const { t, locale } = useI18n();
const { summary } = useScheduleLabels();
const notify = useNotify();
const defaults = {
  enabled: true,
  custom: false,
  startup: true,
  cron: "0 3 * * *",
};
const draft = ref({ ...defaults });
let original: VersionSchedule;
const ready = ref(false);
const saving = ref(false);
const expanded = ref(false);
const preview = ref<VersionPreview>();
const invalid = ref(false);
const examples = computed(() => [
  [t("versionSchedule.daily"), defaults.cron],
  [t("versionSchedule.monday"), "0 3 * * 1"],
]);
const value = computed(() => ({
  enabled: draft.value.enabled,
  startup: draft.value.startup,
  cron: draft.value.custom ? draft.value.cron.trim().replace(/\s+/g, " ") : "",
}));
const nextTime = computed(
  () =>
    preview.value &&
    new Intl.DateTimeFormat(locale.value, {
      timeZone: "UTC",
      day: "numeric",
      month: "long",
      hour: "2-digit",
      minute: "2-digit",
    }).format(new Date(preview.value.next + "Z")),
);

onMounted(async () => {
  try {
    const s = await getVersionSchedule();
    original = s;
    draft.value = { ...s, custom: !!s.cron, cron: s.cron || defaults.cron };
    ready.value = true;
  } catch (err) {
    notify.error(errorText(err));
    emit("close");
  }
});

watch(
  value,
  (s, _, cleanup) => {
    preview.value = undefined;
    invalid.value = false;
    if (!s.enabled || !draft.value.custom) return;
    let stale = false;
    const timer = setTimeout(async () => {
      if (!s.cron) {
        invalid.value = true;
        return;
      }
      try {
        const result = await previewVersionSchedule(s);
        if (!stale) preview.value = result;
      } catch {
        if (!stale) invalid.value = true;
      }
    }, 250);
    cleanup(() => {
      stale = true;
      clearTimeout(timer);
    });
  },
  { flush: "sync" },
);

function edit() {
  draft.value.custom = true;
  expanded.value = !expanded.value;
}
function reset() {
  draft.value = { ...defaults };
  expanded.value = false;
}
async function save() {
  const s = value.value;
  if (saving.value || (s.enabled && draft.value.custom && !preview.value))
    return;
  saving.value = true;
  try {
    const saved = s.enabled ? s : { ...original, enabled: false };
    await saveVersionSchedule(saved);
    emit("close", saved);
  } catch (err) {
    notify.error(errorText(err));
  } finally {
    saving.value = false;
  }
}
</script>

<template>
  <v-card rounded="xl" class="dialog" color="surface">
    <div class="top">
      <h2 class="md3-headline-small" id="update-title">
        {{ t("versionSchedule.title") }}
      </h2>
      <v-btn
        :aria-label="t('operations.close')"
        variant="text"
        :icon="mdiClose"
        @click="emit('close')"
        size="40"
      />
    </div>
    <p class="muted intro">{{ t("versionSchedule.intro") }}</p>
    <div v-if="ready" class="toggle">
      <label for="enabled">{{ t("versionSchedule.enabled") }}</label>
      <v-switch
        id="enabled"
        v-model="draft.enabled"
        hide-details
        density="compact"
      />
    </div>
    <div v-if="ready && draft.enabled" class="panel">
      <div class="schedule" :class="{ expanded }">
        <div>
          <div class="eyebrow">
            {{
              draft.custom
                ? t("versionSchedule.custom")
                : t("versionSchedule.default")
            }}
          </div>
          <div v-if="!expanded" class="description">{{ summary(value) }}</div>
        </div>
        <v-btn
          variant="text"
          color="primary"
          id="edit"
          :aria-expanded="expanded"
          :prepend-icon="expanded ? mdiChevronUp : mdiPencilOutline"
          @click="edit"
          :disabled="expanded && !preview"
          >{{
            expanded ? t("versionSchedule.collapse") : t("versionSchedule.edit")
          }}</v-btn
        >
      </div>
      <div v-if="expanded" class="editor">
        <v-text-field
          :label="t('versionSchedule.expression')"
          maxlength="128"
          dir="ltr"
          id="expression"
          v-model="draft.cron"
          spellcheck="false"
          autocomplete="off"
          :error="invalid"
          hide-details
        />
        <div class="choices">
          <v-chip
            v-for="[name, expr] in examples"
            :key="expr"
            :variant="draft.cron === expr ? 'tonal' : 'outlined'"
            color="primary"
            :prepend-icon="draft.cron === expr ? mdiCheck : undefined"
            @click="draft.cron = expr"
            >{{ name }}</v-chip
          >
        </div>
        <div aria-live="polite" class="next">
          <p v-if="invalid" class="text-error" role="alert">
            {{ t("versionSchedule.invalid") }}
          </p>
          <template v-else-if="preview"
            ><v-icon size="20" :icon="mdiClockOutline" />
            <div>
              {{ t("versionSchedule.next", { time: nextTime }) }}
              <div class="muted">
                {{
                  t("versionSchedule.zone", {
                    zone: preview.zone.replace(
                      /^MSK /,
                      t("versionSchedule.moscow") + " ",
                    ),
                  })
                }}
              </div>
            </div></template
          >
        </div>
        <v-divider />
        <v-checkbox
          v-model="draft.startup"
          id="startup"
          color="primary"
          density="compact"
          hide-details
          :label="t('versionSchedule.startup')"
        />
        <v-btn variant="text" color="primary" class="reset" @click="reset">{{
          t("versionSchedule.reset")
        }}</v-btn>
      </div>
    </div>
    <v-card-actions v-if="ready">
      <v-btn
        v-if="!first || draft.custom || !draft.enabled"
        variant="text"
        color="primary"
        @click="first ? reset() : emit('close')"
        >{{ t("operations.cancel") }}</v-btn
      >
      <v-btn
        variant="flat"
        color="primary"
        id="save"
        :loading="saving"
        :disabled="draft.enabled && draft.custom && !preview"
        @click="save"
        >{{
          first && draft.enabled && !draft.custom
            ? t("versionSchedule.continue")
            : t("operations.save")
        }}</v-btn
      >
    </v-card-actions>
  </v-card>
</template>

<style scoped>
.top,
.toggle,
.schedule,
.next,
.choices {
  display: flex;
  align-items: center;
}
h2,
p {
  margin: 0;
  font-weight: 400;
}
.eyebrow {
  font-size: 14px;
  font-weight: 500;
  color: rgb(var(--v-theme-primary));
}
.dialog {
  padding: 24px;
  overflow-y: auto;
}
.dialog > * {
  flex-shrink: 0;
}
.top,
.toggle,
.schedule {
  justify-content: space-between;
  gap: 10px;
}
.top {
  margin: -4px -6px 8px 0;
}
.muted {
  color: rgb(var(--v-theme-on-surface-variant));
  font-size: 14px;
  line-height: 21px;
}
.intro {
  max-width: 490px;
  font-size: 15px;
  line-height: 22px;
}
.toggle {
  margin: 18px 0 14px;
  font-size: 16px;
}
.toggle label {
  cursor: pointer;
  flex: 1;
}
.toggle .v-switch {
  flex: 0 0 auto;
}
.panel {
  background: rgb(var(--v-theme-surface-container));
  border-radius: 18px;
  padding: 16px 18px;
}
.description {
  margin-top: 4px;
  font-size: 16px;
  line-height: 23px;
  overflow-wrap: anywhere;
}
.schedule .v-btn {
  margin-right: -10px;
  flex-shrink: 0;
}
.schedule.expanded {
  margin-top: -5px;
  margin-bottom: 12px;
}
.editor :deep(input) {
  font:
    500 19px Consolas,
    monospace;
  letter-spacing: 1px;
}
.choices {
  margin-top: 14px;
  gap: 8px;
  flex-wrap: wrap;
}
.choices .v-chip {
  font-size: 13px;
  height: auto;
  min-height: 32px;
  white-space: normal;
}
.next {
  gap: 10px;
  align-items: flex-start;
  margin: 18px 0;
  font-size: 15px;
  line-height: 21px;
}
.next .v-icon {
  color: rgb(var(--v-theme-primary));
  margin-top: 1px;
}
.next .muted {
  margin-top: 3px;
}
.editor .v-checkbox {
  margin: 12px 0 0 -9px;
}
.editor :deep(.v-label) {
  opacity: 1;
  font-size: 15px;
  line-height: 21px;
}
.editor .v-checkbox :deep(.v-label) {
  padding-inline-start: 5px;
}
.reset {
  margin: 2px 0 -6px -14px;
}
.dialog .v-card-actions {
  padding: 0;
  min-height: 40px;
  margin-top: 22px;
  justify-content: flex-end;
}
@media (max-width: 550px) {
  .dialog {
    padding: 18px;
  }
  .top h2 {
    font-size: 21px;
    line-height: 26px;
  }
  .intro {
    font-size: 14px;
    line-height: 20px;
  }
  .panel {
    padding: 13px;
  }
  .schedule:not(.expanded) {
    flex-wrap: wrap;
    gap: 2px;
  }
  .schedule:not(.expanded) .v-btn {
    margin-left: -12px;
  }
  .description {
    font-size: 15px;
  }
  .toggle {
    font-size: 15px;
    margin: 13px 0 10px;
  }
  .dialog .v-card-actions {
    gap: 2px;
    margin-top: 16px;
    flex-wrap: wrap;
  }
  .dialog .v-card-actions .v-btn {
    padding: 0 13px;
  }
  .choices {
    gap: 6px;
  }
  .next {
    margin: 14px 0;
  }
  .editor :deep(.v-label) {
    font-size: 14px;
  }
}
</style>
