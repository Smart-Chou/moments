<template>
  <div class="space-y-4">
    <div class="bg-white dark:bg-gray-800 rounded-xl p-4 shadow-sm border border-gray-100 dark:border-gray-700">
      <div class="flex flex-col sm:flex-row items-start sm:items-center justify-between gap-3">
        <div class="flex items-center space-x-2 w-full sm:w-auto">
          <UInput
            v-model="state.keyword"
            placeholder="搜索评论内容..."
            icon="i-weui-search-outlined"
            size="sm"
            @input="debouncedSearch"
            :ui="{ icon: { trailing: { pointer: '' } } }"
            class="flex-1 sm:w-64"
          >
            <template #trailing>
              <UButton
                v-show="state.keyword"
                icon="i-heroicons-x-mark-20-solid"
                size="2xs"
                color="gray"
                variant="link"
                :padded="false"
                @click="clearSearch"
              />
            </template>
          </UInput>
          <UButton
            v-if="selectedIds.length > 0"
            color="red"
            size="sm"
            icon="i-weui-delete-outlined"
            @click="confirmBatchDelete"
          >
            批量删除 ({{ selectedIds.length }})
          </UButton>
        </div>
        <div class="flex items-center space-x-2 text-sm text-gray-600 dark:text-gray-400">
          <span>共</span>
          <span class="font-semibold text-gray-900 dark:text-white">{{ total }}</span>
          <span>条评论</span>
        </div>
      </div>
    </div>

    <!-- 评论列表 -->
    <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-100 dark:border-gray-700 overflow-hidden">
      <div class="px-4 py-3 bg-gray-50 dark:bg-gray-800/50 border-b border-gray-100 dark:border-gray-700 flex items-center space-x-3">
        <UCheckbox
          :model-value="isAllSelected"
          :indeterminate="selectedIds.length > 0 && selectedIds.length < comments.length"
          @change="toggleSelectAll"
        />
        <span class="text-xs font-medium text-gray-500 uppercase tracking-wider">全选</span>
      </div>

      <!-- 评论列表项 -->
      <div class="divide-y divide-gray-100 dark:divide-gray-700">
        <div
          v-for="comment in comments"
          :key="comment.id"
          class="px-4 py-4 hover:bg-gray-50 dark:hover:bg-gray-700/30 transition-colors group"
        >
          <div class="flex items-start space-x-3">
            <div class="pt-1">
              <UCheckbox
                :model-value="selectedIds.includes(comment.id)"
                @change="toggleSelect(comment.id)"
              />
            </div>

            <div class="flex-1 min-w-0">
              <div class="flex items-center justify-between mb-2">
                <div class="flex items-center space-x-2">
                  <span class="text-sm font-semibold text-gray-900 dark:text-white">{{ comment.username || '匿名用户' }}</span>
                  <span class="text-xs text-gray-400">{{ $dayjs(comment.createdAt).format('YYYY-MM-DD HH:mm:ss') }}</span>
                </div>
                <div class="flex items-center space-x-1 opacity-0 group-hover:opacity-100 transition-opacity">
                  <NuxtLink :to="'/memo/' + comment.memoId" target="_blank">
                    <UTooltip text="查看动态">
                      <UButton color="primary" variant="ghost" size="xs" icon="i-solar-eye-bold-duotone" />
                    </UTooltip>
                  </NuxtLink>
                  <UTooltip text="删除评论">
                    <UButton color="red" variant="ghost" size="xs" icon="i-weui-delete-outlined" @click="confirmDelete(comment)" />
                  </UTooltip>
                </div>
              </div>

              <p class="text-sm text-gray-700 dark:text-gray-300 leading-relaxed">{{ comment.content }}</p>

              <div v-if="comment.memoId" class="mt-2 inline-flex items-center px-2.5 py-1 bg-blue-50 dark:bg-blue-900/30 rounded-lg text-xs text-blue-600 dark:text-blue-400">
                <UIcon name="i-solar-document-text-bold-duotone" class="w-3.5 h-3.5 mr-1" />
                关联动态 #{{ comment.memoId }}
              </div>
            </div>
          </div>
        </div>

        <div v-if="!loading && comments.length === 0" class="py-16 text-center">
          <UIcon name="i-solar-chat-round-dots-bold-duotone" class="w-12 h-12 mx-auto mb-3 text-gray-300 dark:text-gray-600" />
          <p class="text-gray-500 dark:text-gray-400">暂无评论数据</p>
        </div>

        <div v-if="loading && comments.length === 0" class="space-y-3 p-4">
          <USkeleton v-for="i in 5" :key="i" class="h-24 w-full" />
        </div>
      </div>
    </div>

    <div v-if="hasNext && comments.length > 0" class="text-center py-4">
      <UButton :loading="loadingMore" variant="ghost" size="sm" @click="loadMore">
        加载更多
      </UButton>
    </div>
    <div v-else-if="comments.length > 0" class="text-center py-4 text-xs text-gray-400">
      已经到底啦
    </div>

    <UModal v-model="showDeleteModal">
      <div class="p-6 sm:p-8">
        <div class="flex items-center space-x-4 pb-6 mb-6 border-b border-gray-100 dark:border-gray-800">
          <div class="w-12 h-12 rounded-full bg-red-50 dark:bg-red-900/20 flex items-center justify-center flex-shrink-0">
            <UIcon name="i-heroicons-trash" class="w-6 h-6 text-red-500 dark:text-red-400" />
          </div>
          <div>
            <h3 class="text-lg font-semibold text-gray-900 dark:text-white">{{ batchMode ? '批量删除评论' : '删除评论' }}</h3>
            <p class="text-sm text-gray-500 dark:text-gray-400 mt-0.5">此操作不可逆</p>
          </div>
        </div>

        <div class="mb-8">
          <p class="text-base text-gray-700 dark:text-gray-300 leading-relaxed">
            {{ batchMode ? `确定要删除选中的 ${selectedIds.length} 条评论吗？` : '确定要删除这条评论吗？' }}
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

definePageMeta({
  layout: 'admin',
})

interface CommentItem {
  id: number
  content: string
  username: string
  avatarUrl?: string
  memoId?: number
  createdAt: string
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

const handleSearch = () => loadComments()

const debouncedSearch = useDebounceFn(handleSearch, 300)

const clearSearch = () => {
  state.keyword = ''
  loadComments()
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
        await useMyFetch(`/comment/remove?id=${id}`, null, 'POST')
      }
      toast.success(`成功删除 ${selectedIds.value.length} 条评论`)
    } else if (deleteTarget.value) {
      await useMyFetch(`/comment/remove?id=${deleteTarget.value.id}`, null, 'POST')
      toast.success('删除成功')
    }
    showDeleteModal.value = false
    await loadComments()
  } catch (error) {
    toast.error('删除失败')
  } finally {
    deleting.value = false
  }
}

onMounted(() => loadComments())
</script>
