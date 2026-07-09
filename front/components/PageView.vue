<template>
  <div class="page-view min-h-screen bg-white dark:bg-neutral-900">
    <Header
      v-if="userProfile"
      :user="userProfile"
      hide-user-info
      :center-title="pageData?.title || '页面'"
      :center-description="pageData?.description"
      :center-actions="showProfile || showRss"
    />

    <main class="max-w-3xl mx-auto p-4 space-y-16 pb-32">
      <section>
        <div v-if="pageData?.content" class="markdown-content" v-html="renderedContent"></div>
        <div v-else class="text-center py-16 text-gray-400 dark:text-gray-500 text-sm">
          正在精心准备页面内容，敬请期待~
        </div>
      </section>

      <section v-if="showComments">
        <div class="border-t border-gray-100 dark:border-gray-800 pt-8">
          <h3 class="text-lg font-medium text-gray-900 dark:text-white mb-6">
            评论 <span class="text-sm text-gray-400 font-normal">({{ total }})</span>
          </h3>
          <div v-if="comments.length === 0" class="text-center py-8 text-gray-400 dark:text-gray-500 text-sm">
            暂无评论，来说两句吧~
          </div>
          <div v-else class="space-y-4">
            <div
              v-for="comment in comments"
              :key="comment.id"
              class="flex gap-3"
            >
              <img
                v-if="comment.avatarUrl"
                :src="comment.avatarUrl"
                class="w-9 h-9 rounded-md object-cover flex-shrink-0 self-start"
              />
              <div
                v-else-if="comment.username && comment.username !== '游客'"
                class="w-9 h-9 rounded-md flex-shrink-0 flex items-center justify-center text-sm font-medium text-white self-start"
                :style="{ backgroundColor: getAvatarColor(comment.username) }"
              >
                {{ comment.username.charAt(0).toUpperCase() }}
              </div>
              <div
                v-else
                class="w-9 h-9 rounded-md bg-gray-200 dark:bg-neutral-600 flex-shrink-0 flex items-center justify-center self-start"
              >
                <UIcon name="i-weui-me-outlined" class="w-5 h-5 text-gray-400 dark:text-gray-500" />
              </div>
              <div class="flex-1 min-w-0 pt-0.5">
                <div class="flex items-center gap-2">
                  <NuxtLink
                    v-if="comment.author"
                    :to="`/user/${comment.author}`"
                    class="text-[#576b95] text-sm font-medium cursor-pointer hover:underline leading-none"
                  >
                    {{ comment.username }}
                  </NuxtLink>
                  <a
                    v-else-if="comment.website"
                    :href="formatWebsite(comment.website)"
                    target="_blank"
                    class="text-[#576b95] text-sm font-medium cursor-pointer hover:underline leading-none"
                  >
                    {{ comment.username }}
                  </a>
                  <span v-else class="text-[#576b95] text-sm font-medium leading-none">{{ comment.username }}</span>
                  <UIcon
                    v-if="global.userinfo.id === 1"
                    name="i-weui-delete-outlined"
                    class="w-3.5 h-3.5 text-gray-400 hover:text-red-400 cursor-pointer transition-colors"
                    @click="removeComment(comment.id)"
                  />
                  <span class="text-xs text-gray-400 ml-auto">{{ $dayjs(comment.createdAt).fromNow() }}</span>
                </div>
                <div
                  class="text-gray-700 dark:text-gray-300 text-sm mt-1 leading-relaxed cursor-pointer break-all"
                  @click="replyComment(comment)"
                >
                  <template v-if="comment.replyTo">
                    <span class="text-gray-500">回复</span>
                    <span class="text-[#576b95] mx-1">{{ comment.replyTo }}</span>
                    <span class="text-gray-500">:</span>
                  </template>
                  <span v-html="renderMarkdownInline(comment.content)" />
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
      @commented="onCommented"
    />
  </div>
</template>

<script setup lang="ts">
import type { CommentVO, PageVO, SysConfigVO, UserVO } from '~/types'
import CommentBox from '~/components/CommentBox.vue'
import { useGlobalState } from '~/store'
import { toast } from 'vue-sonner'
import { getAvatarColor, md, renderMarkdownInline, formatWebsite } from '~/utils'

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

const sysConfig = useState<SysConfigVO>('sysConfig')

const pageData = ref<PageVO | null>(null)
const userProfile = ref<UserVO | null>(null)
const comments = ref<CommentVO[]>([])
const total = ref(0)
const pageId = ref(0)
const replyTo = ref('')
const replyEmail = ref('')
const commentBoxRef = ref<InstanceType<typeof CommentBox> | null>(null)

const renderedContent = computed(() => {
  if (!pageData.value?.content) return ''
  return md.render(pageData.value.content)
})

const showComments = computed(() => {
  return pageData.value?.enableComment && sysConfig.value?.enableComment
})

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
  commentBoxRef.value?.focusInput()
}

const removeComment = async (id: number) => {
  try {
    await useMyFetch('/comment/remove?id=' + id)
    toast.success('删除成功')
    await loadComments()
  } catch (e: any) {
    toast.error(e.message || '删除失败')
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
