<script setup lang="ts">
import { computed, onMounted, ref } from "vue";

import {
  apiCreateMeetingType,
  apiListMeetingTypes,
  apiUpdateMeetingType,
  type MeetingType,
  type MeetingTypeCreate,
  type MeetingTypeUpdate,
} from "@/api/generated";
import MeetingTypeForm from "@/components/admin/MeetingTypeForm.vue";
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
import { formatDuration } from "@/lib/duration";

type State =
  | { status: "loading" }
  | { status: "error" }
  | { status: "ready"; meetingTypes: MeetingType[] };

const state = ref<State>({ status: "loading" });

async function load() {
  try {
    const { data, error } = await apiListMeetingTypes();
    state.value =
      error || !data ? { status: "error" } : { status: "ready", meetingTypes: data.meetingTypes };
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
/** Тип встречи, который правится; undefined — окно создания. */
const editing = ref<MeetingType>();
/** Правка со сменой Слага, ждущая подтверждения (ADR-0001: старая ссылка перестанет работать). */
const pendingSlugChange = ref<MeetingTypeUpdate>();
/** Новый ключ — новая форма: поля заново берутся из Типа встречи при каждом открытии. */
const formKey = ref(0);

const dialogTitle = computed(() => {
  if (pendingSlugChange.value) return "Сменить Слаг?";
  return editing.value ? "Изменить тип встречи" : "Новый тип встречи";
});

function openDialog(meetingType?: MeetingType) {
  editing.value = meetingType;
  pendingSlugChange.value = undefined;
  formErrors.value = { fields: {} };
  formKey.value += 1;
  dialogOpen.value = true;
}

async function save(request: () => Promise<{ data?: unknown; error?: unknown }>) {
  submitting.value = true;
  try {
    const { data, error } = await request();
    if (data) {
      dialogOpen.value = false;
      await load();
    } else {
      formErrors.value = toFormErrors(error, { slug_taken: "slug" });
    }
  } catch (error) {
    formErrors.value = toFormErrors(error);
  } finally {
    submitting.value = false;
    pendingSlugChange.value = undefined;
  }
}

function onSubmit(values: MeetingTypeCreate) {
  const meetingType = editing.value;
  if (!meetingType) {
    void save(() => apiCreateMeetingType({ body: values }));
    return;
  }
  const update: MeetingTypeUpdate = {
    slug: values.slug,
    name: values.name,
    description: values.description,
  };
  if (update.slug === meetingType.slug) {
    void saveUpdate(meetingType, update);
  } else {
    pendingSlugChange.value = update;
  }
}

function saveUpdate(meetingType: MeetingType, body: MeetingTypeUpdate) {
  return save(() => apiUpdateMeetingType({ path: { id: meetingType.id }, body }));
}

function confirmSlugChange() {
  if (editing.value && pendingSlugChange.value) {
    void saveUpdate(editing.value, pendingSlugChange.value);
  }
}
</script>

<template>
  <section
    data-testid="meeting-types-page"
    aria-labelledby="meeting-types-title"
    class="flex flex-col gap-4"
  >
    <div class="flex items-center justify-between gap-4">
      <h2 id="meeting-types-title" class="text-lg font-medium">Типы встреч</h2>
      <Button @click="openDialog()">Новый тип</Button>
    </div>

    <div v-if="state.status === 'loading'" class="grid gap-3">
      <Skeleton v-for="n in 3" :key="n" class="h-16 w-full rounded-xl" />
    </div>

    <div
      v-else-if="state.status === 'error'"
      role="alert"
      class="flex flex-col items-start gap-3 rounded-xl border p-4"
    >
      <p>Не удалось загрузить типы встреч. Проверьте соединение и попробуйте ещё раз.</p>
      <Button variant="outline" @click="retry">Повторить</Button>
    </div>

    <p v-else-if="state.meetingTypes.length === 0" class="text-muted-foreground">
      Типов встреч пока нет
    </p>

    <ul v-else class="divide-y rounded-xl border">
      <li
        v-for="meetingType in state.meetingTypes"
        :key="meetingType.id"
        data-testid="admin-meeting-type"
        class="flex flex-col gap-1 p-4"
      >
        <div class="flex items-baseline justify-between gap-4">
          <h3 class="font-medium">{{ meetingType.name }}</h3>
          <div class="flex shrink-0 items-baseline gap-3">
            <span class="text-muted-foreground text-sm">
              {{ formatDuration(meetingType.durationMinutes) }}
            </span>
            <Button
              data-testid="edit-meeting-type"
              variant="outline"
              size="sm"
              :aria-label="`Изменить «${meetingType.name}»`"
              @click="openDialog(meetingType)"
            >
              Изменить
            </Button>
          </div>
        </div>
        <RouterLink
          :to="{ name: 'calendar', params: { slug: meetingType.slug } }"
          class="text-primary self-start text-sm underline-offset-4 hover:underline"
        >
          /book/{{ meetingType.slug }}
        </RouterLink>
      </li>
    </ul>

    <Dialog v-model:open="dialogOpen">
      <DialogContent class="sm:max-w-md">
        <DialogHeader>
          <DialogTitle>{{ dialogTitle }}</DialogTitle>
          <DialogDescription v-if="pendingSlugChange">
            Разосланные ссылки перестанут работать: по старой ссылке Гости увидят «не найдено».
          </DialogDescription>
          <DialogDescription v-else-if="editing">
            Изменения сразу увидят Гости. Уже созданные Записи сохранят прежние название и описание.
          </DialogDescription>
          <DialogDescription v-else>Тип сразу появится в каталоге для Гостей.</DialogDescription>
        </DialogHeader>

        <div
          v-if="editing && pendingSlugChange"
          data-testid="slug-change-confirm"
          class="flex flex-col gap-4"
        >
          <dl class="grid grid-cols-[auto_1fr] gap-x-3 gap-y-1 text-sm">
            <dt class="text-muted-foreground">Было</dt>
            <dd data-testid="old-link" class="break-all line-through">/book/{{ editing.slug }}</dd>
            <dt class="text-muted-foreground">Станет</dt>
            <dd data-testid="new-link" class="break-all font-medium">
              /book/{{ pendingSlugChange.slug }}
            </dd>
          </dl>
          <div class="flex justify-end gap-2">
            <Button type="button" variant="outline" @click="pendingSlugChange = undefined">
              Назад
            </Button>
            <Button type="button" :disabled="submitting" @click="confirmSlugChange">
              Сменить Слаг
            </Button>
          </div>
        </div>

        <!-- Форма скрыта, а не удалена, пока Владелец подтверждает смену Слага: «Назад» вернёт введённое. -->
        <div v-show="!pendingSlugChange" class="flex flex-col gap-4">
          <p v-if="formErrors.message" role="alert" class="text-destructive text-sm">
            {{ formErrors.message }}
          </p>
          <MeetingTypeForm
            :key="formKey"
            :meeting-type="editing"
            :errors="formErrors.fields"
            :submitting="submitting"
            :submit-label="editing ? 'Сохранить' : 'Создать'"
            @submit="onSubmit"
            @cancel="dialogOpen = false"
          />
        </div>
      </DialogContent>
    </Dialog>
  </section>
</template>
