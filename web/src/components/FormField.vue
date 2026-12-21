<script setup lang="ts">
import { computed, useId } from "vue";

import { Label } from "@/components/ui/label";

/**
 * Поле формы: подпись, контрол из слота и под ним ошибка или подсказка.
 * Слот получает `id`, `invalid` и `describedBy` — их нужно передать контролу.
 */
const props = defineProps<{
  label?: string;
  error?: string;
  /** Подсказка под полем; при ошибке вместо неё показывается ошибка. */
  hint?: string;
}>();

defineSlots<{
  default(props: {
    id: string;
    invalid: true | undefined;
    describedBy: string | undefined;
  }): unknown;
  /** Подпись с разметкой вместо `label`. */
  label?(): unknown;
}>();

const id = useId();
const errorId = `${id}-error`;
const hintId = `${id}-hint`;

const describedBy = computed(() => {
  if (props.error) return errorId;
  return props.hint ? hintId : undefined;
});
</script>

<template>
  <div class="flex flex-col gap-2">
    <Label :for="id">
      <slot name="label">{{ label }}</slot>
    </Label>
    <slot v-bind="{ id, invalid: error ? true : undefined, describedBy }" />
    <p v-if="error" :id="errorId" class="text-destructive text-sm">{{ error }}</p>
    <p v-else-if="hint" :id="hintId" class="text-muted-foreground text-sm">{{ hint }}</p>
  </div>
</template>
