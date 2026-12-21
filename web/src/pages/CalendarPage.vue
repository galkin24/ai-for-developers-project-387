<script setup lang="ts">
import { ref, watch } from "vue";
import { useRoute } from "vue-router";

import {
  apiCreateBooking,
  apiGetCalendar,
  apiGetMeetingType,
  type Booking,
  type Calendar,
  type MeetingType,
  type Slot,
} from "@/api/generated";
import BookingConfirmation from "@/components/booking/BookingConfirmation.vue";
import BookingForm, { type GuestValues } from "@/components/booking/BookingForm.vue";
import BookingCalendar from "@/components/calendar/BookingCalendar.vue";
import { Button, buttonVariants } from "@/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { Skeleton } from "@/components/ui/skeleton";
import { type FormErrors, toFormErrors } from "@/lib/api-errors";
import { formatDuration } from "@/lib/duration";
import { formatSlot } from "@/lib/moscow";

type State =
  | { status: "loading" }
  | { status: "not-found" }
  | { status: "error" }
  | { status: "ready"; meetingType: MeetingType };

type CalendarState =
  | { status: "loading" }
  | { status: "error" }
  | { status: "ready"; calendar: Calendar };

const route = useRoute();
const state = ref<State>({ status: "loading" });
const calendarState = ref<CalendarState>({ status: "loading" });

const slug = () => String(route.params.slug);

function load() {
  void loadMeetingType();
  void loadCalendar();
}

/** Загружает Календарь заново; уже показанный Календарь остаётся на экране до ответа. */
async function loadCalendar() {
  if (calendarState.value.status !== "ready") calendarState.value = { status: "loading" };
  try {
    const { data } = await apiGetCalendar({ path: { slug: slug() } });
    calendarState.value = data ? { status: "ready", calendar: data } : { status: "error" };
  } catch {
    calendarState.value = { status: "error" };
  }
}

async function loadMeetingType() {
  state.value = { status: "loading" };
  try {
    const { data, error } = await apiGetMeetingType({
      path: { slug: slug() },
    });
    if (data) {
      state.value = { status: "ready", meetingType: data };
    } else if (error?.code === "not_found") {
      state.value = { status: "not-found" };
    } else {
      state.value = { status: "error" };
    }
  } catch {
    state.value = { status: "error" };
  }
}

// Запись: выбранный Слот открывает модальное окно с формой; после успеха — подтверждение.
const selectedSlot = ref<Slot>();
const dialogOpen = ref(false);
const submitting = ref(false);
const formErrors = ref<FormErrors>({ fields: {} });
const slotTaken = ref(false);
const booking = ref<Booking>();

function openBooking(slot: Slot) {
  selectedSlot.value = slot;
  formErrors.value = { fields: {} };
  slotTaken.value = false;
  dialogOpen.value = true;
}

async function book(meetingType: MeetingType, guest: GuestValues) {
  const slot = selectedSlot.value;
  if (!slot) return;
  submitting.value = true;
  try {
    const { data, error } = await apiCreateBooking({
      body: { meetingTypeId: meetingType.id, start: slot.start, ...guest },
    });
    if (data) {
      dialogOpen.value = false;
      booking.value = data;
    } else if (error?.code === "slot_taken") {
      // Слот заняли, пока Гость заполнял форму: показываем свежий Календарь и баннер.
      dialogOpen.value = false;
      slotTaken.value = true;
      void loadCalendar();
    } else {
      formErrors.value = bookingErrors(error);
    }
  } catch (error) {
    formErrors.value = toFormErrors(error);
  } finally {
    submitting.value = false;
  }
}

/**
 * Ошибка у поля `start` значит, что Слот уже нельзя выбрать (например, он начался):
 * у формы нет такого поля, поэтому текст идёт общей строкой, а Календарь обновляется.
 */
function bookingErrors(error: unknown): FormErrors {
  const errors = toFormErrors(error);
  const { start, ...fields } = errors.fields;
  if (start === undefined) return errors;
  void loadCalendar();
  return { fields, message: start };
}

watch(
  () => route.params.slug,
  () => {
    calendarState.value = { status: "loading" };
    booking.value = undefined;
    slotTaken.value = false;
    load();
  },
  { immediate: true },
);
</script>

<template>
  <main class="mx-auto flex min-h-screen max-w-3xl flex-col gap-6 px-4 py-10">
    <BookingConfirmation v-if="booking" :booking="booking" />

    <section
      v-else-if="state.status === 'not-found'"
      data-testid="meeting-type-not-found"
      class="flex flex-col items-start gap-4"
    >
      <h1 class="text-2xl font-semibold tracking-tight">Тип встречи не найден</h1>
      <p class="text-muted-foreground">
        Возможно, ссылка устарела. Выберите тип встречи в каталоге.
      </p>
      <RouterLink to="/" :class="buttonVariants({ variant: 'outline' })">
        ← Ко всем типам встреч
      </RouterLink>
    </section>

    <template v-else>
      <RouterLink to="/" class="text-muted-foreground hover:text-foreground self-start text-sm">
        ← Ко всем типам встреч
      </RouterLink>

      <div v-if="state.status === 'loading'" class="flex flex-col gap-2" aria-busy="true">
        <Skeleton class="h-8 w-64" />
        <Skeleton class="h-4 w-full" />
        <Skeleton class="h-4 w-40" />
      </div>

      <div
        v-else-if="state.status === 'error'"
        data-testid="meeting-type-error"
        role="alert"
        class="flex flex-col items-start gap-3 rounded-xl border p-4"
      >
        <p>Не удалось загрузить тип встречи. Проверьте соединение и попробуйте ещё раз.</p>
        <Button variant="outline" @click="load">Повторить</Button>
      </div>

      <template v-else>
        <header data-testid="meeting-type-header" class="flex flex-col gap-2">
          <h1 class="text-2xl font-semibold tracking-tight">{{ state.meetingType.name }}</h1>
          <p v-if="state.meetingType.description" class="text-muted-foreground">
            {{ state.meetingType.description }}
          </p>
          <p class="text-muted-foreground flex gap-3 text-sm">
            <span data-testid="duration">{{
              formatDuration(state.meetingType.durationMinutes)
            }}</span>
            <span aria-hidden="true">·</span>
            <span data-testid="time-zone">Москва (UTC+3)</span>
          </p>
        </header>

        <div
          v-if="calendarState.status === 'loading'"
          data-testid="calendar-loading"
          aria-busy="true"
          class="grid gap-6 sm:grid-cols-2"
        >
          <Skeleton class="h-64 w-full rounded-xl" />
          <Skeleton class="h-64 w-full rounded-xl" />
        </div>

        <div
          v-else-if="calendarState.status === 'error'"
          data-testid="calendar-error"
          role="alert"
          class="flex flex-col items-start gap-3 rounded-xl border p-4"
        >
          <p>Не удалось загрузить свободное время. Проверьте соединение и попробуйте ещё раз.</p>
          <Button variant="outline" @click="loadCalendar">Повторить</Button>
        </div>

        <template v-else>
          <div
            v-if="slotTaken"
            data-testid="slot-taken-banner"
            role="alert"
            class="border-destructive/50 text-destructive rounded-xl border p-4 text-sm"
          >
            Это время только что заняли. Выберите другое — Календарь уже обновлён.
          </div>
          <BookingCalendar :calendar="calendarState.calendar" @select-slot="openBooking" />
        </template>

        <Dialog v-model:open="dialogOpen">
          <DialogContent class="sm:max-w-md">
            <DialogHeader>
              <DialogTitle>{{ state.meetingType.name }}</DialogTitle>
              <DialogDescription v-if="selectedSlot">
                {{ formatSlot(selectedSlot.start, selectedSlot.end) }} (Москва)
              </DialogDescription>
            </DialogHeader>
            <p v-if="formErrors.message" role="alert" class="text-destructive text-sm">
              {{ formErrors.message }}
            </p>
            <BookingForm
              :errors="formErrors.fields"
              :submitting="submitting"
              @submit="book(state.meetingType, $event)"
              @cancel="dialogOpen = false"
            />
          </DialogContent>
        </Dialog>
      </template>
    </template>
  </main>
</template>
