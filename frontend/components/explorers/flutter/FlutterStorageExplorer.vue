<script setup lang="ts">
import {
  Search,
  Copy,
  Check,
  Download,
  FileCode2,
  HardDrive,
  ExternalLink,
  RefreshCw,
  Terminal,
} from '@lucide/vue'
import type { PublicRegistryView } from '~/types/registry'
import { formatBytes, formatRelative, copyText } from '~/utils/format'

const props = defineProps<{
  registry: PublicRegistryView
}>()

interface FlutterArtifactItem {
  id: string
  path: string
  category: string
  content_type: string
  size_bytes: number
  digest: string
  is_manifest: boolean
  downloads: number
  fetched_at: string
  updated_at: string
}

interface FlutterArtifactListResponse {
  artifacts: FlutterArtifactItem[]
  total: number
  page: number
  limit: number
  allowed_prefixes?: string[]
}

const searchQuery = ref('')
const categoryFilter = ref('')
const page = ref(1)
const limit = 20
const loading = ref(true)
const errorMsg = ref('')
const artifacts = ref<FlutterArtifactItem[]>([])
const total = ref(0)
const allowedPrefixes = ref<string[]>([])
const copiedKey = ref('')
const shellTab = ref<'posix' | 'powershell'>('posix')
const activeSection = ref<'artifacts' | 'versions'>('artifacts')

const storageBaseUrl = computed(() => {
  if (typeof window === 'undefined') return props.registry.base_path
  return `${window.location.origin}${props.registry.base_path}`
})

const rootBaseUrl = computed(() => {
  if (typeof window === 'undefined') return ''
  return window.location.origin
})

const setupSnippet = computed(() => {
  if (shellTab.value === 'powershell') {
    return `$env:FLUTTER_STORAGE_BASE_URL="${storageBaseUrl.value}"`
  }
  return `export FLUTTER_STORAGE_BASE_URL="${storageBaseUrl.value}"`
})

const categories = [
  { key: '', label: 'All Cached Objects' },
  { key: 'flutter_infra_release', label: 'SDK Releases' },
  { key: 'flutter_infra', label: 'Engine & Infra' },
  { key: 'download.flutter.io', label: 'Gradle / Maven' },
  { key: 'dart-archive', label: 'Dart SDK' },
]

const quickManifests = [
  {
    label: 'Linux Releases JSON',
    path: 'flutter_infra_release/releases/releases_linux.json',
  },
  {
    label: 'macOS Releases JSON',
    path: 'flutter_infra_release/releases/releases_macos.json',
  },
  {
    label: 'Windows Releases JSON',
    path: 'flutter_infra_release/releases/releases_windows.json',
  },
]

async function loadArtifacts() {
  loading.value = true
  errorMsg.value = ''
  try {
    const params = new URLSearchParams({
      page: String(page.value),
      limit: String(limit),
    })
    if (searchQuery.value.trim()) params.set('q', searchQuery.value.trim())
    if (categoryFilter.value) params.set('category', categoryFilter.value)

    const res = await apiFetch<FlutterArtifactListResponse>(
      `${props.registry.base_path}/api/artifacts?${params.toString()}`,
    )
    artifacts.value = res.artifacts || []
    total.value = res.total || 0
    allowedPrefixes.value = res.allowed_prefixes || []
  } catch (err: any) {
    errorMsg.value = err?.message || 'Failed to load Flutter storage artifacts'
  } finally {
    loading.value = false
  }
}

function handleSearch() {
  page.value = 1
  loadArtifacts()
}

function setCategory(cat: string) {
  categoryFilter.value = cat
  page.value = 1
  loadArtifacts()
}

async function copySnippet(key: string, text: string) {
  if (await copyText(text)) {
    copiedKey.value = key
    setTimeout(() => {
      if (copiedKey.value === key) copiedKey.value = ''
    }, 2000)
  }
}

onMounted(loadArtifacts)
watch(
  () => props.registry.slug,
  () => {
    page.value = 1
    loadArtifacts()
  },
)
</script>

<template>
  <UiTabs v-model="activeSection" class="space-y-6">
    <!-- Hero banner -->
    <section class="bg-muted text-foreground border-b border-border">
      <div class="mx-auto max-w-6xl px-4 sm:px-6 py-10 sm:py-12">
        <div class="flex flex-wrap items-center gap-2 text-xs text-muted-foreground mb-3">
          <UiBadge variant="secondary" class="inline-flex items-center gap-1">
            Flutter Storage Mirror
          </UiBadge>
          <UiBadge variant="secondary" class="capitalize">{{ registry.mode }}</UiBadge>
          <UiBadge variant="secondary" class="capitalize">{{ registry.visibility }}</UiBadge>
          <UiBadge variant="secondary" v-if="registry.is_default" class="">
            Default FLUTTER_STORAGE_BASE_URL
          </UiBadge>
        </div>

        <div class="flex flex-col lg:flex-row lg:items-end justify-between gap-6">
          <div class="max-w-2xl">
            <h1 class="flex items-center gap-3 text-2xl sm:text-3xl font-bold tracking-tight">
              <SharedRegistryIcon :type="registry.type" class="size-7" />
              <span>{{ registry.name }}</span>
            </h1>
            <p class="mt-1.5 text-sm text-muted-foreground">
              {{
                registry.description ||
                'Caching mirror for Flutter SDK releases, engine artifacts, Dart archives, and Gradle Maven dependencies.'
              }}
            </p>
          </div>

          <UiButton
            variant="outline"
            size="sm"
            type="button"
            class="inline-flex items-center gap-2.5 font-mono text-left"
            @click="copySnippet('hero', setupSnippet)"
          >
            <Terminal class="h-3.5 w-3.5 text-muted-foreground shrink-0" />
            <span class="truncate max-w-[340px]">{{ setupSnippet }}</span>
            <Check v-if="copiedKey === 'hero'" class="h-3.5 w-3.5 text-muted-foreground shrink-0" />
            <Copy v-else class="h-3.5 w-3.5 text-muted-foreground shrink-0" />
          </UiButton>
        </div>

        <!-- Search bar -->
        <form class="mt-6 max-w-2xl flex items-center gap-2" @submit.prevent="handleSearch">
          <div class="relative flex-1">
            <UiInputGroup>
              <UiInputGroupInput
                v-model="searchQuery"
                type="text"
                placeholder="Filter cached storage paths (e.g. releases_linux.json, flutter_engine, .jar)..."
              />
              <UiInputGroupAddon><Search /></UiInputGroupAddon>
            </UiInputGroup>
          </div>
          <UiButton type="submit"> Filter </UiButton>
        </form>
      </div>
    </section>

    <!-- Main Content -->
    <section class="mx-auto max-w-6xl px-4 sm:px-6 py-8 space-y-6">
      <!-- Setup & Quick Manifests row -->
      <div class="grid grid-cols-1 lg:grid-cols-3 gap-4">
        <UiCard class="lg:col-span-2">
          <UiCardContent class="space-y-3">
            <div class="flex flex-wrap items-center justify-between gap-2">
              <div>
                <h2 class="text-sm font-semibold">Client Setup (FLUTTER_STORAGE_BASE_URL)</h2>
                <p class="text-xs text-muted-foreground">
                  Point the Flutter CLI and Gradle engine downloads to this mirror. Release
                  manifests automatically rewrite
                  <code class="font-mono">base_url</code> to this server.
                </p>
              </div>
              <div class="inline-flex rounded-md border bg-muted/40 p-0.5 text-xs">
                <UiButton
                  size="sm"
                  type="button"
                  :variant="shellTab === 'posix' ? 'default' : 'outline'"
                  @click="shellTab = 'posix'"
                >
                  macOS / Linux
                </UiButton>
                <UiButton
                  size="sm"
                  type="button"
                  :variant="shellTab === 'powershell' ? 'default' : 'outline'"
                  @click="shellTab = 'powershell'"
                >
                  PowerShell
                </UiButton>
              </div>
            </div>

            <div
              class="relative rounded-lg bg-muted text-muted-foreground p-3.5 font-mono text-xs overflow-x-auto"
            >
              <pre>{{ setupSnippet }}</pre>
              <UiButton
                variant="outline"
                size="sm"
                type="button"
                class="absolute right-2.5 top-2.5 inline-flex items-center gap-1 text-[11px]"
                @click="copySnippet('box', setupSnippet)"
              >
                <Check v-if="copiedKey === 'box'" class="h-3 w-3 text-muted-foreground" />
                <Copy v-else class="h-3 w-3" />
                {{ copiedKey === 'box' ? 'Copied' : 'Copy' }}
              </UiButton>
            </div>

            <p v-if="registry.is_default && rootBaseUrl" class="text-[11px] text-muted-foreground">
              Root compatibility is active for this default instance: you may also set
              <code class="font-mono text-foreground"
                >FLUTTER_STORAGE_BASE_URL={{ rootBaseUrl }}</code
              >.
            </p>
          </UiCardContent>
        </UiCard>

        <UiCard>
          <UiCardContent class="space-y-3">
            <h2 class="text-sm font-semibold">Quick Release Manifests</h2>
            <p class="text-xs text-muted-foreground">
              Open any manifest URL below to trigger on-demand upstream fetch, URL rewriting, and
              caching.
            </p>
            <div class="space-y-2">
              <a
                v-for="m in quickManifests"
                :key="m.path"
                :href="`${registry.base_path}/${m.path}`"
                target="_blank"
                rel="noopener noreferrer"
                class="flex items-center justify-between rounded-md border px-3 py-2 text-xs font-medium hover:border-primary/50 hover:bg-muted/30 transition-colors"
              >
                <span class="inline-flex items-center gap-2">
                  <FileCode2 class="h-3.5 w-3.5 text-primary" />
                  {{ m.label }}
                </span>
                <ExternalLink class="h-3.5 w-3.5 text-muted-foreground" />
              </a>
            </div>
            <div v-if="allowedPrefixes.length > 0" class="pt-1 border-t">
              <div class="text-[11px] text-muted-foreground mb-1">Allowed Storage Prefixes</div>
              <div class="flex flex-wrap gap-1">
                <UiBadge
                  variant="secondary"
                  v-for="p in allowedPrefixes"
                  :key="p"
                  class="font-mono text-[10px]"
                >
                  /{{ p }}
                </UiBadge>
              </div>
            </div>
          </UiCardContent>
        </UiCard>
      </div>

      <!-- Section switcher: cached artifacts vs. Flutter SDK version registry -->
      <UiTabsList class="max-w-full justify-start overflow-x-auto">
        <UiTabsTrigger
          :value="tab.key"
          v-for="tab in [
            { key: 'artifacts', label: `Cached Artifacts (${total})` },
            { key: 'versions', label: 'Flutter SDK Versions' },
          ]"
          :key="tab.key"
        >
          {{ tab.label }}
        </UiTabsTrigger>
      </UiTabsList>

      <!-- Flutter SDK Version Registry: every version + FLUTTER_STORAGE_BASE_URL resolution -->
      <UiTabsContent value="versions" as-child>
        <SharedFlutterVersionRegistry
          :endpoint="`${registry.base_path}/api/registry`"
          unavailable-hint="Release manifests could not be fetched from this mirror's upstream. Cached artifacts remain available; retry once the upstream storage host is reachable."
        />
      </UiTabsContent>

      <UiTabsContent value="artifacts" class="space-y-6">
        <!-- Category filter pills & Refresh -->
        <div class="flex flex-wrap items-center justify-between gap-3">
          <div class="flex flex-wrap items-center gap-1.5">
            <UiButton
              size="sm"
              v-for="cat in categories"
              :key="cat.key"
              type="button"
              :variant="categoryFilter === cat.key ? 'default' : 'outline'"
              @click="setCategory(cat.key)"
            >
              {{ cat.label }}
            </UiButton>
          </div>

          <div class="flex items-center gap-3 text-xs text-muted-foreground">
            <span>{{ total }} cached object{{ total === 1 ? '' : 's' }}</span>
            <UiButton variant="outline" size="sm" @click="loadArtifacts">
              <RefreshCw class="h-3.5 w-3.5" />
              Refresh
            </UiButton>
          </div>
        </div>

        <SharedErrorBanner :message="errorMsg" />

        <!-- Cached Storage Artifacts Table -->
        <div class="overflow-x-auto rounded-lg border bg-card">
          <UiTable>
            <UiTableHeader>
              <UiTableRow>
                <UiTableHead>Storage Path</UiTableHead>
                <UiTableHead>Category</UiTableHead>
                <UiTableHead>Size</UiTableHead>
                <UiTableHead>SHA-256</UiTableHead>
                <UiTableHead>Downloads</UiTableHead>
                <UiTableHead>Cached</UiTableHead>
                <UiTableHead>Download</UiTableHead>
              </UiTableRow>
            </UiTableHeader>
            <UiTableBody>
              <UiTableRow v-if="loading">
                <UiTableCell colspan="7"> Loading cached Flutter storage artifacts... </UiTableCell>
              </UiTableRow>
              <UiTableRow v-else-if="artifacts.length === 0">
                <UiTableCell colspan="7">
                  <div class="flex flex-col items-center gap-2 text-muted-foreground">
                    <HardDrive class="h-7 w-7 opacity-40" />
                    <p class="text-sm font-medium text-foreground">
                      No cached Flutter artifacts yet
                    </p>
                    <p class="text-xs max-w-md">
                      Artifacts are cached automatically on first request when Flutter downloads SDK
                      archives, engine binaries, or release manifests through this mirror.
                    </p>
                  </div>
                </UiTableCell>
              </UiTableRow>
              <UiTableRow v-for="item in artifacts" :key="item.id">
                <UiTableCell>
                  <div class="font-mono text-xs text-foreground break-all">
                    {{ item.path }}
                  </div>
                  <div class="text-[11px] text-muted-foreground mt-0.5">
                    {{ item.content_type }}
                  </div>
                </UiTableCell>
                <UiTableCell>
                  <div class="flex items-center gap-1.5">
                    <UiBadge variant="secondary" class="capitalize">{{
                      item.category || 'storage'
                    }}</UiBadge>
                    <UiBadge v-if="item.is_manifest" variant="secondary">Manifest</UiBadge>
                  </div>
                </UiTableCell>
                <UiTableCell>
                  {{ formatBytes(item.size_bytes) }}
                </UiTableCell>
                <UiTableCell>
                  {{ item.digest ? item.digest.slice(0, 12) + '…' : '—' }}
                </UiTableCell>
                <UiTableCell>
                  <span class="inline-flex items-center gap-1">
                    <Download class="h-3 w-3" />
                    {{ item.downloads }}
                  </span>
                </UiTableCell>
                <UiTableCell>
                  {{ formatRelative(item.updated_at) }}
                </UiTableCell>
                <UiTableCell>
                  <a
                    :href="`${registry.base_path}/${item.path}`"
                    target="_blank"
                    rel="noopener noreferrer"
                    class="inline-flex items-center gap-1 rounded-md border px-2.5 py-1 text-xs font-medium text-primary hover:bg-muted transition-colors"
                  >
                    <Download class="h-3 w-3" />
                    Fetch
                  </a>
                </UiTableCell>
              </UiTableRow>
            </UiTableBody>
          </UiTable>
        </div>

        <SharedPaginationBar
          :page="page"
          :limit="limit"
          :total="total"
          @change="
            (p) => {
              page = p
              loadArtifacts()
            }
          "
        />
      </UiTabsContent>
    </section>
  </UiTabs>
</template>
