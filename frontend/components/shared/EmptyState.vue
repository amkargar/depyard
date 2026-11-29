<script setup lang="ts">
import { PackageOpen } from '@lucide/vue'

withDefaults(
  defineProps<{
    title: string
    description?: string
  }>(),
  { description: '' },
)
</script>

<template>
  <div
    class="flex flex-col items-center justify-center rounded-lg border border-dashed py-12 px-6 text-center"
  >
    <UiBadge variant="secondary">
      <slot name="icon">
        <PackageOpen class="h-6 w-6" />
      </slot>
    </UiBadge>
    <h3 class="text-sm font-semibold text-foreground">{{ title }}</h3>
    <p v-if="description" class="mt-1 max-w-md text-xs text-muted-foreground">
      {{ description }}
    </p>
    <div v-if="$slots.action" class="mt-4">
      <slot name="action" />
    </div>
  </div>
</template>
