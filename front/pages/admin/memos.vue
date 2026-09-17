<template>
  <div class="p-4 space-y-4">
    <AdminHeader title="动态" searchable v-model:keyword="state.contentContains" @search="loadMemos" />

    <div class="bg-white dark:bg-[#2A2A2A] rounded-xl shadow-sm overflow-hidden">
      <div class="px-4 py-2.5 border-b border-black/5 dark:border-white/10 flex items-center justify-between gap-2">
        <div class="inline-flex items-center rounded-full border border-gray-200 dark:border-white/10 p-0.5">
          <button
            v-for="opt in showTypeOptions"
            :key="opt.value"
            class="px-2.5 py-1 rounded-full text-xs whitespace-nowrap transition-colors"
            :class="state.showType === opt.value ? 'bg-[#07C160] text-white font-medium' : 'text-gray-500 dark:text-gray-400 hover:bg-black/5 dark:hover:bg-white/10'"
            @click="state.showType = opt.value"
          >
            {{ opt.label }}
          </button>
          <div class="w-px h-4 bg-gray-200 dark:bg-white/10 mx-1 shrink-0"></div>
          <button
            class="flex items-center gap-1 px-2.5 py-1 rounded-full text-xs font-medium text-[#07C160] hover:bg-[#07C160]/10 transition-colors whitespace-nowrap shrink-0"
            @click="openCreateMemo"
          >
            <UIcon name="i-carbon-add" class="w-3.5 h-3.5" />
            新建动态
          </button>
        </div>
        <span class="text-xs text-gray-400 dark:text-gray-500 shrink-0">共 {{ total }} 条</span>
      </div>

      <div v-if="loading && memos.length === 0" class="p-4 space-y-3">
        <USkeleton v-for="i in 6" :key="i" class="h-16 w-full" />
      </div>

      <div v-else-if="!loading && memos.length === 0" class="py-16 text-center">
        <UIcon name="i-solar-document-text-bold-duotone" class="w-12 h-12 mx-auto mb-3 text-gray-300 dark:text-gray-600" />
        <p class="text-gray-500 dark:text-gray-400">{{ state.contentContains ? '未找到匹配的动态' : '暂无动态数据' }}</p>
        <button
          v-if="!state.contentContains"
          class="mt-3 px-4 py-1.5 rounded-full bg-[#07C160] text-white text-sm hover:opacity-90 transition-opacity"
          @click="openCreateMemo"
        >
          发布第一条动态
        </button>
      </div>

      <div v-else class="divide-y divide-black/5 dark:divide-white/10">
        <div
          v-for="memo in memos"
          :key="memo.id"
          class="flex items-start gap-3 px-4 py-3 hover:bg-[#F0F0F0] dark:hover:bg-white/5 transition-colors"
        >
          <UAvatar :src="memo.user?.avatarUrl" size="sm" class="shrink-0 mt-0.5" />
          <div class="flex-1 min-w-0">
            <div class="flex items-center gap-2 flex-wrap">
              <span class="text-sm font-semibold text-gray-900 dark:text-white">{{ memo.user?.nickname || memo.user?.username || '未知' }}</span>
              <span
                class="inline-flex items-center px-1.5 py-0.5 rounded-full text-[10px] font-medium"
                :class="memo.showType === 1 ? 'bg-[#07C160]/10 text-[#07C160]' : 'bg-yellow-50 text-yellow-700 dark:bg-yellow-900/30 dark:text-yellow-400'"
              >
                {{ memo.showType === 1 ? '公开' : '私密' }}
              </span>
              <span v-if="memo.pinned" class="inline-flex items-center px-1.5 py-0.5 rounded-full text-[10px] font-medium bg-orange-50 text-orange-700 dark:bg-orange-900/30 dark:text-orange-400">
                置顶
              </span>
            </div>
            <NuxtLink
              :to="'/memo/' + memo.id"
              target="_blank"
              class="block mt-0.5 text-sm text-gray-700 dark:text-gray-300 hover:text-[#07C160] truncate md-title"
              v-html="renderMarkdownInline(getMemoTitle(memo))"
            />
            <div class="flex items-center gap-2 mt-0.5 text-xs text-gray-400 dark:text-gray-500">
              <span>#{{ memo.id }}</span>
              <span>{{ $dayjs(memo.createdAt).format('YYYY-MM-DD HH:mm') }}</span>
            </div>
          </div>
          <div class="flex items-center gap-0.5 shrink-0 mt-0.5">
            <UTooltip text="编辑动态">
              <UButton color="primary" variant="ghost" size="xs" icon="i-weui-pencil-outlined" @click="openEditMemo(memo.id)" />
            </UTooltip>
            <UTooltip :text="memo.pinned ? '取消置顶' : '置顶'">
              <UButton
                color="amber"
                variant="ghost"
                size="xs"
                :icon="memo.pinned ? 'i-heroicons-arrow-down' : 'i-heroicons-arrow-up'"
                @click="togglePin(memo)"
              />
            </UTooltip>
            <UTooltip text="删除动态">
              <UButton color="red" variant="ghost" size="xs" icon="i-weui-delete-outlined" @click="confirmDelete(memo)" />
            </UTooltip>
          </div>
        </div>
      </div>
    </div>

    <div v-if="hasNext && memos.length > 0" class="text-center py-2">
      <UButton :loading="loadingMore" variant="ghost" size="sm" @click="loadMore">
        加载更多
      </UButton>
    </div>
    <div v-else-if="!loading && memos.length > 0" class="text-center py-2 text-xs text-gray-400">
      已经到底啦
    </div>

    <USlideover
      v-model="showMemoEditSlideover"
      :ui="{
        width: 'sm:max-w-md md:max-w-lg lg:max-w-xl w-screen',
        overlay: {
          base: 'fixed inset-0 bg-gray-900/50 backdrop-blur-sm',
        },
        background: 'bg-white dark:bg-gray-900',
        ring: '',
        rounded: '',
        shadow: 'shadow-xl',
        padding: 'p-0',
        margin: '',
        height: 'h-screen',
      }"
    >
      <div class="h-full overflow-y-auto">
        <MemoEdit
          v-if="showMemoEditSlideover"
          :id="editingMemoId"
          :in-drawer="true"
          @success="handleMemoEditSuccess"
          @close="showMemoEditSlideover = false"
        />
      </div>
    </USlideover>

    <UModal v-model="showDeleteModal">
      <div class="p-6 sm:p-8">
        <div class="flex items-center space-x-4 pb-6 mb-6 border-b border-gray-100 dark:border-gray-800">
          <div class="w-12 h-12 rounded-full bg-red-50 dark:bg-red-900/20 flex items-center justify-center flex-shrink-0">
            <UIcon name="i-weui-delete-outlined" class="w-6 h-6 text-red-500 dark:text-red-400" />
          </div>
          <div>
            <h3 class="text-lg font-semibold text-gray-900 dark:text-white">删除动态</h3>
            <p class="text-sm text-gray-500 dark:text-gray-400 mt-0.5">此操作不可逆，将同时删除该动态下的所有评论</p>
          </div>
        </div>

        <div class="mb-8">
          <p class="text-base text-gray-700 dark:text-gray-300 leading-relaxed">
            确定要删除动态 <span class="font-semibold">#{{ deleteTarget?.id }}</span> 吗？
          </p>
          <div v-if="deleteTarget" class="mt-2 p-3 bg-gray-50 dark:bg-gray-800 rounded-lg">
            <p class="text-sm text-gray-600 dark:text-gray-400 truncate">{{ getMemoTitle(deleteTarget) }}</p>
          </div>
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
import type { MemoVO } from '~/types'
import { useMyFetch, renderMarkdownInline } from '~/utils'
import { toast } from 'vue-sonner'
import MemoEdit from '~/components/MemoEdit.vue'

interface MemoListResponse {
  list: MemoVO[]
  total: number
  hasNext: boolean
}

const memos = ref<MemoVO[]>([])
const loading = ref(false)
const loadingMore = ref(false)
const hasNext = ref(false)
const total = ref(0)

const showMemoEditSlideover = ref(false)
const editingMemoId = ref<number | undefined>(undefined)
const showDeleteModal = ref(false)
const deleteTarget = ref<MemoVO | null>(null)
const deleting = ref(false)

const state = reactive({
  page: 1,
  size: 15,
  contentContains: '',
  showType: -1,
})

const showTypeOptions = [
  { label: '全部', value: -1 },
  { label: '公开', value: 1 },
  { label: '私密', value: 0 },
]

watch(() => state.showType, () => {
  loadMemos()
})

// 生成动态标题，参考 feed 处理逻辑
const getMemoTitle = (memo: MemoVO) => {
  let title = ''
  if (memo.title) {
    title = memo.title
  } else if (memo.content) {
    const lines = memo.content.split('\n')
    title = lines[0] || ''
    if (title.length > 20) {
      title = title.substring(0, 20) + '...'
    }
  } else {
    title = `Memo #${memo.id}`
  }
  if (memo.tags) {
    const tags = parseTagsDisplay(memo.tags)
    if (tags.length > 0) {
      const tagPrefix = tags.map(t => `[${t}]`).join('')
      title = tagPrefix + title
    }
  }
  return title
}

const parseTagsDisplay = (tagsStr?: string) => {
  if (!tagsStr) return []
  const len = tagsStr.length
  if (tagsStr[len - 1] === ',') {
    return tagsStr.substring(0, len - 1).split(',').filter(Boolean)
  }
  return tagsStr.split(',').filter(Boolean)
}

const loadMemos = async () => {
  state.page = 1
  loading.value = true
  try {
    const params: any = {
      page: state.page,
      size: state.size,
    }
    if (state.contentContains) {
      params.contentContains = state.contentContains
    }
    if (state.showType >= 0) {
      params.showType = state.showType
    }

    const res = await useMyFetch<MemoListResponse>('/memo/list', params)
    if (res) {
      memos.value = res.list || []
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
    const params: any = {
      page: state.page,
      size: state.size,
    }
    if (state.contentContains) params.contentContains = state.contentContains
    if (state.showType >= 0) params.showType = state.showType

    const res = await useMyFetch<MemoListResponse>('/memo/list', params)
    if (res) {
      memos.value = [...memos.value, ...(res.list || [])]
      hasNext.value = res.hasNext || false
    }
  } finally {
    loadingMore.value = false
  }
}

const openCreateMemo = () => {
  editingMemoId.value = undefined
  showMemoEditSlideover.value = true
}

const openEditMemo = (id: number) => {
  editingMemoId.value = id
  showMemoEditSlideover.value = true
}

const handleMemoEditSuccess = () => {
  showMemoEditSlideover.value = false
  loadMemos()
}

const togglePin = async (memo: MemoVO) => {
  try {
    await useMyFetch(`/memo/setPinned?id=${memo.id}`, null, 'POST')
    toast.success(memo.pinned ? '已取消置顶' : '已置顶')
    await loadMemos()
  } catch {
    toast.error('操作失败')
  }
}

const confirmDelete = (memo: MemoVO) => {
  deleteTarget.value = memo
  showDeleteModal.value = true
}

const doDelete = async () => {
  if (!deleteTarget.value) return
  deleting.value = true
  try {
    await useMyFetch(`/memo/remove?id=${deleteTarget.value.id}`, null, 'POST')
    toast.success('删除成功')
    showDeleteModal.value = false
    await loadMemos()
  } catch {
    toast.error('删除失败')
  } finally {
    deleting.value = false
  }
}

onMounted(() => {
  loadMemos()
})
</script>

<style scoped>
/* 标题中 markdown 行内渲染：去掉块级元素默认边距 */
.md-title :deep(p) {
  margin: 0;
  display: inline;
}
.md-title :deep(a) {
  color: inherit;
  pointer-events: none;
}
.md-title :deep(strong),
.md-title :deep(b) {
  font-weight: 600;
}
.md-title :deep(em),
.md-title :deep(i) {
  font-style: italic;
}
.md-title :deep(code) {
  font-size: 0.85em;
  background: rgba(127, 127, 127, 0.1);
  border-radius: 3px;
  padding: 0 3px;
}
</style>
