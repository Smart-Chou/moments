<template>
  <div class="mt-2">
    <div class="border border-gray-200 dark:border-neutral-700 rounded-xl p-3 flex flex-col gap-2 transition-colors duration-200 focus-within:border-[#07C160]/80 dark:focus-within:border-[#07C160]/60">
      <UTextarea
        ref="textareaRef"
        v-model="content"
        :rows="3"
        :maxrows="6"
        autoresize
        variant="none"
        :maxlength="maxlength"
        placeholder="输入评论内容..."
        class="w-full text-sm"
        :ui="textareaUi"
        autofocus
      />
      <div class="flex items-center justify-between">
        <UIcon
          class="text-gray-400 dark:text-gray-300 w-7 h-7 cursor-pointer select-none hover:text-[#07C160] dark:hover:text-[#07C160] transition-colors block"
          :name="emojiShow ? 'weui-keyboard-outlined' : 'weui-sticker-outlined'"
          @click="toggleEmoji"
        />
        <div class="flex items-center gap-2">
          <UButton size="xs" color="gray" variant="ghost" @click="emit('cancel')">取消</UButton>
          <button
            class="text-xs font-medium rounded-lg px-3 py-1.5 transition-colors inline-flex items-center gap-1"
            :class="content.trim() && !saving
              ? 'bg-[#07C160] hover:bg-[#06AD56] text-white cursor-pointer'
              : 'bg-gray-200 dark:bg-neutral-700 text-gray-400 dark:text-neutral-500 cursor-not-allowed'"
            :disabled="!content.trim() || saving"
            @click="emit('save')"
          >
            <UIcon v-if="saving" name="i-carbon-circle-dash" class="w-3.5 h-3.5 animate-spin" />
            保存
          </button>
        </div>
      </div>
    </div>
    <div v-if="emojiShow" class="mt-2 pt-2 border-t border-gray-100 dark:border-neutral-700">
      <Emoji @selected="onEmojiSelected"/>
    </div>
  </div>
</template>

<script setup lang="ts">
import Emoji from '~/components/Emoji.vue'

withDefaults(defineProps<{
  saving?: boolean
  maxlength?: number
}>(), {
  saving: false,
  maxlength: 2000
})

const content = defineModel<string>('content', { required: true })

const emit = defineEmits<{
  save: []
  cancel: []
}>()

const textareaRef = ref<any>(null)
const emojiShow = ref(false)

const textareaUi = computed(() => ({
  base: 'px-2 py-1 bg-transparent text-neutral-900 dark:text-neutral-200 placeholder:text-neutral-400 dark:placeholder:text-neutral-600 ring-0 border-0 focus:ring-0 focus:border-0 focus:ring-offset-0 focus-visible:ring-0 focus-visible:outline-none',
  rounded: 'rounded-none',
  wrapper: 'relative',
  placeholder: 'placeholder:text-neutral-400 dark:placeholder:text-neutral-600',
  background: 'bg-transparent',
  ring: 'ring-0 focus:ring-0',
  border: 'border-0 focus:border-0',
  padding: { sm: 'px-0 py-0' }
}))

const toggleEmoji = () => {
  emojiShow.value = !emojiShow.value
}

const onEmojiSelected = (emoji: string) => {
  content.value = content.value + emoji
}

onMounted(async () => {
  await nextTick()
  textareaRef.value?.textarea?.focus()
})
</script>
