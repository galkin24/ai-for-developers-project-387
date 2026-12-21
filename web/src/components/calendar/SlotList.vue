<script setup lang="ts">
import type { CalendarDay, Slot } from "@/api/generated";
import { formatDayLabel, formatInterval } from "@/lib/moscow";
import { cn } from "@/lib/utils";

defineProps<{ day: CalendarDay }>();
const emit = defineEmits<{ select: [slot: Slot] }>();
</script>

<template>
  <section aria-labelledby="selected-day" class="flex flex-col gap-2">
    <h2 id="selected-day" data-testid="selected-day" class="font-medium">
      {{ formatDayLabel(day.date) }}
    </h2>
    <ul class="flex max-h-80 flex-col gap-2 overflow-y-auto pr-1">
      <li v-for="slot in day.slots" :key="slot.start">
        <button
          type="button"
          data-testid="slot"
          :disabled="!slot.available"
          :class="
            cn(
              'flex w-full items-center justify-between rounded-md border px-3 py-2 text-sm',
              slot.available
                ? 'hover:border-primary'
                : 'bg-muted text-muted-foreground cursor-not-allowed',
            )
          "
          @click="emit('select', slot)"
        >
          <span data-testid="slot-time">{{ formatInterval(slot.start, slot.end) }}</span>
          <span v-if="!slot.available" class="text-xs">занято</span>
        </button>
      </li>
    </ul>
  </section>
</template>
