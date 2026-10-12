<template>
  <div class="space-y-4">
    <div v-if="comments.length === 0" class="text-center py-8">
      <UIcon name="i-carbon-chat" class="w-7 h-7 mx-auto mb-2 text-gray-300 dark:text-gray-600" />
      <p class="text-sm text-gray-400 dark:text-gray-500">还没有留言，来抢个沙发吧~</p>
    </div>

    <div v-else class="space-y-4">
      <template v-for="item in timelineItems" :key="item.comment.id">
        <!-- 时间分隔：居中灰胶囊，同一天只显示一次 -->
        <div v-if="item.timeLabel" class="flex justify-center">
          <span class="text-xs text-gray-400 dark:text-gray-500 bg-gray-100 dark:bg-white/10 rounded-lg px-2.5 py-1">{{ item.timeLabel }}</span>
        </div>

        <div class="flex gap-2.5 items-start" :class="isOwner(item.comment) ? 'flex-row-reverse' : ''">
          <!-- 头像即入口：点击弹出编辑/删除菜单，菜单相对头像 absolute 定位（站长向左弹、访客向右弹），无权限时点击无菜单 -->
          <div class="flex-shrink-0 w-9 relative">
            <button class="block cursor-pointer" title="更多" @click.stop="toggleMenu(item.comment)">
              <img v-if="item.comment.avatarUrl" :src="item.comment.avatarUrl" class="w-9 h-9 rounded-lg object-cover" />
              <div v-else-if="item.comment.username && item.comment.username !== '游客'" class="w-9 h-9 rounded-lg flex items-center justify-center text-xs font-medium text-white" :style="{ backgroundColor: getAvatarColor(item.comment.username) }">{{ item.comment.username.charAt(0).toUpperCase() }}</div>
              <div v-else class="w-9 h-9 rounded-lg bg-gray-200 dark:bg-neutral-600 flex items-center justify-center"><UIcon name="i-weui-me-outlined" class="w-4 h-4 text-gray-400" /></div>
            </button>
            <div
              v-if="openMenuId === item.comment.id && hasCommentActions(item.comment)"
              class="absolute top-full mt-1.5 w-32 py-1 bg-white dark:bg-neutral-800 rounded-lg shadow-lg border border-black/5 dark:border-white/10 z-20"
              :class="isOwner(item.comment) ? 'right-0' : 'left-0'"
            >
              <button v-if="canEditComment(item.comment)" @click="emit('edit', item.comment); closeMenu()" class="w-full flex items-center gap-2 px-3 py-2 text-sm text-gray-700 dark:text-gray-200 hover:bg-gray-50 dark:hover:bg-neutral-700 transition-colors">
                <UIcon name="i-weui-pencil-outlined" class="w-4 h-4" />
                <span>编辑</span>
              </button>
              <button v-if="canDeleteComment(item.comment)" @click="emit('remove', item.comment.id); closeMenu()" class="w-full flex items-center gap-2 px-3 py-2 text-sm text-red-500 hover:bg-gray-50 dark:hover:bg-neutral-700 transition-colors">
                <UIcon name="i-weui-delete-outlined" class="w-4 h-4" />
                <span>删除</span>
              </button>
            </div>
          </div>

          <div class="min-w-0 max-w-[85%] md:max-w-[75%]">
            <!-- 昵称：气泡外上方，站长右对齐、访客左对齐 -->
            <div class="mb-1 flex" :class="isOwner(item.comment) ? 'justify-end' : 'justify-start'">
              <NuxtLink v-if="item.comment.author" :to="`/user/${item.comment.author}`" class="text-xs hover:underline truncate text-[#576b95]">{{ item.comment.username }}</NuxtLink>
              <a v-else-if="item.comment.website" :href="formatWebsite(item.comment.website)" target="_blank" class="text-xs hover:underline truncate text-[#576b95]">{{ item.comment.username }}</a>
              <span v-else class="text-xs truncate text-gray-400 dark:text-gray-500">{{ item.comment.username }}</span>
            </div>

            <!-- 留言气泡：站长绿、访客灰，三小角一大角（大角朝向内容区下侧，镜像对称） -->
            <div
              class="px-4 py-2.5"
              :class="isOwner(item.comment)
                ? 'owner-bubble bg-[#07C160] rounded-tl-md rounded-tr-md rounded-bl-md rounded-br-2xl shadow-sm shadow-[#07C160]/20'
                : 'bg-gray-100 dark:bg-white/10 rounded-tl-md rounded-tr-md rounded-br-md rounded-2xl'"
            >
              <div
                class="text-[15px] leading-snug break-all comment-content text-gray-900 dark:text-gray-100"
                :class="{ 'cursor-pointer': !isSelfComment(item.comment) }"
                @click="handleReply(item.comment)"
              >
                <template v-if="item.comment.replyTo">
                  <span :class="isOwner(item.comment) ? 'text-white/70' : 'text-gray-500 dark:text-gray-400'">回复 </span><span :class="isOwner(item.comment) ? 'text-white font-medium' : 'text-[#576b95]'">{{ item.comment.replyTo }}</span><span :class="isOwner(item.comment) ? 'text-white/70' : 'text-gray-500 dark:text-gray-400'">: </span>
                </template>
                <span v-html="renderMarkdownInline(item.comment.content)" />
              </div>
            </div>
          </div>
        </div>
      </template>
    </div>
  </div>
</template>

<script setup lang="ts">
import dayjs from 'dayjs'
import type { CommentVO } from '~/types'
import { useGlobalState } from '~/store'

// 留言板模板（key=guestbook）
const props = defineProps<{
  comments: CommentVO[]
  total: number
}>()

const emit = defineEmits<{
  edit: [comment: CommentVO]
  reply: [comment: CommentVO]
  remove: [id: number]
}>()

const global = useGlobalState()

// 站长（管理员 id=1）留言靠右绿色气泡，访客靠左灰色气泡
const isOwner = (comment: CommentVO) => {
  return Number(comment.author) === 1
}

// 时间分隔：跨天显示居中时间标签（当年「M月D日 HH:mm」，往年「YYYY年M月D日 HH:mm」），同一天只显示一次
const formatDayLabel = (d: ReturnType<typeof dayjs>) => {
  if (d.isSame(dayjs(), 'year')) {
    return d.format('M月D日 HH:mm')
  }
  return d.format('YYYY年M月D日 HH:mm')
}

const timelineItems = computed(() => {
  const list: { timeLabel?: string; comment: CommentVO }[] = []
  let prev: CommentVO | null = null
  for (const comment of props.comments) {
    const cur = dayjs(comment.createdAt)
    const showTime = !prev || !cur.isSame(dayjs(prev.createdAt), 'day')
    list.push({
      timeLabel: showTime ? formatDayLabel(cur) : undefined,
      comment,
    })
    prev = comment
  }
  return list
})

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

// 更多菜单挂在头像上：openMenuId 标记当前展开项，点击页面其他区域自动收起
const openMenuId = ref<number | null>(null)
const closeMenu = () => { openMenuId.value = null }
const toggleMenu = (comment: CommentVO) => {
  if (!hasCommentActions(comment)) return
  openMenuId.value = openMenuId.value === comment.id ? null : comment.id
}
const onDocClick = () => closeMenu()
onMounted(() => document.addEventListener('click', onDocClick))
onUnmounted(() => document.removeEventListener('click', onDocClick))

const handleReply = (comment: CommentVO) => {
  if (!isSelfComment(comment)) {
    emit('reply', comment)
  }
}
</script>

<style scoped>
.comment-content :deep(p) { margin-bottom: 0; display: inline; }
.comment-content :deep(a) { text-decoration: underline; }
.owner-bubble .comment-content :deep(a) { color: #fff; }
</style>
