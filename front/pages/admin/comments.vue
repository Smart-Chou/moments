<template>
  <div class="p-4 space-y-4">
    <AdminHeader title="评论" searchable v-model:keyword="state.keyword" @search="loadComments" />

    <div class="bg-white dark:bg-[#2A2A2A] rounded-xl shadow-sm overflow-hidden">
      <div v-if="loading && comments.length === 0" class="p-4 space-y-3">
        <USkeleton v-for="i in 5" :key="i" class="h-16 w-full" />
      </div>

      <div v-else-if="!loading && comments.length === 0" class="py-16 text-center">
        <UIcon name="i-solar-chat-round-dots-bold-duotone" class="w-12 h-12 mx-auto mb-3 text-gray-300 dark:text-gray-600" />
        <p class="text-gray-500 dark:text-gray-400">暂无评论数据</p>
      </div>

      <template v-else>
        <div class="px-4 py-2 border-b border-black/5 dark:border-white/10 flex items-center justify-between">
          <div class="flex items-center gap-3">
            <label class="flex items-center gap-2 cursor-pointer select-none">
              <UCheckbox
                :model-value="isAllSelected"
                :indeterminate="selectedIds.length > 0 && selectedIds.length !== comments.length"
                @change="toggleSelectAll"
              />
              <span class="text-sm text-gray-500 dark:text-gray-400">全选</span>
            </label>
            <UButton
              v-if="selectedIds.length > 0"
              color="red"
              size="sm"
              class="rounded-full"
              @click="confirmBatchDelete"
            >
              删除选中 ({{ selectedIds.length }})
            </UButton>
          </div>
          <span class="text-xs text-gray-400 dark:text-gray-500">共 {{ total }} 条</span>
        </div>

        <div class="divide-y divide-black/5 dark:divide-white/10">
        <div
          v-for="comment in comments"
          :key="comment.id"
          class="flex items-start gap-3 px-4 py-3 hover:bg-[#F0F0F0] dark:hover:bg-white/5 transition-colors"
        >
          <UCheckbox
            :model-value="selectedIds.includes(comment.id)"
            @change="toggleSelect(comment.id)"
            class="mt-1.5 shrink-0"
          />
          <div class="w-9 h-9 rounded-full bg-gray-100 dark:bg-white/10 flex-shrink-0 overflow-hidden mt-0.5">
            <img
              v-if="comment.avatarUrl"
              :src="comment.avatarUrl"
              :alt="comment.username"
              class="w-full h-full object-cover"
            />
            <UIcon v-else name="i-solar-user-circle-bold-duotone" class="w-full h-full text-gray-300 dark:text-gray-600" />
          </div>
          <div class="min-w-0 flex-1">
            <div class="flex items-center gap-2 flex-wrap">
              <span class="text-sm font-semibold text-gray-900 dark:text-white truncate max-w-[160px]" :title="comment.username">
                {{ comment.username || '匿名用户' }}
              </span>
              <span v-if="!comment.author && comment.guestId" class="inline-flex items-center px-1.5 py-0.5 rounded-full text-[10px] font-medium bg-gray-100 text-gray-500 dark:bg-white/5 dark:text-gray-400">
                访客
              </span>
              <span class="text-xs text-gray-400 dark:text-gray-500">{{ $dayjs(comment.createdAt).format('YYYY-MM-DD HH:mm') }}</span>
            </div>
            <p class="text-sm text-gray-700 dark:text-gray-300 leading-relaxed truncate mt-0.5" :title="comment.content">
              <span v-if="comment.replyTo" class="text-gray-500 mr-1">回复 {{ comment.replyTo }}：</span>{{ comment.content }}
            </p>
            <div v-if="comment.sourceType || comment.email || comment.website" class="mt-0.5 flex items-center gap-2 text-xs text-gray-400 dark:text-gray-500 min-w-0">
              <NuxtLink
                v-if="comment.sourceType === 'memo'"
                :to="'/memo/' + comment.memoId"
                target="_blank"
                class="text-[#576b95] hover:underline truncate"
              >
                于 {{ comment.sourceTitle || '无标题动态' }}
              </NuxtLink>
              <NuxtLink
                v-else-if="comment.sourceType === 'page'"
                :to="'/' + comment.sourceSlug"
                target="_blank"
                class="text-[#576b95] hover:underline truncate"
              >
                于 {{ comment.sourceTitle || '无标题页面' }}
              </NuxtLink>
              <span v-if="comment.email" class="truncate" :title="comment.email">{{ comment.email }}</span>
              <span v-else-if="comment.website" class="truncate" :title="comment.website">{{ comment.website }}</span>
            </div>
          </div>
          <div class="flex items-center gap-0.5 flex-shrink-0 mt-0.5">
            <UTooltip text="查看原文">
              <UButton
                v-if="comment.sourceType === 'memo' || comment.sourceType === 'page'"
                color="gray"
                variant="ghost"
                size="xs"
                icon="i-carbon-launch"
                :to="comment.sourceType === 'memo' ? '/memo/' + comment.memoId : '/' + comment.sourceSlug"
                target="_blank"
              />
            </UTooltip>
            <UTooltip text="删除">
              <UButton
                color="red"
                variant="ghost"
                size="xs"
                icon="i-weui-delete-outlined"
                @click="confirmDelete(comment)"
              />
            </UTooltip>
          </div>
        </div>
        </div>
      </template>
    </div>

    <div v-if="hasNext && comments.length > 0" class="text-center py-2">
      <UButton :loading="loadingMore" variant="ghost" size="sm" @click="loadMore">
        加载更多
      </UButton>
    </div>
    <div v-else-if="comments.length > 0" class="text-center py-2 text-xs text-gray-400">
      已经到底啦
    </div>

    <UModal v-model="showDeleteModal">
      <div class="p-6 sm:p-8">
        <div class="flex items-center space-x-4 pb-6 mb-6 border-b border-gray-100 dark:border-gray-800">
          <div class="w-12 h-12 rounded-full bg-red-50 dark:bg-red-900/20 flex items-center justify-center flex-shrink-0">
            <UIcon name="i-weui-delete-outlined" class="w-6 h-6 text-red-500 dark:text-red-400" />
          </div>
          <div>
            <h3 class="text-lg font-semibold text-gray-900 dark:text-white">{{ batchMode ? '批量删除评论' : '删除评论' }}</h3>
            <p class="text-sm text-gray-500 dark:text-gray-400 mt-0.5">此操作不可逆</p>
          </div>
        </div>

        <div class="mb-8">
          <p class="text-base text-gray-700 dark:text-gray-300 leading-relaxed">
            {{ batchMode ? '确定要删除选中的 ' + selectedIds.length + ' 条评论吗？' : '确定要删除这条评论吗？' }}
          </p>
        </div>

        <div class="flex justify-end space-x-3">
          <UButton
            color="gray"
            variant="ghost"
            size="md"
            @click="showDeleteModal = false"
            :disabled="deleting"
            class="px-5"
          >
            取消
          </UButton>
          <UButton
            :loading="deleting"
            color="red"
            variant="solid"
            size="md"
            @click="doDelete"
            class="px-6 bg-red-600 hover:bg-red-700 text-white font-medium shadow-sm"
          >
            {{ deleting ? '删除中...' : '确认' }}
          </UButton>
        </div>
      </div>
    </UModal>
  </div>
</template>

<script setup lang="ts">
import { useMyFetch } from '~/utils'
import { toast } from 'vue-sonner'

interface CommentItem {
  id: number
  content: string
  username: string
  email?: string
  website?: string
  replyTo?: string
  avatarUrl?: string
  memoId?: number
  pageId?: number
  author?: string
  guestId?: string
  createdAt: string
  sourceType?: 'memo' | 'page'
  sourceTitle?: string
  sourceSlug?: string
  sourceId?: number
}

interface CommentListResponse {
  list: CommentItem[]
  total: number
  hasNext: boolean
}

const comments = ref<CommentItem[]>([])
const loading = ref(false)
const loadingMore = ref(false)
const hasNext = ref(false)
const total = ref(0)
const selectedIds = ref<number[]>([])
const showDeleteModal = ref(false)
const deleteTarget = ref<CommentItem | null>(null)
const deleting = ref(false)
const batchMode = ref(false)

const state = reactive({
  page: 1,
  size: 15,
  keyword: '',
})

const isAllSelected = computed(() => comments.value.length > 0 && selectedIds.value.length === comments.value.length)

const toggleSelectAll = () => {
  if (isAllSelected.value) {
    selectedIds.value = []
  } else {
    selectedIds.value = comments.value.map(c => c.id)
  }
}

const toggleSelect = (id: number) => {
  const index = selectedIds.value.indexOf(id)
  if (index >= 0) {
    selectedIds.value.splice(index, 1)
  } else {
    selectedIds.value.push(id)
  }
}

const loadComments = async () => {
  state.page = 1
  selectedIds.value = []
  loading.value = true
  try {
    const res = await useMyFetch<CommentListResponse>('/comment/list', state)
    if (res) {
      comments.value = res.list || []
      total.value = res.total || 0
      hasNext.value = res.hasNext || false
    }
  } finally {
    loading.value = false
  }
}

const loadMore = async () => {
  if (loadingMore.value) return
  loadingMore.value = true
  try {
    state.page++
    const res = await useMyFetch<CommentListResponse>('/comment/list', state)
    if (res) {
      comments.value = [...comments.value, ...res.list]
      hasNext.value = res.hasNext || false
    }
  } finally {
    loadingMore.value = false
  }
}

const confirmDelete = (comment: CommentItem) => {
  deleteTarget.value = comment
  batchMode.value = false
  showDeleteModal.value = true
}

const confirmBatchDelete = () => {
  deleteTarget.value = null
  batchMode.value = true
  showDeleteModal.value = true
}

const doDelete = async () => {
  deleting.value = true
  try {
    if (batchMode.value) {
      for (const id of selectedIds.value) {
        await useMyFetch('/comment/remove?id=' + id)
      }
      toast.success('成功删除 ' + selectedIds.value.length + ' 条评论')
    } else if (deleteTarget.value) {
      await useMyFetch('/comment/remove?id=' + deleteTarget.value.id)
      toast.success('删除成功')
    }
    showDeleteModal.value = false
    await loadComments()
  } catch (error: any) {
    toast.error(error.message || '删除失败')
  } finally {
    deleting.value = false
  }
}

onMounted(() => loadComments())
</script>
