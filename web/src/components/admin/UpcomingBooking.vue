<script setup lang="ts">
import { computed } from "vue";

import type { Booking } from "@/api/generated";
import { formatDayMonthTime, formatInterval } from "@/lib/moscow";

const props = defineProps<{ booking: Booking; now: Date }>();

// Сервер отдаёт только Записи с концом позже «сейчас», так что начавшаяся — идёт.
const inProgress = computed(() => new Date(props.booking.start) <= props.now);
</script>

<template>
  <li data-testid="upcoming-booking" class="flex flex-col gap-1 py-2 text-sm">
    <div class="flex flex-wrap items-baseline gap-x-3 gap-y-1">
      <span data-testid="booking-time" class="font-medium tabular-nums">
        {{ formatInterval(booking.start, booking.end) }}
      </span>
      <span
        v-if="inProgress"
        data-testid="booking-in-progress"
        class="bg-primary text-primary-foreground rounded-full px-2 text-xs"
        >идёт</span
      >
      <span data-testid="booking-meeting-type">{{ booking.meetingType.name }}</span>
      <span data-testid="booking-guest" class="text-muted-foreground"
        >{{ booking.guest.name }} · {{ booking.guest.email }}</span
      >
    </div>
    <div class="text-muted-foreground flex flex-wrap gap-x-3 text-xs">
      <span v-if="booking.guest.comment" data-testid="booking-comment" class="break-words">{{
        booking.guest.comment
      }}</span>
      <span data-testid="booking-created">Создана {{ formatDayMonthTime(booking.createdAt) }}</span>
    </div>
  </li>
</template>
