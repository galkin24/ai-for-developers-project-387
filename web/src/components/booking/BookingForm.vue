<script setup lang="ts">
import { ref } from "vue";

import FormField from "@/components/FormField.vue";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Textarea } from "@/components/ui/textarea";

/** Данные Гостя из формы Записи; пустой комментарий не передаётся. */
export type GuestValues = { name: string; email: string; comment?: string };

defineProps<{
  /** Тексты ошибок по полям контракта: name, email, comment. */
  errors?: Record<string, string>;
  submitting?: boolean;
}>();

const emit = defineEmits<{
  submit: [values: GuestValues];
  cancel: [];
}>();

const name = ref("");
const email = ref("");
const comment = ref("");

function onSubmit() {
  const values: GuestValues = { name: name.value, email: email.value };
  if (comment.value !== "") values.comment = comment.value;
  emit("submit", values);
}
</script>

<template>
  <form class="flex flex-col gap-4" novalidate @submit.prevent="onSubmit">
    <FormField v-slot="field" label="Имя" :error="errors?.name">
      <Input
        :id="field.id"
        v-model="name"
        autocomplete="name"
        :aria-invalid="field.invalid"
        :aria-describedby="field.describedBy"
      />
    </FormField>

    <FormField v-slot="field" label="Email" :error="errors?.email">
      <Input
        :id="field.id"
        v-model="email"
        type="email"
        autocomplete="email"
        :aria-invalid="field.invalid"
        :aria-describedby="field.describedBy"
      />
    </FormField>

    <FormField :error="errors?.comment">
      <template #label>
        Комментарий <span class="text-muted-foreground font-normal">(необязательно)</span>
      </template>
      <template #default="field">
        <Textarea
          :id="field.id"
          v-model="comment"
          :aria-invalid="field.invalid"
          :aria-describedby="field.describedBy"
        />
      </template>
    </FormField>

    <div class="flex justify-end gap-2">
      <Button type="button" variant="outline" @click="emit('cancel')">Отмена</Button>
      <Button type="submit" :disabled="submitting">Записаться</Button>
    </div>
  </form>
</template>
