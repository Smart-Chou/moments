<template>
  <div class="page-view min-h-screen bg-white dark:bg-neutral-900 flex flex-col">
    <Header
      v-if="userProfile"
      :user="userProfile"
      hide-user-info
      :center-title="pageData?.title || '页面'"
      cover-class="h-44 md:h-52"
    >
      <!-- 留言板模板：留言统计放封面标题下（替代原 Hero 卡，节省页面空间） -->
      <template v-if="isGuestbook" #cover-extra>
        <p class="mt-4 flex items-center gap-1.5 text-xs md:text-sm text-white/85 drop-shadow-md">
          <span>已收到 <span class="font-semibold text-white">{{ total }}</span> 条留言</span>
        </p>
      </template>
      <!-- 音乐模板：歌曲总数放封面标题下 -->
      <template v-else-if="isMusic" #cover-extra>
        <p class="mt-4 flex items-center gap-1.5 text-xs md:text-sm text-white/85 drop-shadow-md">
          <span>共 <span class="font-semibold text-white">{{ songCount }}</span> 首歌曲</span>
        </p>
      </template>
    </Header>

    <main class="max-w-3xl mx-auto p-4 flex-1 flex flex-col w-full">
      <section>
        <div v-if="pageData?.content" class="markdown-content" v-html="renderedContent"></div>
      </section>

      <!-- 音乐模板：独立播放器（评论区不参与） -->
      <section v-if="isMusic">
        <PageMusic />
      </section>

      <section id="guestbook-section" v-if="showComments && !isMusic">
        <!-- 页面模板：按 template key 渲染对应风格（components/page/），新增模板在此扩展分支 -->
        <PageGuestbook
          v-if="isGuestbook"
          :comments="sortedComments"
          :total="total"
          @edit="startEdit"
          @reply="handleCommentClick"
          @remove="confirmDeleteComment"
        />
        <PageDefault
          v-else
          :comments="sortedComments"
          :total="total"
          @edit="startEdit"
          @reply="handleCommentClick"
          @remove="confirmDeleteComment"
        />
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

    <Confirm
      v-model="showDeleteModal"
      title="删除评论"
      message="确定要删除这条评论吗？"
      :loading="deleting"
      @confirm="doDeleteComment"
    />
  </div>
</template>

<script setup lang="ts">
import type { CommentVO, PageVO, SysConfigVO, UserVO } from '~/types'
import CommentBox from '~/components/CommentBox.vue'
import { useGlobalState } from '~/store'
import { toast } from 'vue-sonner'
import { useWindowScroll } from '@vueuse/core'
import { md, sortCommentsByFeatured } from '~/utils'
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

// 页面模板
const isGuestbook = computed(() => (pageData.value?.template || 'default') === 'guestbook')
const isMusic = computed(() => (pageData.value?.template || 'default') === 'music')
// 歌曲数直接从全局播放器 store 响应式派生：一次性 emit 在与迷你播放条并发加载时存在竞态（会显示 0）
const { songs: playerSongs } = usePlayer()
const songCount = computed(() => playerSongs.value.length)

// 音乐页 slug 共享给全局迷你播放条（GlobalPlayer）用于跳转回音乐页
const musicPageSlug = useState<string>('musicPageSlug', () => '')
watch(isMusic, (val) => {
  musicPageSlug.value = val ? (props.slug || '') : ''
}, { immediate: true })
onUnmounted(() => {
  musicPageSlug.value = ''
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

// 朋友圈风格留言流：精选置顶、时间正序，回复以「回复 XXX:」前缀内联穿插
const sortedComments = computed(() => sortCommentsByFeatured(comments.value))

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

// 编辑评论：复用底部 CommentBox（进入编辑态，保存走 /comment/update）
const startEdit = (comment: CommentVO) => {
  showCommentBox.value = true
  nextTick(() => {
    commentBoxRef.value?.startEdit({ id: comment.id, content: comment.content })
    commentBoxRef.value?.focusInput()
  })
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
const handleCommentClick = (comment: CommentVO) => {
  // 自己的评论点击不触发回复（与模板组件内 isSelfComment 判断一致）
  if (global.value.userinfo.id && global.value.userinfo.id === Number(comment.author)) {
    return
  }
  replyComment(comment)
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
