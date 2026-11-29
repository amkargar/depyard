<script setup lang="ts">
import { Shield, Compass, UserCircle } from '@lucide/vue'

const { user, isAdmin, refresh } = useAuth()
onMounted(() => refresh())
</script>

<template>
  <div class="min-h-screen flex flex-col bg-background">
    <header
      class="sticky top-0 z-30 border-b bg-background/95 backdrop-blur supports-[backdrop-filter]:bg-background/80"
    >
      <div class="mx-auto max-w-6xl px-4 sm:px-6 h-14 flex items-center justify-between gap-4">
        <div class="flex items-center gap-6">
          <NuxtLink
            to="/"
            class="flex items-center gap-2.5 font-semibold tracking-tight text-foreground"
          >
            <img
              src="/logo.png"
              alt=""
              width="36"
              height="36"
              class="h-9 w-9 shrink-0 object-contain"
            />
            <span>Depyard</span>
          </NuxtLink>

          <nav class="hidden sm:flex items-center gap-1">
            <UiButton as-child variant="outline">
              <NuxtLink to="/">
                <Compass class="h-3.5 w-3.5" />
                Registries
              </NuxtLink>
            </UiButton>
          </nav>
        </div>

        <div class="flex items-center gap-2">
          <template v-if="user">
            <UiButton as-child variant="outline">
              <NuxtLink to="/dashboard" aria-label="My Account">
                <UserCircle class="h-3.5 w-3.5 text-primary" />
                <span class="hidden sm:inline">My Account</span>
              </NuxtLink>
            </UiButton>
            <UiButton as-child variant="outline" v-if="isAdmin">
              <NuxtLink to="/admin" aria-label="Admin Console">
                <Shield class="h-3.5 w-3.5 text-primary" />
                <span class="hidden sm:inline">Admin Console</span>
              </NuxtLink>
            </UiButton>
          </template>
          <UiButton as-child variant="outline" v-else>
            <NuxtLink to="/login">
              <Shield class="h-3.5 w-3.5 text-primary" />
              Sign In
            </NuxtLink>
          </UiButton>
        </div>
      </div>
    </header>

    <main class="flex-1">
      <slot />
    </main>

    <footer class="border-t bg-card/50 py-6 text-xs text-muted-foreground">
      <div
        class="mx-auto max-w-6xl px-4 sm:px-6 flex flex-col sm:flex-row items-center justify-between gap-2"
      >
        <span>Depyard — Self-hosted Multi-Format Package &amp; Artifact Registry Platform</span>
        <span class="font-mono text-[11px]">Multi-registry routing: /r/&lt;slug&gt;</span>
      </div>
    </footer>
  </div>
</template>
