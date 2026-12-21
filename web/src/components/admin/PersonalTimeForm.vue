<script setup lang="ts">
import { computed, ref } from "vue";

import type { PersonalTimeCreate } from "@/api/generated";
import FormField from "@/components/FormField.vue";
import { Button } from "@/components/ui/button";
import { addDays, formatDayLabel, moscowToday, weekdayFromMonday } from "@/lib/moscow";

/**
 * Форма создания Личного времени: рабочий день в 14-дневном окне Календаря,
 * начало и конец на сетке 30 минут внутри Рабочих часов 09:00–18:00 по Москве.
 * «Весь день» — ярлык, который подставляет 09:00–18:00.
 */
const props = defineProps<{
  /** Тексты ошибок по полям контракта: start, end. */
  errors?: Record<string, string>;
  submitting?: boolean;
}>();

const emit = defineEmits<{
  submit: [values: PersonalTimeCreate];
  cancel: [];
}>();

const WINDOW_DAYS = 14;
const START_TIMES = timeGrid("09:00", "17:30");
const END_TIMES = timeGrid("09:30", "18:00");

function timeGrid(from: string, to: string): string[] {
  const [fromHour, fromMinute] = from.split(":").map(Number);
  const [toHour, toMinute] = to.split(":").map(Number);
  const result: string[] = [];
  for (
    let minutes = fromHour! * 60 + fromMinute!;
    minutes <= toHour! * 60 + toMinute!;
    minutes += 30
  ) {
    result.push(
      `${String(Math.floor(minutes / 60)).padStart(2, "0")}:${String(minutes % 60).padStart(2, "0")}`,
    );
  }
  return result;
}

// Рабочие дни окна: сегодня по Москве и следующие 13 дней, Пн–Пт.
const days = computed(() => {
  const today = moscowToday();
  return Array.from({ length: WINDOW_DAYS }, (_, i) => addDays(today, i)).filter(
    (date) => weekdayFromMonday(date) < 5,
  );
});

// По умолчанию — первый рабочий день строго после сегодняшнего, чтобы не попасть в прошлое время сегодня.
const date = ref(days.value.find((d) => d > moscowToday()) ?? days.value[0] ?? "");
const startTime = ref("10:00");
const endTime = ref("11:00");

function wholeDay() {
  startTime.value = "09:00";
  endTime.value = "18:00";
}

function onSubmit() {
  emit("submit", {
    start: `${date.value}T${startTime.value}:00+03:00`,
    end: `${date.value}T${endTime.value}:00+03:00`,
  });
}
</script>

<template>
  <form class="flex flex-col gap-4" novalidate @submit.prevent="onSubmit">
    <FormField v-slot="field" label="День" hint="Рабочие дни ближайших 14 дней, время московское">
      <select
        :id="field.id"
        v-model="date"
        :aria-invalid="field.invalid"
        :aria-describedby="field.describedBy"
        class="border-input focus-visible:border-ring focus-visible:ring-ring/50 aria-invalid:border-destructive dark:bg-input/30 h-8 w-full rounded-lg border bg-transparent px-2 text-base outline-none focus-visible:ring-3 md:text-sm"
      >
        <option v-for="day in days" :key="day" :value="day">{{ formatDayLabel(day) }}</option>
      </select>
    </FormField>

    <div class="grid grid-cols-2 gap-3">
      <FormField v-slot="field" label="Начало" :error="errors?.start">
        <select
          :id="field.id"
          v-model="startTime"
          :aria-invalid="field.invalid"
          :aria-describedby="field.describedBy"
          class="border-input focus-visible:border-ring focus-visible:ring-ring/50 aria-invalid:border-destructive dark:bg-input/30 h-8 w-full rounded-lg border bg-transparent px-2 text-base outline-none focus-visible:ring-3 md:text-sm"
        >
          <option v-for="time in START_TIMES" :key="time" :value="time">{{ time }}</option>
        </select>
      </FormField>

      <FormField v-slot="field" label="Конец" :error="errors?.end">
        <select
          :id="field.id"
          v-model="endTime"
          :aria-invalid="field.invalid"
          :aria-describedby="field.describedBy"
          class="border-input focus-visible:border-ring focus-visible:ring-ring/50 aria-invalid:border-destructive dark:bg-input/30 h-8 w-full rounded-lg border bg-transparent px-2 text-base outline-none focus-visible:ring-3 md:text-sm"
        >
          <option v-for="time in END_TIMES" :key="time" :value="time">{{ time }}</option>
        </select>
      </FormField>
    </div>

    <div>
      <Button type="button" variant="outline" size="sm" @click="wholeDay">Весь день</Button>
    </div>

    <div class="flex justify-end gap-2">
      <Button type="button" variant="outline" @click="emit('cancel')">Отмена</Button>
      <Button type="submit" :disabled="submitting || !date">Создать</Button>
    </div>
  </form>
</template>
