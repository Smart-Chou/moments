<template>
  <div class="page-view min-h-screen bg-white dark:bg-neutral-900 flex flex-col">
    <Header
      v-if="userProfile"
      :user="userProfile"
      hide-user-info
      :center-title="pageData?.title || '页面'"
      cover-class="h-44 md:h-52"
    />

    <main class="max-w-3xl mx-auto p-4 space-y-16 flex-1 flex flex-col w-full">
      <section class="flex-1">
        <div v-if="pageData?.content" class="markdown-content" v-html="renderedContent"></div>
        <div v-else class="text-center py-16 text-gray-400 dark:text-gray-500 text-sm">
          正在精心准备页面内容，敬请期待~
        </div>
      </section>

      <section id="guestbook-section" v-if="showComments">
        <div class="border-t border-gray-100 dark:border-gray-800 pt-8">
          <h3 class="text-[15px] font-bold text-gray-900 dark:text-white mb-4">留言 {{ total }}</h3>
          <div v-if="comments.length === 0" class="text-center py-8 text-gray-400 dark:text-gray-500 text-sm">
            暂无评论，来说两句吧~
          </div>
          <div v-else class="space-y-4">
            <!-- 评论 -->
            <div v-for="comment in rootComments" :key="comment.id" class="flex gap-2.5 items-start">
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
                          <button v-if="canEditComment(comment)" @click="startEdit(comment); close()" class="w-full flex items-center gap-2 px-3 py-2 text-sm text-gray-700 dark:text-gray-200 hover:bg-gray-50 dark:hover:bg-neutral-700 transition-colors">
                            <UIcon name="i-weui-pencil-outlined" class="w-4 h-4" />
                            <span>编辑</span>
                          </button>
                          <button v-if="canDeleteComment(comment)" @click="confirmDeleteComment(comment.id); close()" class="w-full flex items-center gap-2 px-3 py-2 text-sm text-red-500 hover:bg-gray-50 dark:hover:bg-neutral-700 transition-colors">
                            <UIcon name="i-weui-delete-outlined" class="w-4 h-4" />
                            <span>删除</span>
                          </button>
                        </div>
                      </template>
                    </UPopover>
                  </div>
                </div>
                <div
                  v-if="editingCommentId !== comment.id"
                  class="text-[15px] text-gray-900 dark:text-gray-100 leading-snug break-all comment-content border-b border-gray-100 dark:border-gray-600 pb-1"
                  :class="{ 'cursor-pointer': !isSelfComment(comment) }"
                  @click="handleCommentClick(comment)"
                >
                  <span v-html="renderMarkdownInline(comment.content)" />
                </div>
                <CommentEditBox
                  v-else
                  v-model:content="editContent"
                  :saving="editSaving"
                  :maxlength="sysConfig.maxCommentLength || 2000"
                  @save="saveEdit"
                  @cancel="cancelEdit"
                />
              </div>
            </div>
            <!-- 回复 -->
            <div v-if="replyComments.length > 0" class="space-y-4">
              <div v-for="comment in replyComments" :key="comment.id" class="flex gap-2.5 items-start">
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
                            <button v-if="canEditComment(comment)" @click="startEdit(comment); close()" class="w-full flex items-center gap-2 px-3 py-2 text-sm text-gray-700 dark:text-gray-200 hover:bg-gray-50 dark:hover:bg-neutral-700 transition-colors">
                              <UIcon name="i-weui-pencil-outlined" class="w-4 h-4" />
                              <span>编辑</span>
                            </button>
                            <button v-if="canDeleteComment(comment)" @click="confirmDeleteComment(comment.id); close()" class="w-full flex items-center gap-2 px-3 py-2 text-sm text-red-500 hover:bg-gray-50 dark:hover:bg-neutral-700 transition-colors">
                              <UIcon name="i-weui-delete-outlined" class="w-4 h-4" />
                              <span>删除</span>
                            </button>
                          </div>
                        </template>
                      </UPopover>
                    </div>
                  </div>
                  <div
                    v-if="editingCommentId !== comment.id"
                    class="text-[15px] text-gray-900 dark:text-gray-100 leading-snug break-all comment-content border-b border-gray-100 dark:border-gray-600 pb-1"
                    :class="{ 'cursor-pointer': !isSelfComment(comment) }"
                    @click="handleCommentClick(comment)"
                  >
                    <template v-if="comment.replyTo">
                      <span class="text-gray-500 dark:text-gray-400">回复 </span><span class="text-[#576b95]">{{ comment.replyTo }}</span><span class="text-gray-500 dark:text-gray-400">: </span>
                    </template>
                    <span v-html="renderMarkdownInline(comment.content)" />
                  </div>
                  <CommentEditBox
                    v-else
                    v-model:content="editContent"
                    :saving="editSaving"
                    :maxlength="sysConfig.maxCommentLength || 2000"
                    @save="saveEdit"
                    @cancel="cancelEdit"
                  />
                </div>
              </div>
            </div>
          </div>
        </div>
      </section>
    </main>

    <CommentBox
      v-if="showComments"
      ref="commentBoxRef"
      :comment-id="0"
      :page-id="pageId"
      :reply-to="replyTo"
      :reply-email="replyEmail"
      is-detail-page
      :focus-mode="focusMode"
      class="transition-all duration-300 ease-in-out"
      :class="{ 'translate-y-full opacity-0 pointer-events-none': !showCommentBox }"
      @commented="onCommented"
    />

    <UModal
      v-model="showDeleteModal"
      :ui="{
        container: 'flex justify-center items-center backdrop-blur-sm',
        width: 'sm:max-w-md',
        rounded: 'rounded-xl',
        shadow: 'shadow-2xl'
      }"
    >
      <div class="bg-white dark:bg-gray-800 rounded-xl overflow-hidden">
        <div class="px-6 py-4 border-b border-gray-100 dark:border-gray-700">
          <div class="flex items-center gap-3">
            <div class="w-10 h-10 rounded-full bg-red-100 dark:bg-red-900/30 flex items-center justify-center flex-shrink-0">
              <UIcon name="i-weui-delete-outlined" class="w-5 h-5 text-red-600 dark:text-red-400" />
            </div>
            <div>
              <h3 class="text-base font-medium text-gray-900 dark:text-white">删除评论</h3>
              <p class="text-xs text-gray-500 dark:text-gray-400">此操作不可逆</p>
            </div>
          </div>
        </div>
        <div class="p-6">
          <p class="text-sm text-gray-600 dark:text-gray-400 mb-6">确定要删除这条评论吗？</p>
          <div class="flex justify-end gap-3">
            <UButton color="gray" variant="ghost" @click="showDeleteModal = false">取消</UButton>
            <UButton :loading="deleting" color="red" @click="doDeleteComment">确认</UButton>
          </div>
        </div>
      </div>
    </UModal>
  </div>
</template>

<script setup lang="ts">
import type { CommentVO, PageVO, SysConfigVO, UserVO } from '~/types'
import CommentBox from '~/components/CommentBox.vue'
import CommentEditBox from '~/components/CommentEditBox.vue'
import { useGlobalState } from '~/store'
import { toast } from 'vue-sonner'
import { useWindowScroll } from '@vueuse/core'
import { getAvatarColor, md, renderMarkdownInline, formatWebsite } from '~/utils'
import { nextTick } from 'vue'

const props = withDefaults(defineProps<{
  slug?: string
  showProfile?: boolean
  showRss?: boolean
}>(), {
  showProfile: false,
  showRss: false,
})

const emit = defineEmits(['loaded'])

const route = useRoute()
const global = useGlobalState()
const focusMode = inject<Ref<boolean>>('focusMode', ref(false))

const sysConfig = useState<SysConfigVO>('sysConfig')

const pageData = ref<PageVO | null>(null)
const userProfile = ref<UserVO | null>(null)
const comments = ref<CommentVO[]>([])
const total = ref(0)
const pageId = ref(0)
const replyTo = ref('')
const replyEmail = ref('')
const commentBoxRef = ref<InstanceType<typeof CommentBox> | null>(null)
const { y } = useWindowScroll()

const renderedContent = computed(() => {
  if (!pageData.value?.content) return ''
  return md.render(pageData.value.content)
})

const showComments = computed(() => {
  return pageData.value?.enableComment && sysConfig.value?.enableComment
})

// 独立页面评论区开关：通过全局状态共享给布局层中间栏（provide/inject 无法向上传递到布局）
const pageCommentsEnabled = useState<boolean>('pageCommentsEnabled', () => false)
watch(showComments, (val) => {
  pageCommentsEnabled.value = !!val
}, { immediate: true })
onUnmounted(() => {
  pageCommentsEnabled.value = false
})

// 独立页面标题
const pageTitleState = useState<string>('pageTitle', () => '')
watch(() => pageData.value?.title, (val) => {
  pageTitleState.value = val || ''
}, { immediate: true })
onUnmounted(() => {
  pageTitleState.value = ''
})

// 朋友圈风格评论区：评论在前，回复在后；精选置顶
const sortCommentsByFeatured = (comments: CommentVO[]) => {
  return [...comments].sort((a, b) => {
    if (a.featured === b.featured) {
      return new Date(b.createdAt).getTime() - new Date(a.createdAt).getTime()
    }
    return a.featured ? -1 : 1
  })
}
const rootComments = computed(() => sortCommentsByFeatured(comments.value.filter(c => !c.replyTo)))
const replyComments = computed(() => sortCommentsByFeatured(comments.value.filter(c => c.replyTo)))

// 底部评论框随滚动方向自动隐藏/显示
const showCommentBox = ref(true)
const lastScrollY = ref(0)
watch(y, (newY) => {
  const delta = newY - lastScrollY.value
  if (delta > 10 && newY > 100) {
    showCommentBox.value = false
  } else if (delta < -10) {
    showCommentBox.value = true
  }
  lastScrollY.value = newY
})

// 编辑评论
const editingCommentId = ref<number | null>(null)
const editingComment = ref<CommentVO | null>(null)
const editContent = ref('')
const editSaving = ref(false)

const startEdit = (comment: CommentVO) => {
  editingCommentId.value = comment.id
  editingComment.value = comment
  editContent.value = comment.content
}

const cancelEdit = () => {
  editingCommentId.value = null
  editingComment.value = null
  editContent.value = ''
}

const saveEdit = async () => {
  if (!editingComment.value) return
  const content = editContent.value.trim()
  if (!content) {
    toast.warning('评论内容不能为空')
    return
  }
  editSaving.value = true
  try {
    await useMyFetch('/comment/update', { id: editingComment.value.id, content })
    editingComment.value.content = content
    toast.success('评论已更新')
    editingCommentId.value = null
    editingComment.value = null
    editContent.value = ''
  } catch {
    toast.error('编辑失败')
  } finally {
    editSaving.value = false
  }
}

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

// 删除评论
const showDeleteModal = ref(false)
const deleting = ref(false)
const pendingDeleteId = ref<number | null>(null)

const confirmDeleteComment = (id: number) => {
  pendingDeleteId.value = id
  showDeleteModal.value = true
}

const doDeleteComment = async () => {
  if (!pendingDeleteId.value) return
  deleting.value = true
  try {
    await useMyFetch('/comment/remove?id=' + pendingDeleteId.value)
    toast.success('删除成功')
    showDeleteModal.value = false
    await loadComments()
  } catch (e: any) {
    toast.error(e.message || '删除失败')
  } finally {
    deleting.value = false
    pendingDeleteId.value = null
  }
}

const loadComments = async () => {
  if (!showComments.value || !pageData.value) return
  try {
    const res = await useMyFetch<{ list: CommentVO[]; total: number; pageId: number }>(
      '/comment/pageList?slug=' + encodeURIComponent(pageData.value.slug),
      null,
      'POST'
    )
    if (res) {
      comments.value = res.list || []
      total.value = res.total || 0
      pageId.value = res.pageId || pageData.value.id
    }
  } catch (e) {}
}

const replyComment = (comment: CommentVO) => {
  replyTo.value = comment.username
  replyEmail.value = comment.email || ''
  showCommentBox.value = true
  nextTick(() => commentBoxRef.value?.focusInput())
}
const isSelfComment = (comment: CommentVO) => {
  return global.value.userinfo.id && global.value.userinfo.id === Number(comment.author)
}
const handleCommentClick = (comment: CommentVO) => {
  if (!isSelfComment(comment)) {
    replyComment(comment)
  }
}

const onCommented = async () => {
  replyTo.value = ''
  replyEmail.value = ''
  await loadComments()
}

const loadPage = async () => {
  try {
    const slug = props.slug || (route.params.slug as string)
    if (!slug) return
    const res = await useMyFetch<PageVO>('/page/get?slug=' + encodeURIComponent(slug))
    if (res) {
      pageData.value = res
      pageId.value = res.id
      emit('loaded', res)
      await loadComments()
    } else {
      navigateTo('/404')
    }
  } catch (e) {
    navigateTo('/404')
  }
}

const loadUserProfile = async () => {
  try {
    const res = await useMyFetch<UserVO>('/user/profile')
    if (res) {
      userProfile.value = res
    }
  } catch (e) {}
}

useHead(() => ({
  title: `${pageData.value?.title || '页面'} - ${sysConfig.value?.title || 'Moments'}`,
  meta: pageData.value?.description ? [
    { name: 'description', content: pageData.value.description }
  ] : []
}))

onMounted(() => {
  loadPage()
  loadUserProfile()
})

watch(() => props.slug, () => {
  loadPage()
  loadUserProfile()
})
</script>

<style scoped>
.comment-content :deep(p) { margin-bottom: 0; display: inline; }
</style>
