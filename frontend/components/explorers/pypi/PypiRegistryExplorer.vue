<script setup lang="ts">
import {
  Search,
  Copy,
  Check,
  Package,
  Layers,
  Download,
  ArrowRight,
  Terminal,
  Box,
} from '@lucide/vue'
import type { PublicRegistryView } from '~/types/registry'
import { formatRelative, copyText } from '~/utils/format'

const props = defineProps<{
  registry: PublicRegistryView
}>()

interface PyProjectItem {
  id: string
  name: string
  display_name?: string
  origin: 'hosted' | 'cached'
  summary?: string
  latest_version?: string
  release_count: number
  file_count: number
  downloads: number
  updated_at?: string
}

interface PyListResponse {
  projects: PyProjectItem[]
  total: number
  page: number
  limit: number
}

const searchQuery = ref('')
const page = ref(1)
const limit = 15
const loading = ref(true)
const errorMsg = ref('')
const projects = ref<PyProjectItem[]>([])
const total = ref(0)
const copiedUrl = ref(false)

const hostedUrl = computed(() => {
  if (typeof window === 'undefined') return props.registry.base_path
  return `${window.location.origin}${props.registry.base_path}`
})

const indexUrl = computed(() => `${hostedUrl.value}/simple`)

async function loadProjects() {
  loading.value = true
  errorMsg.value = ''
  try {
    const params = new URLSearchParams({
      page: String(page.value),
      limit: String(limit),
    })
    if (searchQuery.value.trim()) params.set('q', searchQuery.value.trim())

    const res = await apiFetch<PyListResponse>(
      `${props.registry.base_path}/api/projects?${params.toString()}`,
    )
    projects.value = res.projects || []
    total.value = res.total || 0
  } catch (err: any) {
    errorMsg.value = err?.message || 'Failed to load Python packages'
  } finally {
    loading.value = false
  }
}

function handleSearch() {
  page.value = 1
  loadProjects()
}

async function copyIndexUrl() {
  if (await copyText(indexUrl.value)) {
    copiedUrl.value = true
    setTimeout(() => (copiedUrl.value = false), 2000)
  }
}

async function copyPipInstall() {
  if (await copyText(`pip install --index-url ${indexUrl.value}/ requests`)) {
    copiedUrl.value = true
    setTimeout(() => (copiedUrl.value = false), 2000)
  }
}

const totalPages = computed(() => Math.max(1, Math.ceil(total.value / limit)))

function goToPage(p: number) {
  if (p < 1 || p > totalPages.value) return
  page.value = p
  loadProjects()
}

onMounted(loadProjects)
watch(
  () => props.registry.slug,
  () => {
    page.value = 1
    loadProjects()
  },
)
</script>

<template>
  <div>
    <!-- Python-flavored hero banner -->
    <section class="bg-muted text-foreground border-b border-border">
      <div class="mx-auto max-w-6xl px-4 sm:px-6 py-10 sm:py-12">
        <div class="flex flex-wrap items-center gap-2 text-xs text-muted-foreground mb-3">
          <UiBadge variant="secondary" class="inline-flex items-center gap-1">
            <Box class="h-3 w-3" />
            Python Packages
          </UiBadge>
          <UiBadge variant="secondary" class="capitalize">{{ registry.mode }}</UiBadge>
          <UiBadge variant="secondary" class="capitalize">{{ registry.visibility }}</UiBadge>
          <UiBadge variant="secondary" v-if="registry.is_default" class="">
            Default Instance
          </UiBadge>
        </div>

        <div class="flex flex-col lg:flex-row lg:items-end justify-between gap-6">
          <div>
            <h1 class="flex items-center gap-3 text-2xl sm:text-3xl font-bold tracking-tight">
              <SharedRegistryIcon :type="registry.type" class="size-7" />
              <span>{{ registry.name }}</span>
            </h1>
            <p class="mt-1.5 text-sm text-muted-foreground max-w-2xl">
              {{
                registry.description ||
                'Self-hosted Python package index (PEP 503 Simple Repository API).'
              }}
            </p>
          </div>

          <UiButton
            variant="outline"
            size="sm"
            type="button"
            class="inline-flex items-center gap-2.5 font-mono text-left"
            title="Copy the package index URL"
            @click="copyIndexUrl"
          >
            <Terminal class="h-4 w-4 shrink-0 text-muted-foreground" />
            <span class="truncate">{{ indexUrl }}</span>
            <Check v-if="copiedUrl" class="h-4 w-4 shrink-0 text-muted-foreground" />
            <Copy v-else class="h-4 w-4 shrink-0 text-muted-foreground" />
          </UiButton>
        </div>
      </div>
    </section>

    <section class="mx-auto max-w-6xl px-4 sm:px-6 py-8 space-y-5">
      <!-- Setup snippet -->
      <div class="rounded-xl border bg-card p-4">
        <h2 class="text-sm font-semibold text-foreground">Use this index</h2>
        <p class="mt-1 text-xs text-muted-foreground">
          Point pip or uv at this mirror, then install packages normally:
        </p>
        <div class="mt-3 grid grid-cols-1 sm:grid-cols-2 gap-2">
          <div
            class="relative rounded-lg bg-muted p-3.5 pr-10 font-mono text-xs text-muted-foreground"
          >
            <code>pip install --index-url {{ indexUrl }}/ requests</code>
            <UiButton
              variant="outline"
              size="sm"
              type="button"
              class="absolute right-2.5 top-2.5"
              aria-label="Copy pip install command"
              @click="copyPipInstall"
            >
              <Check v-if="copiedUrl" class="h-3.5 w-3.5 text-muted-foreground" />
              <Copy v-else class="h-3.5 w-3.5" />
            </UiButton>
          </div>
          <div
            class="relative rounded-lg bg-muted p-3.5 pr-10 font-mono text-xs text-muted-foreground"
          >
            <code>uv pip install --index-url {{ indexUrl }}/ requests</code>
            <UiButton
              variant="outline"
              size="sm"
              type="button"
              class="absolute right-2.5 top-2.5"
              aria-label="Copy uv pip install command"
              @click="copyPipInstall"
            >
              <Check v-if="copiedUrl" class="h-3.5 w-3.5 text-muted-foreground" />
              <Copy v-else class="h-3.5 w-3.5" />
            </UiButton>
          </div>
        </div>
      </div>

      <!-- Search -->
      <div class="flex flex-col sm:flex-row gap-3 sm:items-center">
        <form class="relative flex-1" @submit.prevent="handleSearch">
          <Search
            class="absolute left-3 top-1/2 -translate-y-1/2 h-4 w-4 text-muted-foreground pointer-events-none"
          />
          <UiInput
            v-model="searchQuery"
            type="search"
            placeholder="Search packages by name…"
            class="w-full"
          />
        </form>
      </div>

      <SharedErrorBanner v-if="errorMsg" :message="errorMsg" />

      <UiSkeleton v-if="loading" class="rounded-xl h-40" />

      <div v-else-if="projects.length === 0" class="rounded-xl border bg-card">
        <SharedEmptyState
          title="No Python packages found"
          description="Nothing has been mirrored into this index yet. Install a package through it to populate the cache."
        />
      </div>

      <div v-else class="grid grid-cols-1 md:grid-cols-2 gap-3">
        <NuxtLink
          v-for="p in projects"
          :key="p.id"
          :to="`/explore/${registry.slug}/packages/${encodeURIComponent(p.name)}`"
          class="group rounded-xl border bg-card p-4 transition-colors hover:border-border"
        >
          <div class="flex items-start justify-between gap-3">
            <div class="min-w-0">
              <h3
                class="font-mono text-sm font-semibold text-foreground truncate group-hover:text-muted-foreground"
              >
                {{ p.display_name || p.name }}
              </h3>
              <p v-if="p.summary" class="mt-1 text-xs text-muted-foreground line-clamp-2">
                {{ p.summary }}
              </p>
            </div>
            <ArrowRight
              class="h-4 w-4 shrink-0 text-muted-foreground group-hover:text-muted-foreground"
            />
          </div>
          <div class="mt-3 flex flex-wrap items-center gap-3 text-xs text-muted-foreground">
            <span v-if="p.latest_version" class="inline-flex items-center gap-1 font-mono">
              <Package class="h-3 w-3" />
              {{ p.latest_version }}
            </span>
            <span class="inline-flex items-center gap-1">
              <Layers class="h-3 w-3" />
              {{ p.release_count }} release{{ p.release_count === 1 ? '' : 's' }}
            </span>
            <span class="inline-flex items-center gap-1">
              <Download class="h-3 w-3" />
              {{ p.downloads }}
            </span>
            <span v-if="p.updated_at">{{ formatRelative(p.updated_at) }}</span>
          </div>
        </NuxtLink>
      </div>

      <SharedPaginationBar
        v-if="!loading && projects.length > 0"
        :page="page"
        :limit="limit"
        :total="total"
        @change="goToPage"
      />
    </section>
  </div>
</template>
