<template>
  <div 
    v-if="shouldShow"
    :class="containerClass"
    ref="commentBoxRef"
  >
    <div class="flex items-end gap-2">
      <div class="flex-1" :class="{ 'relative': !isDetailPage }">
        <UTextarea 
          ref="textareaRef"
          :rows="1" 
          :maxrows="4"
          autoresize
          :autofocus="!isDetailPage"
          :placeholder="replyTo ? `回复 ${replyTo}` : '评论'" 
          v-model="state.content"
          class="w-full text-sm"
          :ui="textareaUi"
          @keydown.enter.prevent="isDetailPage && comment()"
        />
      </div>
      
      <div class="flex items-center gap-2">
        <UIcon 
          v-if="!global.userinfo.token" 
          class="text-gray-500 dark:text-gray-400 w-6 h-6 cursor-pointer" 
          :class="{ 'w-7 h-7': !isDetailPage }"
          :name="userShow ? 'weui-keyboard-outlined' : 'i-ep-user'" 
          @click="toggleUser"
        />
        <UIcon 
          class="text-gray-500 dark:text-gray-400 w-6 h-6 cursor-pointer select-none" 
          :class="{ 'w-7 h-7': !isDetailPage }"
          :name="emojiShow ? 'weui-keyboard-outlined' : 'i-weui-sticker-outlined'" 
          @click="toggleEmoji"
        />
        <UButton 
          class="cursor-pointer text-md" 
          :class="isDetailPage ? 'rounded-full px-4' : 'px-3'"
          :color="state.content.trim() ? 'primary' : 'gray'" 
          :variant="state.content.trim() ? 'solid' : 'ghost'"
          :disabled="!state.content.trim()"
          size="sm"
          @click="comment">
          发送
        </UButton>
      </div>
    </div>
    
    <div v-if="emojiShow" class="mt-2 pt-2 border-t border-gray-100 dark:border-neutral-700">
      <Emoji @selected="emojiSelected"/>
    </div>
    
    <div v-if="userShow && !global.userinfo.token" class="mt-3 grid grid-cols-1 gap-2 md:grid-cols-3">
      <UInput placeholder="姓名" v-model="state.username" size="sm"/>
      <UInput placeholder="网站" v-model="state.website" size="sm"/>
      <UInput placeholder="邮箱" v-model="state.email" size="sm"/>
    </div>
  </div>
</template>

<script setup lang="ts">
import { toast } from "vue-sonner"
import { memoChangedEvent, messageChangedEvent } from "~/event"
import Emoji from "~/components/Emoji.vue"
import { useGlobalState } from "~/store"
import { useStorage, onClickOutside } from '@vueuse/core'
import type { SysConfigVO } from "~/types"
import { getGuestId } from "~/utils"

const props = defineProps<{
  commentId: number
  memoId: number
  memoUserId: number
  replyTo?: string
  replyEmail?: string
  isDetailPage?: boolean
}>()

const emit = defineEmits<{
  (e: 'commented'): void
}>()

const pid = computed(() => `${props.memoId}#${props.commentId}`)
const global = useGlobalState()
const localCommentUserinfo = useStorage('localCommentUserinfo', {
  username: "",
  website: "",
  email: "",
})

const userShow = ref(false)
const emojiShow = ref(false)
const currentCommentBox = useState('currentCommentBox')
const sysConfig = useState<SysConfigVO>('sysConfig')
const commentBoxRef = ref<HTMLElement>()
const textareaRef = ref()

const isDetailPage = computed(() => props.isDetailPage)

const shouldShow = computed(() => {
  if (isDetailPage.value) return true
  return currentCommentBox.value === pid.value
})

const containerClass = computed(() => {
  if (isDetailPage.value) {
    return [
      'fixed bottom-0 left-0 right-0',
      'md:left-1/2 md:-translate-x-1/2 md:w-[567px]',
      'bg-white dark:bg-neutral-800 px-4 py-3 z-40'
    ]
  }
  return [
    'flex flex-col mt-1 rounded',
    'fixed inset-x-0 bottom-0 bg-white dark:bg-gray-800 border-t border-gray-200 dark:border-gray-700 shadow-lg z-50',
    'md:static md:border-0 md:shadow-none',
    props.replyTo ? 'p-3' : 'p-3 md:mx-3'
  ]
})

const textareaUi = computed(() => {
  if (isDetailPage.value) {
    return {
      base: 'transition-all duration-200 px-4 py-2 bg-gray-100 dark:bg-neutral-700 text-gray-800 dark:text-gray-200 placeholder:text-gray-400 dark:placeholder:text-gray-500',
      rounded: 'rounded-full'
    }
  }
  return {
    base: 'transition-all duration-200 px-4 py-2',
    rounded: 'rounded-full',
    placeholder: 'placeholder:text-gray-400',
    background: 'bg-gray-100 dark:bg-gray-700'
  }
})

onClickOutside(commentBoxRef, () => {
  if (!isDetailPage.value && currentCommentBox.value === pid.value) {
    currentCommentBox.value = ''
  }
})

const state = reactive({
  content: "",
  memoId: props.memoId,
  replyTo: props.replyTo || '',
  replyEmail: props.replyEmail || '',
  username: localCommentUserinfo.value.username,
  website: localCommentUserinfo.value.website,
  email: localCommentUserinfo.value.email,
})

watch(() => props.replyTo, (newVal) => {
  state.replyTo = newVal || ''
})

watch(() => props.replyEmail, (newVal) => {
  state.replyEmail = newVal || ''
})

const focusInput = () => {
  textareaRef.value?.$el?.querySelector('textarea')?.focus()
}

const comment = async () => {
  if (!state.content.trim()) {
    toast.warning("发送失败，内容不能为空")
    return
  }

  if (sysConfig.value.enableGoogleRecaptcha) {
    grecaptcha.ready(() => {
      grecaptcha.execute(sysConfig.value.googleSiteKey, { action: 'newComment' }).then(async (token) => {
        await doComment(token)
      })
    })
  } else {
    await doComment()
  }
}

const doComment = async (token?: string) => {
  if (!global.value.userinfo.token) {
    localCommentUserinfo.value = {
      username: state.username,
      website: state.website,
      email: state.email,
    }
  }

  if (state.content.length > sysConfig.value.maxCommentLength) {
    toast.error("评论字数超过限制长度:" + sysConfig.value.maxCommentLength)
    return
  }

  const guestId = await getGuestId()
  if (!guestId) return
  
  await useMyFetch(`/comment/add`, { ...state, token, guestId: guestId })
  toast.success("评论成功!")
  
  if (!isDetailPage.value) {
    currentCommentBox.value = ''
  }
  
  state.content = ''
  emojiShow.value = false
  memoChangedEvent.emit(props.memoId)
  
  if (global.value.userinfo.id !== props.memoUserId) {
    messageChangedEvent.emit(1)
  }
  
  emit('commented')
}

const toggleUser = () => {
  userShow.value = !userShow.value
}

const toggleEmoji = () => {
  emojiShow.value = !emojiShow.value
}

const emojiSelected = (emoji: string) => {
  state.content = state.content + emoji
}

defineExpose({
  focusInput,
  setReplyTo: (name: string, email?: string) => {
    state.replyTo = name
    state.replyEmail = email || ''
  },
  clearReplyTo: () => {
    state.replyTo = ''
    state.replyEmail = ''
  }
})
</script>

<style scoped>

</style>
