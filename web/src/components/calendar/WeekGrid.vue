<script setup lang="ts" generic="Day extends { date: string }">
import { computed, useId } from "vue";

import { formatMonth, weekdayFromMonday } from "@/lib/moscow";

/**
 * Сетка дней по неделям с понедельника: заголовок с месяцами, строка дней недели
 * и пустые ячейки перед первым днём. Саму ячейку дня рисует слот `day`.
 */
const props = defineProps<{ days: Day[]; headingLevel: 2 | 3 }>();
defineSlots<{ day(props: { day: Day }): unknown }>();

const WEEKDAYS = ["Пн", "Вт", "Ср", "Чт", "Пт", "Сб", "Вс"];

const headingId = useId();
// Пустые ячейки перед первым днём окна, чтобы сетка начиналась с понедельника.
const leading = computed(() => (props.days[0] ? weekdayFromMonday(props.days[0].date) : 0));
const months = computed(() => [...new Set(props.days.map((d) => formatMonth(d.date)))]);
</script>

<template>
  <section :aria-labelledby="headingId" class="flex flex-col gap-2">
    <component
      :is="`h${headingLevel}`"
      :id="headingId"
      data-testid="calendar-months"
      class="font-medium"
    >
      {{ months.join(" – ") }}
    </component>
    <div class="text-muted-foreground grid grid-cols-7 gap-1 text-center text-xs">
      <span v-for="weekday in WEEKDAYS" :key="weekday" data-testid="weekday">{{ weekday }}</span>
    </div>
    <div class="grid grid-cols-7 gap-1">
      <span v-for="n in leading" :key="`blank-${n}`" data-testid="calendar-blank" />
      <template v-for="day in days" :key="day.date">
        <slot name="day" :day="day" />
      </template>
    </div>
  </section>
</template>
