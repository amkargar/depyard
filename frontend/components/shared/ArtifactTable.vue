<script setup lang="ts">
import { Trash2, ExternalLink } from '@lucide/vue'
import type { ArtifactDescriptor } from '~/types/registry'
import { formatBytes, formatRelative, encodePathSegments } from '~/utils/format'
import { getRegistryExplorer } from '~/utils/registryExplorers'

const props = defineProps<{
  items: ArtifactDescriptor[]
  registrySlug: string
  registryType?: string
  canDelete: boolean
  loading?: boolean
}>()

const emit = defineEmits<{
  (e: 'delete', artifact: ArtifactDescriptor): void
}>()

const hasDetailPage = computed(() => {
  if (!props.registryType) return true
  return Boolean(getRegistryExplorer(props.registryType)?.detail)
})
</script>

<template>
  <div class="overflow-x-auto rounded-lg border bg-card">
    <UiTable>
      <UiTableHeader>
        <UiTableRow>
          <UiTableHead>Artifact</UiTableHead>
          <UiTableHead>Latest</UiTableHead>
          <UiTableHead>Origin</UiTableHead>
          <UiTableHead>Size</UiTableHead>
          <UiTableHead>Digest</UiTableHead>
          <UiTableHead>Updated</UiTableHead>
          <UiTableHead>Actions</UiTableHead>
        </UiTableRow>
      </UiTableHeader>
      <UiTableBody>
        <UiTableRow v-if="loading">
          <UiTableCell colspan="7">Loading artifacts...</UiTableCell>
        </UiTableRow>
        <UiTableRow v-else-if="items.length === 0">
          <UiTableCell colspan="7"> No artifacts found in this registry. </UiTableCell>
        </UiTableRow>
        <UiTableRow v-for="item in items" :key="item.id">
          <UiTableCell>
            <div class="font-medium text-foreground break-all">
              {{ item.name }}
            </div>
            <div
              v-if="item.description"
              class="text-xs text-muted-foreground line-clamp-1 max-w-xs"
            >
              {{ item.description }}
            </div>
          </UiTableCell>
          <UiTableCell>
            {{ item.version || '—' }}
            <span v-if="item.version_count" class="text-muted-foreground">
              ({{ item.version_count }})
            </span>
          </UiTableCell>
          <UiTableCell>
            <UiBadge :variant="item.origin === 'hosted' ? 'secondary' : 'secondary'">
              {{ item.origin }}
            </UiBadge>
          </UiTableCell>
          <UiTableCell>{{ formatBytes(item.size_bytes) }}</UiTableCell>
          <UiTableCell>
            {{ item.digest ? item.digest.slice(0, 12) + '…' : '—' }}
          </UiTableCell>
          <UiTableCell>{{ formatRelative(item.updated_at) }}</UiTableCell>
          <UiTableCell>
            <div class="inline-flex items-center gap-1">
              <NuxtLink
                v-if="hasDetailPage"
                :to="`/explore/${registrySlug}/packages/${encodePathSegments(item.name)}`"
                class="inline-flex h-8 w-8 items-center justify-center rounded-md text-muted-foreground hover:bg-muted hover:text-foreground"
                title="View in Explorer"
              >
                <ExternalLink class="h-3.5 w-3.5" />
              </NuxtLink>
              <a
                v-else
                :href="`/r/${registrySlug}/${item.name}`"
                target="_blank"
                rel="noopener noreferrer"
                class="inline-flex h-8 w-8 items-center justify-center rounded-md text-muted-foreground hover:bg-muted hover:text-foreground"
                title="Download Artifact"
              >
                <ExternalLink class="h-3.5 w-3.5" />
              </a>
              <UiButton
                variant="outline"
                size="sm"
                v-if="canDelete"
                type="button"
                class="inline-flex w-8 items-center justify-center"
                title="Delete artifact"
                @click="emit('delete', item)"
              >
                <Trash2 class="h-3.5 w-3.5" />
              </UiButton>
            </div>
          </UiTableCell>
        </UiTableRow>
      </UiTableBody>
    </UiTable>
  </div>
</template>
