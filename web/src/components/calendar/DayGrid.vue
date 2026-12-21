<script setup lang="ts">
import type { CalendarDay } from "@/api/generated";
import { hasFreeSlot } from "@/lib/calendar";
import { dayOfMonth, formatDayLabel } from "@/lib/moscow";
import { cn } from "@/lib/utils";

import WeekGrid from "./WeekGrid.vue";

defineProps<{ days: CalendarDay[]; selected?: string }>();
const emit = defineEmits<{ select: [date: string] }>();
</script>

<template>
  <WeekGrid :days="days" :heading-level="2">
    <template #day="{ day }">
      <button
        type="button"
        data-testid="calendar-day"
        :data-date="day.date"
        :aria-label="formatDayLabel(day.date)"
        :aria-pressed="day.date === selected"
        :disabled="!hasFreeSlot(day)"
        :class="
          cn(
            'relative flex aspect-square items-center justify-center rounded-full text-sm',
            'disabled:text-muted-foreground/50 disabled:cursor-not-allowed',
            day.date === selected
              ? 'bg-primary text-primary-foreground'
              : 'hover:bg-muted font-medium',
          )
        "
        @click="emit('select', day.date)"
      >
        {{ dayOfMonth(day.date) }}
        <span
          v-if="hasFreeSlot(day)"
          data-testid="free-dot"
          aria-hidden="true"
          :class="
            cn(
              'absolute bottom-1 size-1 rounded-full',
              day.date === selected ? 'bg-primary-foreground' : 'bg-primary',
            )
          "
        />
      </button>
    </template>
  </WeekGrid>
</template>
