<script setup lang="ts">
const open = ref(false)
const text = ref('')
const input = ref<{ $el: HTMLTextAreaElement } | null>(null)

function showFallback(event: Event) {
  text.value = (event as CustomEvent<{ text: string }>).detail.text
  open.value = true
}

function selectText(event: Event) {
  event.preventDefault()
  input.value?.$el.select()
}

watch(open, (value) => {
  if (!value) text.value = ''
})
onMounted(() => window.addEventListener('depyard:copy-failed', showFallback))
onBeforeUnmount(() => window.removeEventListener('depyard:copy-failed', showFallback))
</script>

<template>
  <UiDialog v-model:open="open">
    <UiDialogContent @open-auto-focus="selectText">
      <UiDialogHeader>
        <UiDialogTitle>Copy manually</UiDialogTitle>
        <UiDialogDescription>
          Your browser blocked clipboard access. Copy the selected text with Ctrl+C or Command+C, or
          use your device's Copy action.
        </UiDialogDescription>
      </UiDialogHeader>
      <UiTextarea ref="input" :model-value="text" aria-label="Text to copy" readonly />
      <UiDialogFooter>
        <UiButton @click="open = false">Done</UiButton>
      </UiDialogFooter>
    </UiDialogContent>
  </UiDialog>
</template>
