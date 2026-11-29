<script setup lang="ts">
import { Copy, Check, Terminal, Package, Layers, Clock, Download, FileCode } from '@lucide/vue'
import type { PublicRegistryView } from '~/types/registry'
import { formatRelative, formatDate, formatBytes, copyText } from '~/utils/format'

const props = defineProps<{
  registry: PublicRegistryView
  packageName: string
}>()

interface GoVersionItem {
  version: string
  info_time?: string
  published_at?: string
  zip_size?: number
  zip_cached?: boolean
}

interface GoModuleDetail {
  id: string
  path: string
  origin: 'hosted' | 'cached'
  description?: string
  latest_version?: string
  version_count: number
  total_size_bytes?: number
  downloads: number
  updated_at: string
  versions: GoVersionItem[]
}

const loading = ref(true)
const errorMsg = ref('')
const detail = ref<GoModuleDetail | null>(null)
const copiedKey = ref('')

const hostedUrl = computed(() => {
  if (typeof window === 'undefined') return props.registry.base_path
  return `${window.location.origin}${props.registry.base_path}`
})

const proxyUrl = computed(() => hostedUrl.value)

async function loadDetail() {
  loading.value = true
  errorMsg.value = ''
  try {
    detail.value = await apiFetch<GoModuleDetail>(
      `${props.registry.base_path}/api/modules/${encodeURIComponent(props.packageName)}`,
    )
  } catch (err: any) {
    errorMsg.value = err?.message || 'Failed to load Go module details'
  } finally {
    loading.value = false
  }
}

async function copySnippet(key: string, text: string) {
  if (await copyText(text)) {
    copiedKey.value = key
    setTimeout(() => {
      if (copiedKey.value === key) copiedKey.value = ''
    }, 2000)
  }
}

onMounted(loadDetail)
watch(() => [props.registry.slug, props.packageName], loadDetail)
</script>

<template>
  <div class="mx-auto max-w-6xl px-4 sm:px-6 py-8">
    <div class="mb-5">
      <NuxtLink
        :to="`/explore/${registry.slug}`"
        class="inline-flex items-center gap-1.5 text-sm text-muted-foreground hover:text-foreground transition-colors"
      >
        ← Back to {{ registry.name }}
      </NuxtLink>
    </div>

    <UiSkeleton v-if="loading" class="rounded-xl h-56" />

    <SharedErrorBanner v-else-if="errorMsg" :message="errorMsg" />

    <div v-else-if="detail" class="space-y-6">
      <!-- Module header -->
      <UiCard>
        <UiCardContent>
          <div class="flex flex-col md:flex-row md:items-start justify-between gap-4">
            <div class="space-y-2 min-w-0">
              <div class="flex flex-wrap items-center gap-2.5">
                <h1 class="text-2xl sm:text-3xl font-bold tracking-tight text-foreground font-mono">
                  {{ detail.path }}
                </h1>
                <UiBadge variant="secondary" v-if="detail.latest_version" class="font-mono">
                  {{ detail.latest_version }}
                </UiBadge>
                <UiBadge :variant="detail.origin === 'hosted' ? 'secondary' : 'secondary'">
                  {{ detail.origin === 'hosted' ? 'Hosted Locally' : 'Cached Upstream' }}
                </UiBadge>
              </div>
              <p v-if="detail.description" class="text-sm text-muted-foreground max-w-2xl">
                {{ detail.description }}
              </p>
              <div class="flex flex-wrap items-center gap-3 text-xs text-muted-foreground pt-1">
                <span
                  >Proxy: <strong class="font-mono text-foreground">{{ proxyUrl }}</strong></span
                >
                <span>•</span>
                <span>Updated {{ formatDate(detail.updated_at) }}</span>
              </div>
            </div>

            <div class="flex flex-col gap-2 shrink-0">
              <UiButton
                variant="outline"
                size="sm"
                type="button"
                class="inline-flex items-center justify-between gap-3 font-mono"
                title="Copy the GOPROXY URL"
                @click="copySnippet('proxy', proxyUrl)"
              >
                <span class="truncate max-w-[16rem]">GOPROXY={{ proxyUrl }}</span>
                <Check
                  v-if="copiedKey === 'proxy'"
                  class="h-3.5 w-3.5 text-muted-foreground shrink-0"
                />
                <Copy v-else class="h-3.5 w-3.5 text-muted-foreground shrink-0" />
              </UiButton>
              <UiButton
                variant="outline"
                size="sm"
                type="button"
                class="inline-flex items-center justify-between gap-3 font-mono"
                title="Copy the go get command"
                @click="
                  copySnippet(
                    'get',
                    `GOPROXY=${proxyUrl} go get ${detail.path}@${detail.latest_version || 'latest'}`,
                  )
                "
              >
                <span class="truncate max-w-[16rem]"
                  >go get {{ detail.path }}@{{ detail.latest_version || 'latest' }}</span
                >
                <Check
                  v-if="copiedKey === 'get'"
                  class="h-3.5 w-3.5 text-muted-foreground shrink-0"
                />
                <Copy v-else class="h-3.5 w-3.5 text-muted-foreground shrink-0" />
              </UiButton>
            </div>
          </div>
        </UiCardContent>
      </UiCard>

      <!-- Summary cards -->
      <div class="grid grid-cols-2 lg:grid-cols-4 gap-3">
        <UiCard>
          <UiCardContent>
            <div class="flex items-center gap-2 text-xs text-muted-foreground">
              <Package class="h-3.5 w-3.5" />
              Latest Version
            </div>
            <p class="mt-1.5 font-mono text-sm font-semibold text-foreground truncate">
              {{ detail.latest_version || '—' }}
            </p>
          </UiCardContent>
        </UiCard>
        <UiCard>
          <UiCardContent>
            <div class="flex items-center gap-2 text-xs text-muted-foreground">
              <Layers class="h-3.5 w-3.5" />
              Versions
            </div>
            <p class="mt-1.5 font-mono text-sm font-semibold text-foreground">
              {{ detail.version_count }}
            </p>
          </UiCardContent>
        </UiCard>
        <UiCard>
          <UiCardContent>
            <div class="flex items-center gap-2 text-xs text-muted-foreground">
              <Download class="h-3.5 w-3.5" />
              Downloads
            </div>
            <p class="mt-1.5 font-mono text-sm font-semibold text-foreground">
              {{ detail.downloads }}
            </p>
          </UiCardContent>
        </UiCard>
        <UiCard>
          <UiCardContent>
            <div class="flex items-center gap-2 text-xs text-muted-foreground">
              <FileCode class="h-3.5 w-3.5" />
              Cached Size
            </div>
            <p class="mt-1.5 font-mono text-sm font-semibold text-foreground">
              {{ formatBytes(detail.total_size_bytes) }}
            </p>
          </UiCardContent>
        </UiCard>
      </div>

      <!-- Versions table -->
      <UiCard class="overflow-hidden">
        <UiCardContent>
          <div class="border-b px-5 py-4">
            <h2 class="text-base font-semibold text-foreground">Versions</h2>
            <p class="mt-0.5 text-xs text-muted-foreground">
              Each version is served over the standard GOPROXY protocol.
            </p>
          </div>
          <div class="overflow-x-auto">
            <UiTable>
              <UiTableHeader>
                <UiTableRow>
                  <UiTableHead>Version</UiTableHead>
                  <UiTableHead>Published</UiTableHead>
                  <UiTableHead>Size</UiTableHead>
                  <UiTableHead>Cached</UiTableHead>
                  <UiTableHead>Install</UiTableHead>
                </UiTableRow>
              </UiTableHeader>
              <UiTableBody>
                <UiTableRow v-for="v in detail.versions" :key="v.version">
                  <UiTableCell>{{ v.version }}</UiTableCell>
                  <UiTableCell>
                    {{ formatRelative(v.info_time || v.published_at) }}
                  </UiTableCell>
                  <UiTableCell>
                    {{ formatBytes(v.zip_size) }}
                  </UiTableCell>
                  <UiTableCell>
                    <UiBadge :variant="v.zip_cached ? 'secondary' : 'secondary'">
                      {{ v.zip_cached ? 'Yes' : 'No' }}
                    </UiBadge>
                  </UiTableCell>
                  <UiTableCell>
                    <UiButton
                      variant="outline"
                      size="sm"
                      type="button"
                      class="inline-flex items-center gap-1.5 font-mono"
                      @click="
                        copySnippet(
                          'v-' + v.version,
                          `GOPROXY=${proxyUrl} go get ${detail.path}@${v.version}`,
                        )
                      "
                    >
                      <Terminal class="h-3 w-3" />
                      go get
                      <Check
                        v-if="copiedKey === 'v-' + v.version"
                        class="h-3 w-3 text-muted-foreground"
                      />
                      <Copy v-else class="h-3 w-3 text-muted-foreground" />
                    </UiButton>
                  </UiTableCell>
                </UiTableRow>
                <UiTableRow v-if="!detail.versions || detail.versions.length === 0">
                  <UiTableCell colspan="5">
                    No versions have been mirrored for this module yet.
                  </UiTableCell>
                </UiTableRow>
              </UiTableBody>
            </UiTable>
          </div>
        </UiCardContent>
      </UiCard>
    </div>
  </div>
</template>
