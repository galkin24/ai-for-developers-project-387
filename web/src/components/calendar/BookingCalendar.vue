<script setup lang="ts">
import { computed, ref, watch } from "vue";

import type { Calendar, Slot } from "@/api/generated";
import { firstFreeDate, hasFreeSlot } from "@/lib/calendar";

import DayGrid from "./DayGrid.vue";
import SlotList from "./SlotList.vue";

const props = defineProps<{ calendar: Calendar }>();
const emit = defineEmits<{ "select-slot": [slot: Slot] }>();

const selectedDate = ref<string>();
const selectedDay = computed(() => props.calendar.days.find((d) => d.date === selectedDate.value));

// Новый Календарь (первая загрузка или перезагрузка): выбранный день остаётся, пока в нём есть
// свободный Слот, иначе выбирается первый день со свободным Слотом.
watch(
  () => props.calendar,
  (calendar) => {
    const current = calendar.days.find((d) => d.date === selectedDate.value);
    if (!current || !hasFreeSlot(current)) {
      selectedDate.value = firstFreeDate(calendar.days);
    }
  },
  { immediate: true },
);
</script>

<template>
  <div class="grid gap-6 sm:grid-cols-2">
    <DayGrid :days="calendar.days" :selected="selectedDate" @select="selectedDate = $event" />
    <SlotList v-if="selectedDay" :day="selectedDay" @select="emit('select-slot', $event)" />
    <p v-else data-testid="calendar-empty" class="text-muted-foreground text-sm">
      Свободного времени в ближайшие 14 дней нет
    </p>
  </div>
</template>
