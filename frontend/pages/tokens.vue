<script setup lang="ts">
import { Plus, Copy, Check, Ban, Trash2, KeyRound } from '@lucide/vue'
import type { AccessToken, PermissionScope, PublicRegistryView } from '~/types/registry'
import { formatDate, formatRelative, copyText } from '~/utils/format'

definePageMeta({ layout: 'user', middleware: 'account' })

const loading = ref(true)
const errorMsg = ref('')
const tokens = ref<AccessToken[]>([])
const registries = ref<PublicRegistryView[]>([])

const createOpen = ref(false)
const saving = ref(false)
const createdPlaintext = ref('')
const copiedSecret = ref(false)

const form = reactive({
  name: '',
  registry_id: '',
  scopes: ['read'] as PermissionScope[],
  namespacesRaw: '',
  expires_days: 90,
})

// A regular user can never hold administrative rights, so the admin scope is
// not offered here. The backend enforces the same ceiling.
const availableScopes: PermissionScope[] = ['read', 'publish', 'delete']

const registryScopeOptions = computed(() => [
  { value: '__all__', label: 'All Registries' },
  ...registries.value.map((r) => ({
    value: r.id,
    label: `${r.name} (/r/${r.slug} · ${r.type})`,
  })),
])

const registryScopeModel = computed({
  get: () => form.registry_id || '__all__',
  set: (v: string) => {
    form.registry_id = v === '__all__' ? '' : v
  },
})

async function loadData() {
  loading.value = true
  errorMsg.value = ''
  try {
    const [tokRes, regRes] = await Promise.all([
      apiFetch<{ tokens: AccessToken[] }>('/api/admin/my/tokens'),
      apiFetch<{ registries: PublicRegistryView[] }>('/api/public/registries'),
    ])
    tokens.value = tokRes.tokens || []
    registries.value = regRes.registries || []
  } catch (err: any) {
    errorMsg.value = err?.message || 'Failed to load your tokens'
  } finally {
    loading.value = false
  }
}

function toggleScope(sc: PermissionScope) {
  const idx = form.scopes.indexOf(sc)
  if (idx === -1) form.scopes.push(sc)
  else form.scopes.splice(idx, 1)
}

async function handleCreate() {
  saving.value = true
  errorMsg.value = ''
  try {
    const namespaces = form.namespacesRaw
      .split(',')
      .map((s) => s.trim())
      .filter(Boolean)

    const res = await apiFetch<{ token: AccessToken; plaintext: string }>('/api/admin/my/tokens', {
      method: 'POST',
      body: JSON.stringify({
        name: form.name.trim(),
        registry_id: form.registry_id,
        scopes: form.scopes,
        namespaces,
        expires_days: Number(form.expires_days) || 0,
      }),
    })
    createdPlaintext.value = res.plaintext
    createOpen.value = false
    form.name = ''
    form.namespacesRaw = ''
    await loadData()
  } catch (err: any) {
    errorMsg.value = err?.message || 'Failed to create token'
  } finally {
    saving.value = false
  }
}

async function handleRevoke(tok: AccessToken) {
  errorMsg.value = ''
  try {
    await apiFetch(`/api/admin/my/tokens/${tok.id}/revoke`, { method: 'POST' })
    await loadData()
  } catch (err: any) {
    errorMsg.value = err?.message || 'Failed to revoke token'
  }
}

async function handleDelete(tok: AccessToken) {
  if (!confirm(`Permanently delete token "${tok.name}"?`)) return
  errorMsg.value = ''
  try {
    await apiFetch(`/api/admin/my/tokens/${tok.id}`, { method: 'DELETE' })
    await loadData()
  } catch (err: any) {
    errorMsg.value = err?.message || 'Failed to delete token'
  }
}

async function copySecret() {
  if (await copyText(createdPlaintext.value)) {
    copiedSecret.value = true
    setTimeout(() => (copiedSecret.value = false), 2000)
  }
}

onMounted(loadData)
</script>

<template>
  <div class="space-y-6">
    <div class="flex flex-wrap items-center justify-between gap-4">
      <div>
        <h1 class="text-2xl font-bold tracking-tight">My Tokens</h1>
        <p class="text-sm text-muted-foreground">
          Create scoped API credentials for CI/CD and local tooling. A token can never exceed your
          own permissions.
        </p>
      </div>
      <UiButton size="sm" @click="createOpen = true">
        <Plus class="h-4 w-4" />
        Create Token
      </UiButton>
    </div>

    <SharedErrorBanner :message="errorMsg" />

    <!-- One-time plaintext reveal banner -->
    <div v-if="createdPlaintext" class="rounded-xl border border-border bg-muted p-5 space-y-3">
      <div class="flex items-center justify-between">
        <div class="text-sm font-semibold text-foreground">
          Token created — copy it now! It will not be shown again.
        </div>
        <UiButton
          variant="outline"
          size="sm"
          type="button"
          class="underline"
          @click="createdPlaintext = ''"
        >
          Dismiss
        </UiButton>
      </div>
      <div
        class="flex items-center gap-2 rounded-lg bg-muted px-3.5 py-2.5 text-xs font-mono text-muted-foreground"
      >
        <span class="flex-1 break-all">{{ createdPlaintext }}</span>
        <UiButton variant="outline" size="sm" type="button" class="shrink-0" @click="copySecret">
          <Check v-if="copiedSecret" class="h-4 w-4 text-muted-foreground" />
          <Copy v-else class="h-4 w-4" />
        </UiButton>
      </div>
    </div>

    <UiCard class="overflow-hidden">
      <UiCardContent>
        <div class="overflow-x-auto">
          <UiTable>
            <UiTableHeader>
              <UiTableRow>
                <UiTableHead>Name &amp; Prefix</UiTableHead>
                <UiTableHead>Registry Scope</UiTableHead>
                <UiTableHead>Permissions</UiTableHead>
                <UiTableHead>Namespaces</UiTableHead>
                <UiTableHead>Status / Expiry</UiTableHead>
                <UiTableHead>Actions</UiTableHead>
              </UiTableRow>
            </UiTableHeader>
            <UiTableBody>
              <UiTableRow v-if="loading">
                <UiTableCell colspan="6">Loading tokens...</UiTableCell>
              </UiTableRow>
              <UiTableRow v-else-if="tokens.length === 0">
                <UiTableCell colspan="6"> You have not created any tokens yet. </UiTableCell>
              </UiTableRow>
              <UiTableRow v-for="tok in tokens" :key="tok.id">
                <UiTableCell>
                  <div class="font-medium text-foreground flex items-center gap-1.5">
                    <KeyRound class="h-3.5 w-3.5 text-muted-foreground" />
                    {{ tok.name }}
                  </div>
                  <div class="font-mono text-xs text-muted-foreground">
                    {{ tok.prefix }}••••••••
                  </div>
                </UiTableCell>
                <UiTableCell>
                  <UiBadge variant="secondary" v-if="tok.registry_slug" class="font-mono">
                    {{ tok.registry_slug }}
                  </UiBadge>
                  <span v-else class="text-muted-foreground">All registries</span>
                </UiTableCell>
                <UiTableCell>
                  <div class="flex flex-wrap gap-1">
                    <UiBadge v-for="sc in tok.scopes" :key="sc" variant="secondary">{{
                      sc
                    }}</UiBadge>
                  </div>
                </UiTableCell>
                <UiTableCell>
                  {{ tok.namespaces?.length ? tok.namespaces.join(', ') : '*' }}
                </UiTableCell>
                <UiTableCell>
                  <UiBadge :variant="tok.revoked ? 'destructive' : 'secondary'">
                    {{ tok.revoked ? 'Revoked' : 'Active' }}
                  </UiBadge>
                  <div class="text-[11px] text-muted-foreground mt-1">
                    {{ tok.expires_at ? `Expires ${formatDate(tok.expires_at)}` : 'No expiry' }}
                    <span v-if="tok.last_used_at">
                      · Used {{ formatRelative(tok.last_used_at) }}</span
                    >
                  </div>
                </UiTableCell>
                <UiTableCell>
                  <div class="inline-flex items-center gap-1">
                    <UiButton
                      v-if="!tok.revoked"
                      variant="ghost"
                      size="sm"
                      title="Revoke"
                      @click="handleRevoke(tok)"
                    >
                      <Ban class="h-3.5 w-3.5 text-muted-foreground" />
                    </UiButton>
                    <UiButton variant="ghost" size="sm" title="Delete" @click="handleDelete(tok)">
                      <Trash2 class="h-3.5 w-3.5 text-destructive" />
                    </UiButton>
                  </div>
                </UiTableCell>
              </UiTableRow>
            </UiTableBody>
          </UiTable>
        </div>
      </UiCardContent>
    </UiCard>

    <UiDialog :open="createOpen" @update:open="(v) => (createOpen = v)">
      <UiDialogContent class="sm:max-w-xl">
        <UiDialogHeader>
          <UiDialogTitle>Create Personal Access Token</UiDialogTitle>
          <UiDialogDescription>
            Tokens are bound to your account and can never grant more than your own permissions.
          </UiDialogDescription>
        </UiDialogHeader>

        <form id="my-token-form" class="space-y-4" @submit.prevent="handleCreate">
          <div class="space-y-1.5">
            <UiLabel>Token Name</UiLabel>
            <UiInput v-model="form.name" placeholder="e.g. my-ci" required />
          </div>

          <div class="space-y-1.5">
            <UiLabel>Registry Scope</UiLabel>
            <UiSelect v-model="registryScopeModel">
              <UiSelectTrigger aria-label="Registry scope">
                <UiSelectValue placeholder="All Registries" />
              </UiSelectTrigger>
              <UiSelectContent>
                <UiSelectItem
                  v-for="opt in registryScopeOptions"
                  :key="opt.value"
                  :value="opt.value"
                >
                  {{ opt.label }}
                </UiSelectItem>
              </UiSelectContent>
            </UiSelect>
          </div>

          <div class="space-y-1.5">
            <UiLabel>Permission Scopes</UiLabel>
            <div class="flex flex-wrap gap-2">
              <UiButton
                size="sm"
                v-for="sc in availableScopes"
                :key="sc"
                type="button"
                :variant="form.scopes.includes(sc) ? 'default' : 'outline'"
                @click="toggleScope(sc)"
              >
                {{ sc }}
              </UiButton>
            </div>
          </div>

          <div class="space-y-1.5">
            <UiLabel>Namespace Restriction (comma separated, empty = all)</UiLabel>
            <UiInput v-model="form.namespacesRaw" placeholder="e.g. my_package, my_org.*" />
          </div>

          <div class="space-y-1.5">
            <UiLabel>Expiry (days, 0 = never)</UiLabel>
            <UiInput v-model.number="form.expires_days" type="number" min="0" />
          </div>
        </form>
        <UiDialogFooter>
          <UiButton variant="outline" @click="createOpen = false">Cancel</UiButton>
          <UiButton type="submit" form="my-token-form" :disabled="saving">
            {{ saving ? 'Creating...' : 'Create Token' }}
          </UiButton>
        </UiDialogFooter>
      </UiDialogContent>
    </UiDialog>
  </div>
</template>
