<script setup lang="ts">
import { onMounted, ref } from "vue";

import { apiGetOwner, type Booking } from "@/api/generated";
import { buttonVariants } from "@/components/ui/button";
import { formatSlot } from "@/lib/moscow";

defineProps<{ booking: Booking }>();

// Имя Владельца — для строки «С кем»; если профиль не загрузился, строку не показываем.
const ownerName = ref<string>();

onMounted(async () => {
  try {
    const { data } = await apiGetOwner();
    ownerName.value = data?.name;
  } catch {
    ownerName.value = undefined;
  }
});
</script>

<template>
  <section data-testid="booking-confirmation" class="flex flex-col items-start gap-6">
    <div class="flex flex-col gap-2">
      <h1 class="text-2xl font-semibold tracking-tight">Вы записаны</h1>
      <p class="text-muted-foreground">Ждём вас на встрече в выбранное время.</p>
    </div>

    <dl class="grid w-full gap-x-6 gap-y-3 rounded-xl border p-4 sm:grid-cols-[auto_1fr]">
      <dt class="text-muted-foreground text-sm">Тип встречи</dt>
      <dd data-testid="booking-meeting-type">{{ booking.meetingType.name }}</dd>

      <dt class="text-muted-foreground text-sm">Когда</dt>
      <dd data-testid="booking-when">{{ formatSlot(booking.start, booking.end) }} (Москва)</dd>

      <template v-if="ownerName">
        <dt class="text-muted-foreground text-sm">С кем</dt>
        <dd data-testid="booking-owner">{{ ownerName }}</dd>
      </template>

      <dt class="text-muted-foreground text-sm">Гость</dt>
      <dd data-testid="booking-guest">{{ booking.guest.name }}, {{ booking.guest.email }}</dd>
    </dl>

    <RouterLink to="/" :class="buttonVariants({ variant: 'outline' })">
      ← Ко всем типам встреч
    </RouterLink>
  </section>
</template>
