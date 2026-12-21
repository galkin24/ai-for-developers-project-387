<script setup lang="ts">
import MeetingTypeCatalog from "@/components/MeetingTypeCatalog.vue";
import OwnerHeader from "@/components/OwnerHeader.vue";
</script>

<template>
  <main class="mx-auto flex min-h-screen max-w-xl flex-col gap-8 px-4 py-10">
    <OwnerHeader />
    <MeetingTypeCatalog />
    <footer class="text-muted-foreground mt-auto border-t pt-6 text-sm">
      <RouterLink to="/admin" class="hover:text-foreground">Для владельца</RouterLink>
    </footer>
  </main>
</template>
