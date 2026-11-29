<script setup lang="ts">
import { Package } from '@lucide/vue'
import { registryIcons } from '~/utils/registry-icons'

const props = defineProps<{ type: string }>()
const icon = computed(() => registryIcons[props.type])
</script>

<template>
  <svg
    v-if="icon"
    viewBox="0 0 24 24"
    fill="currentColor"
    class="size-5 shrink-0"
    aria-hidden="true"
    :data-registry-icon="type"
  >
    <path :d="icon.path" />
  </svg>
  <Package v-else class="size-5 shrink-0" aria-hidden="true" data-registry-icon="unknown" />
</template>
