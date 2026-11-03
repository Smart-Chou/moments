<template>
  <div class="border-t border-gray-100 dark:border-gray-800 pt-8">
    <h3 class="text-[15px] font-bold text-gray-900 dark:text-white mb-4">留言 {{ total }}</h3>
    <div v-if="comments.length === 0" class="text-center py-8 text-gray-400 dark:text-gray-500 text-sm">
      暂无评论，来说两句吧~
    </div>
    <div v-else class="space-y-4">
      <div v-for="comment in comments" :key="comment.id" class="flex gap-2.5 items-start">
        <div class="flex-shrink-0 w-8">
          <img v-if="comment.avatarUrl" :src="comment.avatarUrl" class="w-8 h-8 rounded object-cover" />
          <div v-else-if="comment.username && comment.username !== '游客'" class="w-8 h-8 rounded flex items-center justify-center text-xs font-medium text-white" :style="{ backgroundColor: getAvatarColor(comment.username) }">{{ comment.username.charAt(0).toUpperCase() }}</div>
          <div v-else class="w-8 h-8 rounded bg-gray-200 dark:bg-neutral-600 flex items-center justify-center"><UIcon name="i-weui-me-outlined" class="w-4 h-4 text-gray-400" /></div>
        </div>
        <div class="flex-1 min-w-0">
          <div class="flex items-start justify-between gap-2">
            <div class="flex items-start gap-1.5 text-[13px] min-w-0 flex-wrap">
              <NuxtLink v-if="comment.author" :to="`/user/${comment.author}`" class="text-[#576b95] font-bold hover:underline truncate">{{ comment.username }}</NuxtLink>
              <a v-else-if="comment.website" :href="formatWebsite(comment.website)" target="_blank" class="text-[#576b95] font-bold hover:underline truncate">{{ comment.username }}</a>
              <span v-else class="text-[#576b95] font-bold truncate">{{ comment.username }}</span>
              <span class="text-gray-400 dark:text-gray-500 flex-shrink-0">{{ $dayjs(comment.createdAt).fromNow() }}</span>
            </div>
            <div class="flex items-start gap-0.5 flex-shrink-0">
              <UPopover v-if="hasCommentActions(comment)" :popper="{ placement: 'bottom-end' }" mode="click">
                <button class="text-gray-400 hover:text-gray-600 dark:hover:text-gray-300 transition-colors" title="更多">
                  <UIcon name="i-weui-more-filled" class="w-4 h-4" />
                </button>
                <template #panel="{ close }">
                  <div class="w-32 py-1">
                    <button v-if="canEditComment(comment)" @click="emit('edit', comment); close()" class="w-full flex items-center gap-2 px-3 py-2 text-sm text-gray-700 dark:text-gray-200 hover:bg-gray-50 dark:hover:bg-neutral-700 transition-colors">
                      <UIcon name="i-weui-pencil-outlined" class="w-4 h-4" />
                      <span>编辑</span>
                    </button>
                    <button v-if="canDeleteComment(comment)" @click="emit('remove', comment.id); close()" class="w-full flex items-center gap-2 px-3 py-2 text-sm text-red-500 hover:bg-gray-50 dark:hover:bg-neutral-700 transition-colors">
                      <UIcon name="i-weui-delete-outlined" class="w-4 h-4" />
                      <span>删除</span>
                    </button>
                  </div>
                </template>
              </UPopover>
            </div>
          </div>
          <div
            class="text-[15px] text-gray-900 dark:text-gray-100 leading-snug break-all comment-content border-b border-gray-100 dark:border-gray-600 pb-1"
            :class="{ 'cursor-pointer': !isSelfComment(comment) }"
            @click="handleReply(comment)"
          >
            <template v-if="comment.replyTo">
              <span class="text-gray-500 dark:text-gray-400">回复 </span><span class="text-[#576b95]">{{ comment.replyTo }}</span><span class="text-gray-500 dark:text-gray-400">: </span>
            </template>
            <span v-html="renderMarkdownInline(comment.content)" />
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import type { CommentVO } from '~/types'
import { useGlobalState } from '~/store'

// 通用模板（key=default）
defineProps<{
  comments: CommentVO[]
  total: number
}>()

const emit = defineEmits<{
  edit: [comment: CommentVO]
  reply: [comment: CommentVO]
  remove: [id: number]
}>()

const global = useGlobalState()

const canEditComment = (comment: CommentVO) => {
  if (!global.value.userinfo.id || !comment.author) return false
  return global.value.userinfo.id === Number(comment.author) || global.value.userinfo.id === 1
}

const canDeleteComment = (_comment: CommentVO) => {
  return global.value.userinfo.id === 1
}

const hasCommentActions = (comment: CommentVO) => {
  return canEditComment(comment) || canDeleteComment(comment)
}

const isSelfComment = (comment: CommentVO) => {
  return global.value.userinfo.id && global.value.userinfo.id === Number(comment.author)
}

const handleReply = (comment: CommentVO) => {
  if (!isSelfComment(comment)) {
    emit('reply', comment)
  }
}
</script>

<style scoped>
.comment-content :deep(p) { margin-bottom: 0; display: inline; }
</style>
