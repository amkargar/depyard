<script setup lang="ts">
import { Search, Copy, Check, Download, Package, Layers, Clock, ArrowRight } from '@lucide/vue'
import type { PublicRegistryView } from '~/types/registry'
import { formatRelative, copyText, encodePathSegments } from '~/utils/format'

const props = defineProps<{
  registry: PublicRegistryView
}>()

interface PubPackageItem {
  id: string
  name: string
  origin: 'hosted' | 'cached'
  description?: string
  homepage?: string
  repository?: string
  latest_version?: string
  version_count: number
  is_discontinued: boolean
  downloads: number
  updated_at: string
}

interface PubListResponse {
  packages: PubPackageItem[]
  total: number
  page: number
  limit: number
}

const searchQuery = ref('')
const originFilter = ref<'' | 'hosted' | 'cached'>('')
const page = ref(1)
const limit = 15
const loading = ref(true)
const errorMsg = ref('')
const packages = ref<PubPackageItem[]>([])
const total = ref(0)
const copiedUrl = ref(false)

const hostedUrl = computed(() => {
  if (typeof window === 'undefined') return props.registry.base_path
  return `${window.location.origin}${props.registry.base_path}`
})

async function loadPackages() {
  loading.value = true
  errorMsg.value = ''
  try {
    const params = new URLSearchParams({
      page: String(page.value),
      limit: String(limit),
    })
    if (searchQuery.value.trim()) params.set('q', searchQuery.value.trim())
    if (originFilter.value) params.set('origin', originFilter.value)

    const res = await apiFetch<PubListResponse>(
      `${props.registry.base_path}/api/packages?${params.toString()}`,
    )
    packages.value = res.packages || []
    total.value = res.total || 0
  } catch (err: any) {
    errorMsg.value = err?.message || 'Failed to load Pub packages'
  } finally {
    loading.value = false
  }
}

function handleSearch() {
  page.value = 1
  loadPackages()
}

function setOrigin(origin: '' | 'hosted' | 'cached') {
  originFilter.value = origin
  page.value = 1
  loadPackages()
}

async function copyHostedUrl() {
  if (await copyText(`export PUB_HOSTED_URL="${hostedUrl.value}"`)) {
    copiedUrl.value = true
    setTimeout(() => (copiedUrl.value = false), 2000)
  }
}

onMounted(loadPackages)
watch(
  () => props.registry.slug,
  () => {
    page.value = 1
    loadPackages()
  },
)
</script>

<template>
  <div>
    <!-- pub.dev-inspired hero banner -->
    <section class="bg-muted text-foreground border-b border-border">
      <div class="mx-auto max-w-6xl px-4 sm:px-6 py-10 sm:py-12">
        <div class="flex flex-wrap items-center gap-2 text-xs text-muted-foreground mb-3">
          <UiBadge variant="secondary" class="inline-flex items-center gap-1">
            Dart &amp; Flutter Pub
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
              {{ registry.description || 'Self-hosted Dart and Flutter package repository.' }}
            </p>
          </div>

          <UiButton
            variant="outline"
            size="sm"
            type="button"
            class="inline-flex items-center gap-2.5 font-mono text-left"
            @click="copyHostedUrl"
          >
            <span class="truncate max-w-[300px] sm:max-w-[380px]"
              >PUB_HOSTED_URL={{ hostedUrl }}</span
            >
            <Check v-if="copiedUrl" class="h-3.5 w-3.5 text-muted-foreground shrink-0" />
            <Copy v-else class="h-3.5 w-3.5 text-muted-foreground shrink-0" />
          </UiButton>
        </div>

        <!-- Centered pub.dev-style search input -->
        <form class="mt-7 max-w-2xl" @submit.prevent="handleSearch">
          <div class="relative flex items-center">
            <Search class="absolute left-3.5 h-4 w-4 text-muted-foreground pointer-events-none" />
            <UiInput
              v-model="searchQuery"
              type="text"
              placeholder="Search Dart & Flutter packages..."
              class="w-full"
            />
            <UiButton type="submit" class="absolute right-1.5"> Search </UiButton>
          </div>
        </form>
      </div>
    </section>

    <!-- Package catalog -->
    <section class="mx-auto max-w-6xl px-4 sm:px-6 py-8">
      <div class="flex flex-wrap items-center justify-between gap-4 mb-6">
        <div class="flex items-center gap-1.5">
          <UiButton
            size="sm"
            type="button"
            :variant="originFilter === '' ? 'default' : 'outline'"
            @click="setOrigin('')"
          >
            All Packages ({{ total }})
          </UiButton>
          <UiButton
            size="sm"
            v-if="registry.mode !== 'proxy'"
            type="button"
            :variant="originFilter === 'hosted' ? 'default' : 'outline'"
            @click="setOrigin('hosted')"
          >
            Hosted
          </UiButton>
          <UiButton
            size="sm"
            v-if="registry.mode !== 'hosted'"
            type="button"
            :variant="originFilter === 'cached' ? 'default' : 'outline'"
            @click="setOrigin('cached')"
          >
            Cached Upstream
          </UiButton>
        </div>

        <p class="text-xs text-muted-foreground">
          Showing {{ packages.length }} of {{ total }} packages in
          <span class="font-mono">/r/{{ registry.slug }}</span>
        </p>
      </div>

      <SharedErrorBanner :message="errorMsg" class="mb-6" />

      <div v-if="loading" class="space-y-3">
        <UiSkeleton v-for="n in 4" :key="n" class="h-28 rounded-lg" />
      </div>

      <SharedEmptyState
        v-else-if="packages.length === 0"
        title="No Pub packages indexed yet"
        description="Publish a package with `dart pub publish` or run `dart pub get` with PUB_HOSTED_URL pointed to this registry to populate cached packages."
      />

      <div v-else class="space-y-3">
        <NuxtLink
          v-for="pkg in packages"
          :key="pkg.id"
          :to="`/explore/${registry.slug}/packages/${encodePathSegments(pkg.name)}`"
          class="group block rounded-lg border bg-card p-5 hover:border-border hover:shadow-md transition-all"
        >
          <div class="flex flex-col sm:flex-row sm:items-start justify-between gap-3">
            <div class="space-y-1.5 min-w-0">
              <div class="flex flex-wrap items-center gap-2">
                <h2 class="text-lg font-semibold text-foreground group-hover:underline">
                  {{ pkg.name }}
                </h2>
                <UiBadge variant="secondary" v-if="pkg.latest_version" class="font-mono">
                  {{ pkg.latest_version }}
                </UiBadge>
                <UiBadge :variant="pkg.origin === 'hosted' ? 'secondary' : 'secondary'">
                  {{ pkg.origin === 'hosted' ? 'Hosted' : 'Cached' }}
                </UiBadge>
                <UiBadge v-if="pkg.is_discontinued" variant="outline">Discontinued</UiBadge>
              </div>
              <p class="text-sm text-muted-foreground line-clamp-2">
                {{ pkg.description || 'No package description provided in pubspec.yaml.' }}
              </p>
              <div class="flex flex-wrap items-center gap-4 pt-1 text-xs text-muted-foreground">
                <span class="inline-flex items-center gap-1">
                  <Layers class="h-3.5 w-3.5" />
                  {{ pkg.version_count }}
                  {{ pkg.version_count === 1 ? 'version' : 'versions' }}
                </span>
                <span class="inline-flex items-center gap-1">
                  <Download class="h-3.5 w-3.5" />
                  {{ pkg.downloads }} downloads
                </span>
                <span class="inline-flex items-center gap-1">
                  <Clock class="h-3.5 w-3.5" />
                  Updated {{ formatRelative(pkg.updated_at) }}
                </span>
              </div>
            </div>

            <div
              class="flex items-center gap-1 text-xs font-medium text-foreground shrink-0 self-end sm:self-center"
            >
              <span>Inspect</span>
              <ArrowRight class="h-3.5 w-3.5 transition-transform group-hover:translate-x-0.5" />
            </div>
          </div>
        </NuxtLink>
      </div>

      <SharedPaginationBar
        :page="page"
        :limit="limit"
        :total="total"
        @change="
          (p) => {
            page = p
            loadPackages()
          }
        "
      />
    </section>
  </div>
</template>
