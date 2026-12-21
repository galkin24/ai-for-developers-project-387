<script setup lang="ts">
import { computed, ref } from "vue";

import type { MeetingType, MeetingTypeCreate, MeetingTypeDuration } from "@/api/generated";
import FormField from "@/components/FormField.vue";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Textarea } from "@/components/ui/textarea";
import { formatDuration } from "@/lib/duration";
import { suggestSlug } from "@/lib/slug";

/**
 * Форма Типа встречи. Без `meetingType` — создание: Слаг подсказывается по названию,
 * пока Владелец не поправит его сам. С `meetingType` — правка: поля заполнены,
 * Слаг не подсказывается, длительность только для чтения.
 */
const props = defineProps<{
  meetingType?: MeetingType;
  /** Тексты ошибок по полям контракта: slug, name, description, durationMinutes. */
  errors?: Record<string, string>;
  submitting?: boolean;
  submitLabel: string;
}>();

const emit = defineEmits<{
  submit: [values: MeetingTypeCreate];
  cancel: [];
}>();

const DURATIONS: MeetingTypeDuration[] = [15, 30, 45, 60, 90, 120];

const isEdit = computed(() => props.meetingType !== undefined);

const name = ref(props.meetingType?.name ?? "");
const description = ref(props.meetingType?.description ?? "");
const durationMinutes = ref<number>(props.meetingType?.durationMinutes ?? 30);
const manualSlug = ref<string | undefined>(props.meetingType?.slug);

// Пока Владелец не правил Слаг (или стёр его целиком), Слаг следует за названием.
const slug = computed({
  get: () => manualSlug.value ?? suggestSlug(name.value),
  set: (value: string) => {
    manualSlug.value = value === "" && !isEdit.value ? undefined : value;
  },
});

function onSubmit() {
  emit("submit", {
    slug: slug.value,
    name: name.value,
    description: description.value,
    durationMinutes: durationMinutes.value as MeetingTypeDuration,
  });
}
</script>

<template>
  <form class="flex flex-col gap-4" novalidate @submit.prevent="onSubmit">
    <FormField v-slot="field" label="Название" :error="errors?.name">
      <Input
        :id="field.id"
        v-model="name"
        autocomplete="off"
        :aria-invalid="field.invalid"
        :aria-describedby="field.describedBy"
      />
    </FormField>

    <FormField
      v-slot="field"
      label="Слаг"
      :error="errors?.slug"
      :hint="`Ссылка для Гостей: /book/${slug || '…'}`"
    >
      <Input
        :id="field.id"
        v-model="slug"
        autocomplete="off"
        spellcheck="false"
        :aria-invalid="field.invalid"
        :aria-describedby="field.describedBy"
      />
    </FormField>

    <FormField v-slot="field" label="Описание" :error="errors?.description">
      <Textarea
        :id="field.id"
        v-model="description"
        :aria-invalid="field.invalid"
        :aria-describedby="field.describedBy"
      />
    </FormField>

    <FormField
      v-slot="field"
      label="Длительность"
      :error="errors?.durationMinutes"
      :hint="isEdit ? 'Длительность не меняется, чтобы не задеть существующие Записи' : undefined"
    >
      <Input
        v-if="isEdit"
        :id="field.id"
        :model-value="formatDuration(durationMinutes)"
        readonly
        :aria-describedby="field.describedBy"
      />
      <select
        v-else
        :id="field.id"
        v-model.number="durationMinutes"
        :aria-invalid="field.invalid"
        :aria-describedby="field.describedBy"
        class="border-input focus-visible:border-ring focus-visible:ring-ring/50 aria-invalid:border-destructive dark:bg-input/30 h-8 w-full rounded-lg border bg-transparent px-2 text-base outline-none focus-visible:ring-3 md:text-sm"
      >
        <option v-for="minutes in DURATIONS" :key="minutes" :value="minutes">
          {{ formatDuration(minutes) }}
        </option>
      </select>
    </FormField>

    <div class="flex justify-end gap-2">
      <Button type="button" variant="outline" @click="emit('cancel')">Отмена</Button>
      <Button type="submit" :disabled="submitting">{{ submitLabel }}</Button>
    </div>
  </form>
</template>
