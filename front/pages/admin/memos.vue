<template>
  <div class="space-y-4">
    <!-- 搜索栏 -->
    <div class="bg-white dark:bg-gray-800 rounded-xl p-4 shadow-sm border border-gray-100 dark:border-gray-700">
      <!-- 桌面端：单行布局 -->
      <div class="hidden sm:flex items-center justify-between gap-3">
        <div class="flex items-center gap-2">
          <UInput
            v-model="state.contentContains"
            placeholder="搜索动态..."
            icon="i-weui-search-outlined"
            size="sm"
            @input="debouncedSearch"
            :ui="{ icon: { trailing: { pointer: '' } } }"
            class="w-56"
          >
            <template #trailing>
              <UButton
                v-show="state.contentContains"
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
            color="green"
            size="sm"
            icon="i-weui-add-outlined"
            @click="openCreateMemo"
          >
            新建
          </UButton>
        </div>
        <span class="text-sm text-gray-500 dark:text-gray-400 whitespace-nowrap">
          共 <span class="font-semibold text-gray-900 dark:text-white">{{ total }}</span> 条动态
        </span>
      </div>

      <!-- 移动端：分行布局 -->
      <div class="sm:hidden space-y-3">
        <UInput
          v-model="state.contentContains"
          placeholder="搜索动态..."
          icon="i-weui-search-outlined"
          size="sm"
          @input="debouncedSearch"
          :ui="{ icon: { trailing: { pointer: '' } } }"
          class="w-full"
        >
          <template #trailing>
            <UButton
              v-show="state.contentContains"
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
          color="green"
          size="sm"
          icon="i-weui-add-outlined"
          block
          @click="openCreateMemo"
        >
          新建动态
        </UButton>
        <div class="text-sm text-gray-500 dark:text-gray-400">
          共 <span class="font-semibold text-gray-900 dark:text-white">{{ total }}</span> 条动态
        </div>
      </div>
    </div>

    <!-- 表格视图（桌面端） -->
    <div v-if="viewMode === 'table'" class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-100 dark:border-gray-700 overflow-hidden">
      <UTable
        v-if="!loading && memos.length > 0"
        :columns="columns"
        :rows="memos"
        :loading="loading"
        class="w-full"
        :ui="tableUi"
      >
        <template #id-data="{ row }">
          <span class="text-sm font-mono font-medium text-gray-900 dark:text-gray-100">#{{ row.id }}</span>
        </template>

        <template #content-data="{ row }">
          <div class="max-w-xs">
            <NuxtLink
              :to="'/memo/' + row.id"
              target="_blank"
              class="text-sm font-medium text-gray-900 dark:text-white hover:text-blue-600 dark:hover:text-blue-400 truncate block md-title"
              v-html="renderMarkdownInline(getMemoTitle(row))"
            />
          </div>
        </template>

        <template #user-data="{ row }">
          <div class="flex items-center space-x-2">
            <UAvatar :src="row.user?.avatarUrl" size="xs" />
            <span class="text-sm text-gray-700 dark:text-gray-300">{{ row.user?.nickname || row.user?.username || '未知' }}</span>
          </div>
        </template>

        <template #showType-data="{ row }">
          <span
            class="inline-flex items-center px-2 py-0.5 rounded-full text-xs font-medium"
            :class="row.showType === 1 ? 'bg-green-50 text-green-700 dark:bg-green-900/30 dark:text-green-400' : 'bg-yellow-50 text-yellow-700 dark:bg-yellow-900/30 dark:text-yellow-400'"
          >
            {{ row.showType === 1 ? '公开' : '私密' }}
          </span>
        </template>

        <template #createdAt-data="{ row }">
          <span class="text-sm text-gray-500 dark:text-gray-400 whitespace-nowrap">{{ $dayjs(row.createdAt).format('YYYY-MM-DD HH:mm') }}</span>
        </template>

        <template #actions-data="{ row }">
          <div class="flex items-center justify-end space-x-1">
            <UTooltip text="编辑动态">
              <UButton color="primary" variant="ghost" size="xs" icon="i-weui-pencil-outlined" @click="openEditMemo(row.id)" />
            </UTooltip>
            <UTooltip :text="row.pinned ? '取消置顶' : '置顶'">
              <UButton
                color="amber"
                variant="ghost"
                size="xs"
                :icon="row.pinned ? 'i-heroicons-arrow-down' : 'i-heroicons-arrow-up'"
                @click="togglePin(row)"
              />
            </UTooltip>
            <UTooltip text="删除动态">
              <UButton color="red" variant="ghost" size="xs" icon="i-weui-delete-outlined" @click="confirmDelete(row)" />
            </UTooltip>
          </div>
        </template>
      </UTable>

      <!-- 加载骨架 -->
      <div v-if="loading && memos.length === 0" class="p-4 space-y-3">
        <USkeleton v-for="i in 8" :key="i" class="h-12 w-full" />
      </div>

      <!-- 空状态 -->
      <div v-if="!loading && memos.length === 0" class="py-16 text-center">
        <UIcon name="i-solar-document-text-bold-duotone" class="w-12 h-12 mx-auto mb-3 text-gray-300 dark:text-gray-600" />
        <p class="text-gray-500 dark:text-gray-400">{{ state.contentContains ? '未找到匹配的动态' : '暂无动态数据' }}</p>
        <UButton v-if="!state.contentContains" color="green" variant="ghost" size="sm" class="mt-3" @click="openCreateMemo">
          发布第一条动态
        </UButton>
      </div>
    </div>

    <!-- 卡片视图（移动端） -->
    <div v-if="viewMode === 'card'" class="space-y-3">
      <div
        v-for="memo in memos"
        :key="memo.id"
        class="bg-white dark:bg-gray-800 rounded-xl p-4 shadow-sm border border-gray-100 dark:border-gray-700"
      >
        <div class="flex items-start space-x-3">
          <UAvatar :src="memo.user?.avatarUrl" size="sm" class="flex-shrink-0 mt-0.5" />
          <div class="min-w-0 flex-1">
            <div class="flex items-center gap-2 mb-1">
              <span class="text-sm font-semibold text-gray-900 dark:text-white">{{ memo.user?.nickname || memo.user?.username || '未知' }}</span>
              <span
                class="inline-flex items-center px-1.5 py-0.5 rounded-full text-xs font-medium"
                :class="memo.showType === 1 ? 'bg-green-50 text-green-700 dark:bg-green-900/30 dark:text-green-400' : 'bg-yellow-50 text-yellow-700 dark:bg-yellow-900/30 dark:text-yellow-400'"
              >
                {{ memo.showType === 1 ? '公开' : '私密' }}
              </span>
              <span v-if="memo.pinned" class="inline-flex items-center px-1.5 py-0.5 rounded-full text-xs font-medium bg-orange-50 text-orange-700 dark:bg-orange-900/30 dark:text-orange-400">
                置顶
              </span>
            </div>
            <NuxtLink
              :to="'/memo/' + memo.id"
              target="_blank"
              class="text-sm font-medium text-gray-900 dark:text-white hover:text-blue-600 dark:hover:text-blue-400 mb-1 block md-title"
              v-html="renderMarkdownInline(getMemoTitle(memo))"
            />

            <div class="flex items-center justify-between mt-1.5">
              <div class="flex items-center space-x-3 text-xs text-gray-400">
                <span>#{{ memo.id }}</span>
                <span>{{ $dayjs(memo.createdAt).format('MM-DD HH:mm') }}</span>
              </div>
              <div class="flex items-center space-x-0.5">
                <UTooltip text="编辑">
                  <UButton color="primary" variant="ghost" size="2xs" icon="i-weui-pencil-outlined" @click="openEditMemo(memo.id)" />
                </UTooltip>
                <UTooltip :text="memo.pinned ? '取消置顶' : '置顶'">
                  <UButton color="amber" variant="ghost" size="2xs" :icon="memo.pinned ? 'i-heroicons-arrow-down' : 'i-heroicons-arrow-up'" @click="togglePin(memo)" />
                </UTooltip>
                <UTooltip text="删除">
                  <UButton color="red" variant="ghost" size="2xs" icon="i-weui-delete-outlined" @click="confirmDelete(memo)" />
                </UTooltip>
              </div>
            </div>
          </div>
        </div>
      </div>

      <div v-if="loading && memos.length === 0" class="space-y-3">
        <USkeleton v-for="i in 5" :key="i" class="h-28 w-full" />
      </div>

      <div v-if="!loading && memos.length === 0" class="py-16 text-center">
        <UIcon name="i-solar-document-text-bold-duotone" class="w-12 h-12 mx-auto mb-3 text-gray-300 dark:text-gray-600" />
        <p class="text-gray-500 dark:text-gray-400">{{ state.contentContains ? '未找到匹配的动态' : '暂无动态数据' }}</p>
      </div>
    </div>

    <!-- 加载更多 -->
    <div v-if="hasNext && memos.length > 0" class="text-center py-4">
      <UButton :loading="loadingMore" variant="ghost" size="sm" @click="loadMore">
        加载更多
      </UButton>
    </div>
    <div v-else-if="!loading && memos.length > 0" class="text-center py-4 text-xs text-gray-400">
      已经到底啦
    </div>

    <!-- MemoEdit Slideover（新建/编辑） -->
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

    <!-- 删除确认弹窗 -->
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

definePageMeta({
  layout: 'admin',
})

interface MemoListResponse {
  list: MemoVO[]
  total: number
  hasNext: boolean
}

const columns = [
  { key: 'id', label: 'ID', class: 'w-16' },
  { key: 'content', label: '标题', class: 'min-w-[200px]' },
  { key: 'user', label: '发布者', class: 'w-32' },
  { key: 'showType', label: '可见性', class: 'w-20' },
  { key: 'createdAt', label: '时间', class: 'w-32' },
  { key: 'actions', label: '操作', class: 'w-32 text-right' },
]

const tableUi = {
  base: 'divide-y divide-gray-200 dark:divide-gray-700',
  thead: 'bg-gray-50 dark:bg-gray-800/50',
  tbody: 'divide-y divide-gray-200 dark:divide-gray-700',
  tr: { base: 'hover:bg-gray-50 dark:hover:bg-gray-800/50 transition-colors' },
  th: { base: 'px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider' },
  td: { base: 'px-4 py-3' },
}

const memos = ref<MemoVO[]>([])
const loading = ref(false)
const loadingMore = ref(false)
const hasNext = ref(false)
const total = ref(0)
const isMobile = ref(false)
const viewMode = computed(() => isMobile.value ? 'card' : 'table')

const showMemoEditSlideover = ref(false)
const editingMemoId = ref<number | undefined>(undefined)
const showDeleteModal = ref(false)
const deleteTarget = ref<MemoVO | null>(null)
const deleting = ref(false)

const state = reactive({
  page: 1,
  size: 15,
  contentContains: '',
})

const checkMobile = () => {
  isMobile.value = window.innerWidth < 768
}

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
  // 标签前缀
  if (memo.tags) {
    const tags = parseTagsDisplay(memo.tags)
    if (tags.length > 0) {
      const tagPrefix = tags.map(t => `[${t}]`).join('')
      title = tagPrefix + title
    }
  }
  return title
}

// 解析标签字符串用于显示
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

const handleSearch = () => loadMemos()
const debouncedSearch = useDebounceFn(handleSearch, 300)

const clearSearch = () => {
  state.contentContains = ''
  loadMemos()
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

    const res = await useMyFetch<MemoListResponse>('/memo/list', params)
    if (res) {
      memos.value = [...memos.value, ...(res.list || [])]
      hasNext.value = res.hasNext || false
    }
  } finally {
    loadingMore.value = false
  }
}

// 新建动态
const openCreateMemo = () => {
  editingMemoId.value = undefined
  showMemoEditSlideover.value = true
}

// 编辑动态
const openEditMemo = (id: number) => {
  editingMemoId.value = id
  showMemoEditSlideover.value = true
}

// 编辑/新建成功回调
const handleMemoEditSuccess = () => {
  showMemoEditSlideover.value = false
  loadMemos()
}

// 置顶/取消置顶
const togglePin = async (memo: MemoVO) => {
  try {
    await useMyFetch(`/memo/setPinned?id=${memo.id}`, null, 'POST')
    toast.success(memo.pinned ? '已取消置顶' : '已置顶')
    await loadMemos()
  } catch {
    toast.error('操作失败')
  }
}

// 删除动态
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
  checkMobile()
  window.addEventListener('resize', checkMobile)
  loadMemos()
})

onUnmounted(() => {
  window.removeEventListener('resize', checkMobile)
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
