<script setup lang="ts">
import { onMounted, ref } from "vue";

import { apiGetOwner, type Owner } from "@/api/generated";
import { Avatar, AvatarFallback } from "@/components/ui/avatar";
import { Skeleton } from "@/components/ui/skeleton";
import { initials } from "@/lib/initials";

type State = { status: "loading" } | { status: "error" } | { status: "ready"; owner: Owner };

const state = ref<State>({ status: "loading" });

onMounted(async () => {
  try {
    const { data, error } = await apiGetOwner();
    state.value = error || !data ? { status: "error" } : { status: "ready", owner: data };
  } catch {
    state.value = { status: "error" };
  }
});
</script>

<template>
  <header>
    <div v-if="state.status === 'loading'" class="flex items-center gap-4" aria-busy="true">
      <Skeleton class="size-14 rounded-full" />
      <div class="flex flex-col gap-2">
        <Skeleton class="h-7 w-48" />
        <Skeleton class="h-4 w-64" />
      </div>
    </div>

    <div v-else-if="state.status === 'ready'" data-testid="owner" class="flex items-center gap-4">
      <Avatar class="size-14 text-lg">
        <AvatarFallback data-testid="owner-initials">
          {{ initials(state.owner.name) }}
        </AvatarFallback>
      </Avatar>
      <div class="flex flex-col gap-1">
        <h1 class="text-3xl font-semibold tracking-tight">{{ state.owner.name }}</h1>
        <p v-if="state.owner.bio" data-testid="owner-bio" class="text-muted-foreground">
          {{ state.owner.bio }}
        </p>
      </div>
    </div>

    <h1 v-else class="text-3xl font-semibold tracking-tight">Календарь звонков</h1>
  </header>
</template>
