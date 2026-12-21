<script setup lang="ts">
const tabs = [
  { to: "/admin", label: "Предстоящие встречи" },
  { to: "/admin/meeting-types", label: "Типы встреч" },
  { to: "/admin/personal-time", label: "Личное время" },
  { to: "/admin/settings", label: "Настройки" },
];
</script>

<template>
  <main
    data-testid="admin-section"
    class="mx-auto flex min-h-screen max-w-3xl flex-col gap-6 px-4 py-10"
  >
    <header class="flex flex-col gap-4">
      <div class="flex items-start justify-between gap-4">
        <div class="flex flex-col gap-1">
          <RouterLink to="/" class="text-muted-foreground hover:text-foreground self-start text-sm">
            ← На главную
          </RouterLink>
          <h1 class="text-2xl font-semibold tracking-tight">Для владельца</h1>
        </div>
        <!-- Место под «Сменить пароль» и «Выйти» (вход Владельца, ADR-0003). -->
        <div data-testid="admin-actions" class="flex items-center gap-2"></div>
      </div>

      <nav
        aria-label="Разделы"
        class="bg-muted text-muted-foreground flex gap-1 self-start rounded-lg p-1"
      >
        <RouterLink
          v-for="tab in tabs"
          :key="tab.to"
          :to="tab.to"
          class="hover:text-foreground rounded-md px-3 py-1.5 text-sm font-medium transition-colors"
          exact-active-class="bg-background text-foreground shadow-sm"
        >
          {{ tab.label }}
        </RouterLink>
      </nav>
    </header>

    <RouterView />
  </main>
</template>
