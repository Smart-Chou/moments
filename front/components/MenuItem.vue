<template>
  <div
    @click="emit('click')"
    class="flex items-center gap-3 px-3 py-3 cursor-pointer transition-all duration-200 select-none"
    :class="[
      active
        ? 'bg-[#07C160]'
        : 'hover:bg-[#DBDBDB] dark:hover:bg-neutral-800'
    ]"
  >
    <UIcon
      :name="icon"
      class="w-5 h-5 flex-shrink-0"
      :class="active ? 'text-white' : iconColor"
    />
    <span
      class="flex-1 text-[16px]"
      :class="active ? 'text-white' : 'text-gray-900 dark:text-gray-100'"
    >
      {{ label }}
    </span>
    <UIcon
      v-if="!active"
      name="i-carbon-chevron-right"
      class="w-4 h-4 text-gray-400 dark:text-gray-500 flex-shrink-0"
    />
  </div>
</template>

<script setup lang="ts">
const props = defineProps<{
  label: string;
  icon: string;
  iconColor?: string;
  active?: boolean;
}>();

const emit = defineEmits<{
  (e: 'click'): void;
}>();
</script>
