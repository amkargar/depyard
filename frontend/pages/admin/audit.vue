<script setup lang="ts">
import { RefreshCw } from '@lucide/vue'
import type { AuditEntry, RegistryInstance } from '~/types/registry'
import { formatDateTime } from '~/utils/format'

definePageMeta({ layout: 'admin' })

const loading = ref(true)
const errorMsg = ref('')
const entries = ref<AuditEntry[]>([])
const total = ref(0)
const page = ref(1)
const limit = 25
const registryFilter = ref('__all__')
const actionFilter = ref('__all__')
const registries = ref<RegistryInstance[]>([])

const registryOptions = computed(() => [
  { value: '__all__', label: 'All Registries' },
  ...registries.value.map((r) => ({
    value: r.id,
    label: `${r.name} (${r.slug})`,
  })),
])

const AUDIT_ACTIONS = [
  'auth.login',
  'registry.create',
  'registry.update',
  'registry.toggle',
  'registry.delete',
  'token.create',
  'token.revoke',
  'artifact.publish',
  'artifact.delete',
  'cache.purge',
  'settings.update',
  'settings.base_config.apply',
  'user.create',
  'user.delete',
]

const actionOptions = computed(() => [
  { value: '__all__', label: 'All Actions' },
  ...AUDIT_ACTIONS.map((a) => ({ value: a, label: a })),
])

async function loadData() {
  loading.value = true
  errorMsg.value = ''
  try {
    const params = new URLSearchParams({
      limit: String(limit),
      offset: String((page.value - 1) * limit),
    })
    if (registryFilter.value && registryFilter.value !== '__all__')
      params.set('registry_id', registryFilter.value)
    if (actionFilter.value && actionFilter.value !== '__all__')
      params.set('action', actionFilter.value)

    const [logRes, regRes] = await Promise.all([
      apiFetch<{ entries: AuditEntry[]; total: number }>(
        `/api/admin/audit-logs?${params.toString()}`,
      ),
      registries.value.length === 0
        ? apiFetch<{ registries: RegistryInstance[] }>('/api/admin/registries')
        : Promise.resolve({ registries: registries.value }),
    ])
    entries.value = logRes.entries || []
    total.value = logRes.total || 0
    registries.value = regRes.registries || []
  } catch (err: any) {
    errorMsg.value = err?.message || 'Failed to load audit logs'
  } finally {
    loading.value = false
  }
}

onMounted(loadData)
</script>

<template>
  <div class="space-y-6">
    <div class="flex flex-wrap items-center justify-between gap-4">
      <div>
        <h1 class="text-2xl font-bold tracking-tight">Audit Logs</h1>
        <p class="text-sm text-muted-foreground">
          Security-relevant administrative and publishing events across all registries.
        </p>
      </div>
      <UiButton variant="outline" size="sm" :disabled="loading" @click="loadData">
        <RefreshCw :class="['h-3.5 w-3.5', loading ? 'animate-spin' : '']" />
        Refresh
      </UiButton>
    </div>

    <div class="flex flex-wrap items-center gap-3">
      <UiSelect
        v-model="registryFilter"
        @update:model-value="
          () => {
            page = 1
            loadData()
          }
        "
      >
        <UiSelectTrigger class="w-56" aria-label="Filter by registry">
          <UiSelectValue placeholder="All Registries" />
        </UiSelectTrigger>
        <UiSelectContent>
          <UiSelectItem v-for="opt in registryOptions" :key="opt.value" :value="opt.value">
            {{ opt.label }}
          </UiSelectItem>
        </UiSelectContent>
      </UiSelect>

      <UiSelect
        v-model="actionFilter"
        @update:model-value="
          () => {
            page = 1
            loadData()
          }
        "
      >
        <UiSelectTrigger class="w-48" aria-label="Filter by action">
          <UiSelectValue placeholder="All Actions" />
        </UiSelectTrigger>
        <UiSelectContent>
          <UiSelectItem v-for="opt in actionOptions" :key="opt.value" :value="opt.value">
            {{ opt.label }}
          </UiSelectItem>
        </UiSelectContent>
      </UiSelect>
    </div>

    <SharedErrorBanner :message="errorMsg" />

    <UiCard class="overflow-hidden">
      <UiCardContent>
        <div class="overflow-x-auto">
          <UiTable>
            <UiTableHeader>
              <UiTableRow>
                <UiTableHead>Timestamp</UiTableHead>
                <UiTableHead>Actor</UiTableHead>
                <UiTableHead>Action</UiTableHead>
                <UiTableHead>Target</UiTableHead>
                <UiTableHead>Result</UiTableHead>
              </UiTableRow>
            </UiTableHeader>
            <UiTableBody>
              <UiTableRow v-if="loading">
                <UiTableCell colspan="5">Loading audit logs...</UiTableCell>
              </UiTableRow>
              <UiTableRow v-else-if="entries.length === 0">
                <UiTableCell colspan="5">No matching audit entries.</UiTableCell>
              </UiTableRow>
              <UiTableRow v-for="entry in entries" :key="entry.id">
                <UiTableCell>
                  {{ formatDateTime(entry.timestamp) }}
                </UiTableCell>
                <UiTableCell>
                  <span class="font-medium text-foreground">{{ entry.actor_name }}</span>
                  <span class="text-muted-foreground"> ({{ entry.actor_type }})</span>
                </UiTableCell>
                <UiTableCell>{{ entry.action }}</UiTableCell>
                <UiTableCell>{{ entry.target || '—' }}</UiTableCell>
                <UiTableCell>
                  <UiBadge :variant="entry.success ? 'secondary' : 'destructive'">
                    {{ entry.success ? 'Success' : 'Failed' }}
                  </UiBadge>
                </UiTableCell>
              </UiTableRow>
            </UiTableBody>
          </UiTable>
        </div>
      </UiCardContent>
    </UiCard>

    <SharedPaginationBar
      :page="page"
      :limit="limit"
      :total="total"
      @change="
        (p) => {
          page = p
          loadData()
        }
      "
    />
  </div>
</template>
