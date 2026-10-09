<template>
  <UModal
    :model-value="modelValue"
    :ui="{
      container: 'flex justify-center items-center backdrop-blur-sm',
      width: 'sm:max-w-xs',
      rounded: 'rounded-xl',
      shadow: 'shadow-2xl'
    }"
    @update:model-value="emit('update:modelValue', $event)"
  >
    <div class="bg-white dark:bg-neutral-800 rounded-xl px-6 pt-7 pb-5 text-center">
      <UIcon name="i-heroicons-exclamation-triangle" class="w-9 h-9 mx-auto text-red-500 dark:text-red-400" />
      <h3 class="mt-3 text-base font-medium text-gray-900 dark:text-white">{{ title }}</h3>
      <p v-if="message || $slots.message" class="mt-1 text-[13px] text-gray-500 dark:text-gray-400 leading-relaxed">
        <slot name="message">{{ message }}</slot>
      </p>
      <slot />
      <div class="mt-6 space-y-2.5">
        <UButton block color="red" :loading="loading" class="h-10 rounded-lg" @click="emit('confirm')">
          {{ confirmText }}
        </UButton>
        <UButton
          block
          variant="soft"
          color="gray"
          :disabled="loading"
          class="h-10 rounded-lg bg-gray-100 dark:bg-white/10 hover:bg-gray-200 dark:hover:bg-white/15"
          @click="emit('update:modelValue', false)"
        >
          {{ cancelText }}
        </UButton>
      </div>
    </div>
  </UModal>
</template>

<script setup lang="ts">
withDefaults(defineProps<{
  modelValue: boolean
  title: string
  message?: string
  confirmText?: string
  cancelText?: string
  loading?: boolean
}>(), {
  message: '',
  confirmText: '删除',
  cancelText: '取消',
  loading: false
})

const emit = defineEmits<{
  (e: 'update:modelValue', value: boolean): void
  (e: 'confirm'): void
}>()
</script>
