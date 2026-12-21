<script setup lang="ts">
import { onMounted, ref } from "vue";

import {
  apiGetOwner,
  apiGetWorkingHours,
  apiUpdateOwner,
  apiUpdateWorkingHours,
  type Owner,
  type OwnerUpdate,
  type WorkingHours,
} from "@/api/generated";
import FormField from "@/components/FormField.vue";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Skeleton } from "@/components/ui/skeleton";
import { Textarea } from "@/components/ui/textarea";
import { type FormErrors, toFormErrors } from "@/lib/api-errors";

type State =
  | { status: "loading" }
  | { status: "error" }
  | { status: "ready"; owner: Owner; workingHours: WorkingHours };

const state = ref<State>({ status: "loading" });

const profileName = ref("");
const profileBio = ref("");
const profileErrors = ref<FormErrors>({ fields: {} });
const profileSubmitting = ref(false);
const profileSaved = ref(false);

const hoursStart = ref("09:00");
const hoursEnd = ref("18:00");
const hoursErrors = ref<FormErrors>({ fields: {} });
const hoursSubmitting = ref(false);
const hoursSaved = ref(false);

const HOURS_GRID = timeGrid("07:00", "23:00");

function timeGrid(from: string, to: string): string[] {
  const [fromHour, fromMinute] = from.split(":").map(Number);
  const [toHour, toMinute] = to.split(":").map(Number);
  const result: string[] = [];
  for (
    let minutes = fromHour! * 60 + fromMinute!;
    minutes <= toHour! * 60 + toMinute!;
    minutes += 30
  ) {
    result.push(
      `${String(Math.floor(minutes / 60)).padStart(2, "0")}:${String(minutes % 60).padStart(2, "0")}`,
    );
  }
  return result;
}

async function load() {
  try {
    const [ownerResult, hoursResult] = await Promise.all([apiGetOwner(), apiGetWorkingHours()]);
    if (ownerResult.error || !ownerResult.data || hoursResult.error || !hoursResult.data) {
      state.value = { status: "error" };
      return;
    }
    state.value = {
      status: "ready",
      owner: ownerResult.data,
      workingHours: hoursResult.data,
    };
    profileName.value = ownerResult.data.name;
    profileBio.value = ownerResult.data.bio ?? "";
    hoursStart.value = hoursResult.data.start;
    hoursEnd.value = hoursResult.data.end;
  } catch {
    state.value = { status: "error" };
  }
}

function retry() {
  state.value = { status: "loading" };
  void load();
}

onMounted(load);

async function saveProfile() {
  profileSubmitting.value = true;
  profileErrors.value = { fields: {} };
  profileSaved.value = false;
  const body: OwnerUpdate = { name: profileName.value, bio: profileBio.value };
  try {
    const { data, error } = await apiUpdateOwner({ body });
    if (data) {
      profileName.value = data.name;
      profileBio.value = data.bio ?? "";
      if (state.value.status === "ready") {
        state.value = { ...state.value, owner: data };
      }
      profileSaved.value = true;
    } else {
      profileErrors.value = toFormErrors(error);
    }
  } catch (error) {
    profileErrors.value = toFormErrors(error);
  } finally {
    profileSubmitting.value = false;
  }
}

async function saveWorkingHours() {
  hoursSubmitting.value = true;
  hoursErrors.value = { fields: {} };
  hoursSaved.value = false;
  try {
    const { data, error } = await apiUpdateWorkingHours({
      body: { start: hoursStart.value, end: hoursEnd.value },
    });
    if (data) {
      hoursStart.value = data.start;
      hoursEnd.value = data.end;
      if (state.value.status === "ready") {
        state.value = { ...state.value, workingHours: data };
      }
      hoursSaved.value = true;
    } else {
      hoursErrors.value = toFormErrors(error);
    }
  } catch (error) {
    hoursErrors.value = toFormErrors(error);
  } finally {
    hoursSubmitting.value = false;
  }
}
</script>

<template>
  <section data-testid="settings-page" aria-labelledby="settings-title" class="flex flex-col gap-4">
    <h2 id="settings-title" class="text-lg font-medium">Настройки</h2>

    <div v-if="state.status === 'loading'" class="grid gap-3">
      <Skeleton v-for="n in 2" :key="n" class="h-48 w-full rounded-xl" />
    </div>

    <div
      v-else-if="state.status === 'error'"
      role="alert"
      class="flex flex-col items-start gap-3 rounded-xl border p-4"
    >
      <p>Не удалось загрузить настройки. Проверьте соединение и попробуйте ещё раз.</p>
      <Button variant="outline" @click="retry">Повторить</Button>
    </div>

    <template v-else>
      <div class="flex flex-col gap-4 rounded-xl border p-4">
        <div>
          <h3 class="font-medium">Профиль</h3>
          <p class="text-muted-foreground text-sm">
            Имя и описание сразу видны Гостям на главной странице.
          </p>
        </div>
        <form
          data-testid="profile-settings-form"
          class="flex flex-col gap-4"
          novalidate
          @submit.prevent="saveProfile"
        >
          <p v-if="profileErrors.message" role="alert" class="text-destructive text-sm">
            {{ profileErrors.message }}
          </p>
          <FormField v-slot="field" label="Имя" :error="profileErrors.fields.name">
            <Input
              :id="field.id"
              v-model="profileName"
              autocomplete="off"
              :aria-invalid="field.invalid"
              :aria-describedby="field.describedBy"
            />
          </FormField>
          <FormField v-slot="field" label="Описание" :error="profileErrors.fields.bio">
            <Textarea
              :id="field.id"
              v-model="profileBio"
              :aria-invalid="field.invalid"
              :aria-describedby="field.describedBy"
            />
          </FormField>
          <div class="flex items-center justify-end gap-3">
            <p v-if="profileSaved" role="status" class="text-muted-foreground text-sm">
              Профиль сохранён
            </p>
            <Button type="submit" :disabled="profileSubmitting">Сохранить профиль</Button>
          </div>
        </form>
      </div>

      <div class="flex flex-col gap-4 rounded-xl border p-4">
        <div>
          <h3 class="font-medium">Рабочие часы</h3>
          <p class="text-muted-foreground text-sm">
            Один интервал на рабочие дни Пн–Пт, время московское. Перерывы — через Личное время.
          </p>
        </div>
        <form
          data-testid="working-hours-form"
          class="flex flex-col gap-4"
          novalidate
          @submit.prevent="saveWorkingHours"
        >
          <p v-if="hoursErrors.message" role="alert" class="text-destructive text-sm">
            {{ hoursErrors.message }}
          </p>
          <div class="grid grid-cols-2 gap-3">
            <FormField v-slot="field" label="Начало" :error="hoursErrors.fields.start">
              <select
                :id="field.id"
                v-model="hoursStart"
                :aria-invalid="field.invalid"
                :aria-describedby="field.describedBy"
                class="border-input focus-visible:border-ring focus-visible:ring-ring/50 aria-invalid:border-destructive dark:bg-input/30 h-8 w-full rounded-lg border bg-transparent px-2 text-base outline-none focus-visible:ring-3 md:text-sm"
              >
                <option v-for="time in HOURS_GRID" :key="time" :value="time">{{ time }}</option>
              </select>
            </FormField>
            <FormField v-slot="field" label="Конец" :error="hoursErrors.fields.end">
              <select
                :id="field.id"
                v-model="hoursEnd"
                :aria-invalid="field.invalid"
                :aria-describedby="field.describedBy"
                class="border-input focus-visible:border-ring focus-visible:ring-ring/50 aria-invalid:border-destructive dark:bg-input/30 h-8 w-full rounded-lg border bg-transparent px-2 text-base outline-none focus-visible:ring-3 md:text-sm"
              >
                <option v-for="time in HOURS_GRID" :key="time" :value="time">{{ time }}</option>
              </select>
            </FormField>
          </div>
          <div class="flex items-center justify-end gap-3">
            <p v-if="hoursSaved" role="status" class="text-muted-foreground text-sm">
              Рабочие часы сохранены
            </p>
            <Button type="submit" :disabled="hoursSubmitting">Сохранить часы</Button>
          </div>
        </form>
      </div>
    </template>
  </section>
</template>
