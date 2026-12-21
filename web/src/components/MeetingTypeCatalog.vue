<script setup lang="ts">
import { onMounted, ref } from "vue";

import { apiListMeetingTypes, type MeetingType } from "@/api/generated";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader } from "@/components/ui/card";
import { Skeleton } from "@/components/ui/skeleton";
import { formatDuration } from "@/lib/duration";

type State =
  | { status: "loading" }
  | { status: "error" }
  | { status: "ready"; meetingTypes: MeetingType[] };

const state = ref<State>({ status: "loading" });

async function load() {
  state.value = { status: "loading" };
  try {
    const { data, error } = await apiListMeetingTypes();
    state.value =
      error || !data ? { status: "error" } : { status: "ready", meetingTypes: data.meetingTypes };
  } catch {
    state.value = { status: "error" };
  }
}

onMounted(load);
</script>

<template>
  <section aria-labelledby="catalog-title" class="flex flex-col gap-4">
    <h2 id="catalog-title" class="text-lg font-medium">Выберите тип встречи</h2>

    <div v-if="state.status === 'loading'" data-testid="catalog-loading" class="grid gap-3">
      <Skeleton v-for="n in 3" :key="n" class="h-24 w-full rounded-xl" />
    </div>

    <div
      v-else-if="state.status === 'error'"
      data-testid="catalog-error"
      role="alert"
      class="flex flex-col items-start gap-3 rounded-xl border p-4"
    >
      <p>Не удалось загрузить типы встреч. Проверьте соединение и попробуйте ещё раз.</p>
      <Button variant="outline" @click="load">Повторить</Button>
    </div>

    <p
      v-else-if="state.meetingTypes.length === 0"
      data-testid="catalog-empty"
      class="text-muted-foreground"
    >
      Типов встреч пока нет
    </p>

    <ul v-else class="grid gap-3">
      <li
        v-for="meetingType in state.meetingTypes"
        :key="meetingType.id"
        data-testid="meeting-type"
      >
        <RouterLink
          :to="{ name: 'calendar', params: { slug: meetingType.slug } }"
          class="focus-visible:ring-ring/50 block rounded-xl outline-none focus-visible:ring-3"
        >
          <Card class="hover:bg-muted/50 transition-colors">
            <CardHeader class="flex items-baseline justify-between gap-4">
              <h3 class="font-medium">{{ meetingType.name }}</h3>
              <span data-testid="duration" class="text-muted-foreground shrink-0 text-sm">
                {{ formatDuration(meetingType.durationMinutes) }}
              </span>
            </CardHeader>
            <CardContent v-if="meetingType.description" class="text-muted-foreground">
              {{ meetingType.description }}
            </CardContent>
          </Card>
        </RouterLink>
      </li>
    </ul>
  </section>
</template>
