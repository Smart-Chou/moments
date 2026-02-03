<template>
  <div class="overflow-y-auto scrollbar h-[190px]">
    <div class="grid grid-cols-[repeat(auto-fill,minmax(36px,1fr))] gap-2 p-3">
      <div 
        v-for="emoji in allEmojis" 
        :key="emoji.code"
        class="flex flex-col items-center justify-center rounded cursor-pointer transition-colors duration-200 hover:bg-gray-100 dark:hover:bg-gray-700 p-1"
        @click="selectEmoji(emoji.code)"
        :title="emoji.name"
      >
        <img 
          :src="emoji.path" 
          :alt="emoji.name"
          class="w-7 h-7 object-contain"
        />
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { getAllEmojis } from '~/utils/emoji'

const emit = defineEmits(['selected', 'close'])
const allEmojis = getAllEmojis()

const selectEmoji = (emojiCode: string) => {
  emit('selected', emojiCode)
  emit('close')
}
</script>

<style scoped>
/* 自定义滚动条样式 */
.scrollbar::-webkit-scrollbar {
  width: 6px;
}

.scrollbar::-webkit-scrollbar-track {
  background: transparent;
}

.scrollbar::-webkit-scrollbar-thumb {
  background-color: rgba(156, 163, 175, 0.5);
  border-radius: 3px;
  padding: 2px;
}

.scrollbar::-webkit-scrollbar-thumb:hover {
  background-color: rgba(156, 163, 175, 0.8);
}

/* 暗色模式下的滚动条样式 */
.dark .scrollbar::-webkit-scrollbar-thumb {
  background-color: rgba(75, 85, 99, 0.5);
}

.dark .scrollbar::-webkit-scrollbar-thumb:hover {
  background-color: rgba(75, 85, 99, 0.8);
}
</style>
