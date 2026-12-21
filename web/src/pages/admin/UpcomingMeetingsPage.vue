<script setup lang="ts">
import { computed, onMounted, ref } from "vue";

import { apiListUpcomingBookings, type Booking } from "@/api/generated";
import MeetingsDayGrid from "@/components/admin/MeetingsDayGrid.vue";
import UpcomingBooking from "@/components/admin/UpcomingBooking.vue";
import { Button } from "@/components/ui/button";
import { Skeleton } from "@/components/ui/skeleton";
import { addDays, formatDayLabel, moscowDate, moscowToday } from "@/lib/moscow";

// Окно Записи — 14 календарных дней с сегодняшнего по Москве, как у Календаря Гостя.
const WINDOW_DAYS = 14;
const NEAR_DAYS = ["Сегодня", "Завтра", "Послезавтра"];

type State =
  | { status: "loading" }
  | { status: "error" }
  | { status: "ready"; now: Date; bookings: Booking[] };

const state = ref<State>({ status: "loading" });
const selected = ref<string>();

async function load() {
  try {
    const { data, error } = await apiListUpcomingBookings();
    state.value =
      error || !data
        ? { status: "error" }
        : { status: "ready", now: new Date(), bookings: data.bookings };
  } catch {
    state.value = { status: "error" };
  }
}

function retry() {
  state.value = { status: "loading" };
  void load();
}

onMounted(load);

const today = computed(() =>
  state.value.status === "ready" ? moscowToday(state.value.now) : undefined,
);

// Записи по датам Москвы; внутри дня порядок сервера — по началу.
const byDate = computed(() => {
  const groups = new Map<string, Booking[]>();
  if (state.value.status !== "ready") return groups;
  for (const booking of state.value.bookings) {
    const date = moscowDate(booking.start);
    groups.set(date, [...(groups.get(date) ?? []), booking]);
  }
  return groups;
});

const nearDays = computed(() =>
  today.value
    ? NEAR_DAYS.map((title, i) => {
        const date = addDays(today.value!, i);
        return { title, date, bookings: byDate.value.get(date) ?? [] };
      })
    : [],
);

const gridDays = computed(() =>
  today.value
    ? Array.from({ length: WINDOW_DAYS }, (_, i) => {
        const date = addDays(today.value!, i);
        return { date, count: byDate.value.get(date)?.length ?? 0 };
      })
    : [],
);

const selectedDate = computed(() => selected.value ?? today.value);
const selectedBookings = computed(() =>
  selectedDate.value ? (byDate.value.get(selectedDate.value) ?? []) : [],
);
</script>

<template>
  <section
    data-testid="upcoming-meetings-page"
    aria-labelledby="upcoming-meetings-title"
    class="flex flex-col gap-6"
  >
    <h2 id="upcoming-meetings-title" class="text-lg font-medium">Предстоящие встречи</h2>

    <div v-if="state.status === 'loading'" class="grid gap-3 md:grid-cols-3">
      <Skeleton v-for="n in 3" :key="n" class="h-28 w-full rounded-xl" />
    </div>

    <div
      v-else-if="state.status === 'error'"
      role="alert"
      class="flex flex-col items-start gap-3 rounded-xl border p-4"
    >
      <p>Не удалось загрузить встречи. Проверьте соединение и попробуйте ещё раз.</p>
      <Button variant="outline" @click="retry">Повторить</Button>
    </div>

    <template v-else>
      <div class="grid gap-3 md:grid-cols-3">
        <section
          v-for="day in nearDays"
          :key="day.date"
          data-testid="day-block"
          class="flex flex-col gap-1 rounded-xl border p-4"
        >
          <h3 data-testid="day-block-title" class="font-medium">{{ day.title }}</h3>
          <p data-testid="day-block-date" class="text-muted-foreground text-xs">
            {{ formatDayLabel(day.date) }}
          </p>
          <ul v-if="day.bookings.length > 0" class="divide-y">
            <UpcomingBooking
              v-for="booking in day.bookings"
              :key="booking.id"
              :booking="booking"
              :now="state.now"
            />
          </ul>
          <p v-else class="text-muted-foreground py-2 text-sm">Встреч нет</p>
        </section>
      </div>

      <div class="grid gap-6 md:grid-cols-[minmax(0,18rem)_1fr]">
        <MeetingsDayGrid :days="gridDays" :selected="selectedDate!" @select="selected = $event" />
        <section
          data-testid="selected-day-meetings"
          aria-labelledby="selected-day-title"
          class="flex flex-col gap-1"
        >
          <h3 id="selected-day-title" data-testid="selected-day-title" class="font-medium">
            {{ formatDayLabel(selectedDate!) }}
          </h3>
          <ul v-if="selectedBookings.length > 0" class="divide-y">
            <UpcomingBooking
              v-for="booking in selectedBookings"
              :key="booking.id"
              :booking="booking"
              :now="state.now"
            />
          </ul>
          <p v-else class="text-muted-foreground py-2 text-sm">Встреч нет</p>
        </section>
      </div>
    </template>
  </section>
</template>
