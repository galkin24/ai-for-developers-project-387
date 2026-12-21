<script setup lang="ts">
import WeekGrid from "@/components/calendar/WeekGrid.vue";
import { dayOfMonth, formatDayLabel } from "@/lib/moscow";
import { cn } from "@/lib/utils";

export type MeetingsDay = { date: string; count: number };

defineProps<{ days: MeetingsDay[]; selected: string }>();
const emit = defineEmits<{ select: [date: string] }>();

const plural = new Intl.PluralRules("ru-RU");
const MEETINGS: Record<string, string> = { one: "встреча", few: "встречи" };

function label(day: MeetingsDay): string {
  const meetings =
    day.count === 0
      ? "встреч нет"
      : `${day.count} ${MEETINGS[plural.select(day.count)] ?? "встреч"}`;
  return `${formatDayLabel(day.date)}: ${meetings}`;
}
</script>

<template>
  <WeekGrid :days="days" :heading-level="3">
    <template #day="{ day }">
      <button
        type="button"
        data-testid="meetings-day"
        :data-date="day.date"
        :aria-label="label(day)"
        :aria-pressed="day.date === selected"
        :class="
          cn(
            'relative flex aspect-square flex-col items-center justify-center rounded-full text-sm',
            day.date === selected ? 'bg-primary text-primary-foreground' : 'hover:bg-muted',
            day.count > 0 ? 'font-medium' : 'text-muted-foreground',
          )
        "
        @click="emit('select', day.date)"
      >
        {{ dayOfMonth(day.date) }}
        <span
          v-if="day.count > 0"
          data-testid="meetings-count"
          aria-hidden="true"
          class="text-[10px] leading-none"
          >{{ day.count }}</span
        >
      </button>
    </template>
  </WeekGrid>
</template>
