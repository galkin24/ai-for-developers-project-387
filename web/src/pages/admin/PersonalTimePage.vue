<script setup lang="ts">
import { onMounted, ref } from "vue";

import {
  apiCreatePersonalTime,
  apiDeletePersonalTime,
  apiListPersonalTime,
  type PersonalTime,
  type PersonalTimeCreate,
} from "@/api/generated";
import PersonalTimeForm from "@/components/admin/PersonalTimeForm.vue";
import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { Skeleton } from "@/components/ui/skeleton";
import { type FormErrors, toFormErrors } from "@/lib/api-errors";
import { formatDayLabel, formatInterval, moscowDate } from "@/lib/moscow";

type State =
  | { status: "loading" }
  | { status: "error" }
  | { status: "ready"; personalTime: PersonalTime[] };

const state = ref<State>({ status: "loading" });
const deleteError = ref<string>();

async function load() {
  try {
    const { data, error } = await apiListPersonalTime();
    state.value =
      error || !data ? { status: "error" } : { status: "ready", personalTime: data.personalTime };
  } catch {
    state.value = { status: "error" };
  }
}

function retry() {
  state.value = { status: "loading" };
  void load();
}

onMounted(load);

const dialogOpen = ref(false);
const submitting = ref(false);
const formErrors = ref<FormErrors>({ fields: {} });
const formKey = ref(0);
const deletingId = ref<string>();

function when(personalTime: PersonalTime): string {
  return `${formatDayLabel(moscowDate(personalTime.start))}, ${formatInterval(personalTime.start, personalTime.end)}`;
}

function openDialog() {
  formErrors.value = { fields: {} };
  formKey.value += 1;
  dialogOpen.value = true;
}

async function create(values: PersonalTimeCreate) {
  submitting.value = true;
  try {
    const { data, error } = await apiCreatePersonalTime({ body: values });
    if (data) {
      dialogOpen.value = false;
      await load();
    } else {
      formErrors.value = toFormErrors(error);
    }
  } catch (error) {
    formErrors.value = toFormErrors(error);
  } finally {
    submitting.value = false;
  }
}

async function remove(personalTime: PersonalTime) {
  deletingId.value = personalTime.id;
  deleteError.value = undefined;
  try {
    const { error } = await apiDeletePersonalTime({ path: { id: personalTime.id } });
    if (error) {
      deleteError.value = error.message;
    } else {
      await load();
    }
  } catch (error) {
    deleteError.value = toFormErrors(error).message;
  } finally {
    deletingId.value = undefined;
  }
}
</script>

<template>
  <section
    data-testid="personal-time-page"
    aria-labelledby="personal-time-title"
    class="flex flex-col gap-4"
  >
    <div class="flex items-center justify-between gap-4">
      <h2 id="personal-time-title" class="text-lg font-medium">Личное время</h2>
      <Button @click="openDialog">Добавить</Button>
    </div>

    <p v-if="deleteError" role="alert" class="text-destructive text-sm">{{ deleteError }}</p>

    <div v-if="state.status === 'loading'" class="grid gap-3">
      <Skeleton v-for="n in 3" :key="n" class="h-16 w-full rounded-xl" />
    </div>

    <div
      v-else-if="state.status === 'error'"
      role="alert"
      class="flex flex-col items-start gap-3 rounded-xl border p-4"
    >
      <p>Не удалось загрузить личное время. Проверьте соединение и попробуйте ещё раз.</p>
      <Button variant="outline" @click="retry">Повторить</Button>
    </div>

    <p v-else-if="state.personalTime.length === 0" class="text-muted-foreground">
      Личного времени пока нет
    </p>

    <ul v-else class="divide-y rounded-xl border">
      <li
        v-for="item in state.personalTime"
        :key="item.id"
        data-testid="personal-time-item"
        class="flex items-center justify-between gap-4 p-4"
      >
        <span data-testid="personal-time-when" class="text-sm tabular-nums">{{ when(item) }}</span>
        <Button
          data-testid="delete-personal-time"
          variant="outline"
          size="sm"
          :disabled="deletingId === item.id"
          :aria-label="`Удалить личное время ${when(item)}`"
          @click="remove(item)"
        >
          Удалить
        </Button>
      </li>
    </ul>

    <Dialog v-model:open="dialogOpen">
      <DialogContent class="sm:max-w-md">
        <DialogHeader>
          <DialogTitle>Новое личное время</DialogTitle>
          <DialogDescription>
            Гости увидят закрытые часы как занятые. Время московское.
          </DialogDescription>
        </DialogHeader>

        <p v-if="formErrors.message" role="alert" class="text-destructive text-sm">
          {{ formErrors.message }}
        </p>
        <PersonalTimeForm
          :key="formKey"
          :errors="formErrors.fields"
          :submitting="submitting"
          @submit="create"
          @cancel="dialogOpen = false"
        />
      </DialogContent>
    </Dialog>
  </section>
</template>
