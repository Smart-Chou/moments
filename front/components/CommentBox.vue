<template>
  <div
    v-if="shouldShow"
    :class="containerClass"
  >
    <!-- 编辑态提示行：移动端与 PC 共用 -->
    <div v-if="editing" class="flex items-center justify-between px-1 pb-2">
      <div class="flex items-center gap-1.5 text-xs text-[#576b95]">
        <UIcon name="i-weui-pencil-outlined" class="w-3.5 h-3.5" />
        <span>正在编辑评论</span>
      </div>
      <button class="text-xs text-gray-400 hover:text-gray-600 dark:hover:text-gray-300 transition-colors" @click="cancelEdit">取消</button>
    </div>

    <!-- 移动端单行 -->
    <div 
      class="md:hidden border border-gray-200 dark:border-neutral-700 rounded-xl p-2 flex items-end gap-2 transition-colors duration-200 focus-within:border-[#07C160]/80 dark:focus-within:border-[#07C160]/60"
    >
      <div class="flex-1 min-w-0 self-stretch flex items-center">
        <UTextarea 
          ref="textareaRefMobile"
          :rows="1" 
          :maxrows="4"
          autoresize
          variant="none"
          :autofocus="!isDetailPage"
          :placeholder="editing ? '编辑评论' : (replyTo ? `回复 ${replyTo}` : '评论')"
          v-model="state.content"
          class="w-full text-sm"
          :ui="textareaUiMobile"
          @keydown.enter="isDetailPage ? ($event.preventDefault(), comment()) : undefined"
        />
      </div>
      <div class="flex items-center gap-2 flex-shrink-0 pb-0.5">
        <UPopover v-if="!global.userinfo.token" :popper="{ placement: 'top', strategy: 'fixed' }" mode="click" class="flex items-center">
          <template #default="{ open }">
            <UIcon 
              class="text-gray-400 dark:text-gray-300 w-7 h-7 cursor-pointer hover:text-[#07C160] dark:hover:text-[#07C160] transition-colors block" 
              :name="open ? 'i-weui-keyboard-outlined' : 'i-weui-contacts-filled'"
            />
          </template>
          <template #panel="{ close }">
            <div class="w-64 p-3 flex flex-col gap-2">
              <div class="flex items-center justify-between">
                <div class="text-xs text-gray-500 dark:text-neutral-400">访客信息</div>
                <div
                  v-if="state.username || state.website || state.email"
                  class="flex items-center justify-center p-1 rounded-full cursor-pointer hover:bg-[#07C160]/10 dark:hover:bg-[#07C160]/20 transition-colors"
                  title="完成"
                  @click="completeGuestInfo(close)"
                >
                  <UIcon 
                    name="i-weui-done-filled" 
                    class="w-4 h-4 text-gray-400 dark:text-gray-500 hover:text-[#07C160] dark:hover:text-[#07C160] transition-colors"
                  />
                </div>
              </div>
              <UInput placeholder="姓名" v-model="state.username" size="sm"/>
              <UInput placeholder="网站" v-model="state.website" size="sm"/>
              <UInput placeholder="邮箱" v-model="state.email" size="sm"/>
            </div>
          </template>
        </UPopover>

        <UIcon 
          class="text-gray-400 dark:text-gray-300 w-7 h-7 cursor-pointer select-none hover:text-[#07C160] dark:hover:text-[#07C160] transition-colors block" 
          :name="emojiShow ? 'i-weui-keyboard-outlined' : 'i-weui-sticker-outlined'"
          @click="toggleEmoji"
        />
        <button
          class="text-xs font-medium rounded-lg px-3 py-1.5 transition-colors"
          :class="state.content.trim()
            ? 'bg-[#07C160] hover:bg-[#06AD56] text-white cursor-pointer'
            : 'bg-gray-200 dark:bg-neutral-700 text-gray-400 dark:text-neutral-500 cursor-not-allowed'"
          :disabled="!state.content.trim()"
          @click="comment"
        >
          {{ editing ? '保存' : '发送' }}
        </button>
      </div>
    </div>

    <!-- PC 端多行 -->
    <div 
      class="hidden md:flex border border-gray-200 dark:border-neutral-700 rounded-xl p-3 flex-col gap-2 transition-colors duration-200 focus-within:border-[#07C160]/80 dark:focus-within:border-[#07C160]/60"
    >
      <div class="flex-1">
        <UTextarea 
          ref="textareaRef"
          :rows="2" 
          :maxrows="6"
          autoresize
          variant="none"
          :autofocus="!isDetailPage"
          :placeholder="editing ? '编辑评论' : (replyTo ? `回复 ${replyTo}` : '评论')"
          v-model="state.content"
          class="w-full text-sm"
          :ui="textareaUi"
          @keydown.enter="isDetailPage ? ($event.preventDefault(), comment()) : undefined"
        />
      </div>
      
      <div class="flex items-center justify-between mt-1">
        <div class="flex items-center gap-4 pl-1">
          <UPopover v-if="!global.userinfo.token" :popper="{ placement: 'top-start', strategy: 'fixed' }" mode="click" class="flex items-center">
            <template #default="{ open }">
              <UIcon 
                class="text-gray-400 dark:text-gray-300 w-7 h-7 cursor-pointer hover:text-[#07C160] dark:hover:text-[#07C160] transition-colors block" 
                :name="open ? 'i-weui-keyboard-outlined' : 'i-weui-contacts-filled'"
              />
            </template>
            <template #panel="{ close }">
              <div class="w-64 p-3 flex flex-col gap-2">
                <div class="flex items-center justify-between">
                  <div class="text-xs text-gray-500 dark:text-neutral-400">访客信息</div>
                  <div
                    v-if="state.username || state.website || state.email"
                    class="flex items-center justify-center p-1 rounded-full cursor-pointer hover:bg-[#07C160]/10 dark:hover:bg-[#07C160]/20 transition-colors"
                    title="完成"
                    @click="completeGuestInfo(close)"
                  >
                    <UIcon 
                      name="i-weui-done-filled" 
                      class="w-4 h-4 text-gray-400 dark:text-gray-500 hover:text-[#07C160] dark:hover:text-[#07C160] transition-colors"
                    />
                  </div>
                </div>
                <UInput placeholder="姓名" v-model="state.username" size="sm"/>
                <UInput placeholder="网站" v-model="state.website" size="sm"/>
                <UInput placeholder="邮箱" v-model="state.email" size="sm"/>
              </div>
            </template>
          </UPopover>

          <UIcon 
            class="text-gray-400 dark:text-gray-300 w-7 h-7 cursor-pointer select-none hover:text-[#07C160] dark:hover:text-[#07C160] transition-colors block" 
            :name="emojiShow ? 'i-weui-keyboard-outlined' : 'i-weui-sticker-outlined'"
            @click="toggleEmoji"
          />
        </div>
        <button
          class="text-sm font-medium rounded-lg px-5 py-2 transition-colors"
          :class="state.content.trim()
            ? 'bg-[#07C160] hover:bg-[#06AD56] text-white cursor-pointer'
            : 'bg-gray-200 dark:bg-neutral-700 text-gray-400 dark:text-neutral-500 cursor-not-allowed'"
          :disabled="!state.content.trim()"
          @click="comment"
        >
          {{ editing ? '保存' : '发送' }}
        </button>
      </div>
    </div>
    
    <div v-if="emojiShow" class="mt-2 pt-2 border-t border-gray-100 dark:border-neutral-700">
      <Emoji @selected="emojiSelected"/>
    </div>
  </div>
</template>

<script setup lang="ts">
import { toast } from "vue-sonner"
import { memoChangedEvent, messageChangedEvent } from "~/event"
import Emoji from "~/components/Emoji.vue"
import { useGlobalState } from "~/store"
import { useStorage } from '@vueuse/core'
import type { SysConfigVO } from "~/types"
import { getGuestId } from "~/utils"

const props = defineProps<{
  commentId: number
  memoId?: number
  pageId?: number
  memoUserId?: number
  replyTo?: string
  replyEmail?: string
  isDetailPage?: boolean
  focusMode?: boolean
}>()

const emit = defineEmits<{
  (e: 'commented'): void
}>()

const targetId = computed(() => props.pageId || props.memoId || 0)
const pid = computed(() => `${targetId.value}#${props.commentId}`)
const global = useGlobalState()
const localCommentUserinfo = useStorage('localCommentUserinfo', {
  username: "",
  website: "",
  email: "",
})

const emojiShow = ref(false)
const currentCommentBox = useState('currentCommentBox')
const sysConfig = useState<SysConfigVO>('sysConfig')
const textareaRef = ref()
const textareaRefMobile = ref()

const isDetailPage = computed(() => props.isDetailPage)

const shouldShow = computed(() => {
  if (isDetailPage.value) return true
  return currentCommentBox.value === pid.value
})

const containerClass = computed(() => {
  if (isDetailPage.value) {
    return [
      'bg-white dark:bg-neutral-800 px-4 py-3 z-40',
      'max-md:sticky max-md:bottom-0 max-md:left-0 max-md:right-0 max-md:w-full',
      'md:fixed md:bottom-0',
      props.focusMode
        ? 'md:left-m-content-half-focus md:w-content-focus'
        : 'md:left-m-content-half md:w-content'
    ]
  }
  return [
    'flex flex-col mt-1 bg-white dark:bg-neutral-900',
    'fixed inset-x-0 bottom-0 z-50',
    'md:static md:mx-0',
    props.replyTo ? 'p-3' : 'p-3 md:mx-3'
  ]
})

const textareaUi = computed(() => {
  return {
    base: 'px-2 py-1 bg-transparent text-neutral-900 dark:text-neutral-200 placeholder:text-neutral-400 dark:placeholder:text-neutral-600 ring-0 border-0 focus:ring-0 focus:border-0 focus:ring-offset-0 focus-visible:ring-0 focus-visible:outline-none',
    rounded: 'rounded-none',
    wrapper: 'relative',
    placeholder: 'placeholder:text-neutral-400 dark:placeholder:text-neutral-600',
    background: 'bg-transparent',
    ring: 'ring-0 focus:ring-0',
    border: 'border-0 focus:border-0',
    padding: {
      sm: 'px-0 py-0'
    }
  }
})

const textareaUiMobile = computed(() => {
  return {
    base: 'px-2 py-0.5 bg-transparent text-neutral-900 dark:text-neutral-200 placeholder:text-neutral-400 dark:placeholder:text-neutral-600 ring-0 border-0 focus:ring-0 focus:border-0 focus:ring-offset-0 focus-visible:ring-0 focus-visible:outline-none',
    rounded: 'rounded-none',
    wrapper: 'relative',
    placeholder: 'placeholder:text-neutral-400 dark:placeholder:text-neutral-600',
    background: 'bg-transparent',
    ring: 'ring-0 focus:ring-0',
    border: 'border-0 focus:border-0',
    padding: {
      sm: 'px-0 py-0'
    }
  }
})

const state = reactive({
  content: "",
  memoId: props.memoId || 0,
  pageId: props.pageId || 0,
  replyTo: props.replyTo || '',
  replyEmail: props.replyEmail || '',
  username: localCommentUserinfo.value.username,
  website: localCommentUserinfo.value.website,
  email: localCommentUserinfo.value.email,
})

// 编辑模式：复用本输入框修改已有评论（独立页面留言流场景），与回复互斥
const editing = ref<{ id: number } | null>(null)

const startEdit = (comment: { id: number; content: string }) => {
  editing.value = { id: comment.id }
  state.content = comment.content
  state.replyTo = ''
  state.replyEmail = ''
  emojiShow.value = false
}

const cancelEdit = () => {
  editing.value = null
  state.content = ''
}

watch(() => props.replyTo, (newVal) => {
  state.replyTo = newVal || ''
  // 开始回复时退出编辑态
  if (newVal && editing.value) {
    editing.value = null
    state.content = ''
  }
})

watch(() => props.replyEmail, (newVal) => {
  state.replyEmail = newVal || ''
})

watch(localCommentUserinfo, (newVal) => {
  if (!global.value.userinfo.token) {
    state.username = newVal.username
    state.website = newVal.website
    state.email = newVal.email
  }
}, { deep: true })

const focusInput = () => {
  const mobileEl = textareaRefMobile.value?.$el?.querySelector('textarea')
  const pcEl = textareaRef.value?.$el?.querySelector('textarea')
  if (mobileEl?.offsetParent !== null) {
    mobileEl.focus()
  } else if (pcEl?.offsetParent !== null) {
    pcEl.focus()
  } else {
    (mobileEl || pcEl)?.focus()
  }
}

const comment = async () => {
  if (!state.content.trim()) {
    toast.warning("发送失败，内容不能为空")
    return
  }

  // 编辑已有评论不需要人机验证，直接提交
  if (editing.value) {
    await doUpdateComment()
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

const doUpdateComment = async () => {
  if (!editing.value) return
  if (state.content.length > sysConfig.value.maxCommentLength) {
    toast.error("评论字数超过限制长度:" + sysConfig.value.maxCommentLength)
    return
  }
  try {
    await useMyFetch('/comment/update', { id: editing.value.id, content: state.content })
    toast.success("评论已更新")
    editing.value = null
    state.content = ''
    emojiShow.value = false
    emit('commented')
  } catch {
    toast.error("编辑失败")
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

  if (props.pageId) {
    emit('commented')
  } else if (props.memoId) {
    memoChangedEvent.emit(props.memoId)
    if (global.value.userinfo.id !== props.memoUserId) {
      messageChangedEvent.emit(1)
    }
    emit('commented')
  }
}

const toggleEmoji = () => {
  emojiShow.value = !emojiShow.value
}

const completeGuestInfo = (close: () => void) => {
  localCommentUserinfo.value = {
    username: state.username,
    website: state.website,
    email: state.email,
  }
  close()
}

const emojiSelected = (emoji: string) => {
  state.content = state.content + emoji
}

defineExpose({
  focusInput,
  startEdit,
  cancelEdit,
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
