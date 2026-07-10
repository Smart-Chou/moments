<template>
  <div class="space-y-4">
    <!-- 搜索栏 -->
    <div class="bg-white dark:bg-gray-800 rounded-xl p-4 shadow-sm border border-gray-100 dark:border-gray-700">
      <div class="hidden sm:flex items-center justify-between gap-3">
        <UInput
          v-model="searchKeyword"
          placeholder="搜索标签..."
          icon="i-weui-search-outlined"
          size="sm"
          :ui="{ icon: { trailing: { pointer: '' } } }"
          class="w-56"
        >
          <template #trailing>
            <UButton
              v-show="searchKeyword"
              icon="i-heroicons-x-mark-20-solid"
              size="2xs"
              color="gray"
              variant="link"
              :padded="false"
              @click="clearSearch"
            />
          </template>
        </UInput>
        <span class="text-sm text-gray-500 dark:text-gray-400 whitespace-nowrap">
          共 <span class="font-semibold text-gray-900 dark:text-white">{{ totalTags }}</span> 个标签
        </span>
      </div>

      <div class="sm:hidden space-y-3">
        <UInput
          v-model="searchKeyword"
          placeholder="搜索标签..."
          icon="i-weui-search-outlined"
          size="sm"
          :ui="{ icon: { trailing: { pointer: '' } } }"
          class="w-full"
        >
          <template #trailing>
            <UButton
              v-show="searchKeyword"
              icon="i-heroicons-x-mark-20-solid"
              size="2xs"
              color="gray"
              variant="link"
              :padded="false"
              @click="clearSearch"
            />
          </template>
        </UInput>
        <div class="text-sm text-gray-500 dark:text-gray-400">
          共 <span class="font-semibold text-gray-900 dark:text-white">{{ totalTags }}</span> 个标签
        </div>
      </div>
    </div>

    <!-- 表格视图（桌面端） -->
    <div v-if="viewMode === 'table'" class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-100 dark:border-gray-700 overflow-hidden">
      <UTable
        v-if="!loading && filteredTags.length > 0"
        :columns="columns"
        :rows="filteredTags"
        :loading="loading"
        class="w-full"
        :ui="tableUi"
      >
        <template #name-data="{ row }">
          <NuxtLink
            :to="'/tags/' + row.username + '/' + row.name"
            target="_blank"
            class="text-sm font-medium text-[#576b95] hover:underline"
          >
            {{ row.name }}
          </NuxtLink>
        </template>

        <template #username-data="{ row }">
          <div class="text-sm text-gray-600 dark:text-gray-400">@{{ row.username }}</div>
        </template>

        <template #count-data="{ row }">
          <span class="text-sm text-gray-600 dark:text-gray-400">{{ row.count }}</span>
        </template>

        <template #actions-data="{ row }">
          <div class="flex items-center justify-end space-x-1">
            <UTooltip text="查看">
              <UButton
                color="gray"
                variant="ghost"
                size="xs"
                icon="i-heroicons:arrow-top-right-on-square"
                :to="'/tags/' + row.username + '/' + row.name"
                target="_blank"
              />
            </UTooltip>
            <UTooltip text="重命名">
              <UButton
                color="primary"
                variant="ghost"
                size="xs"
                icon="i-weui-pencil-outlined"
                @click="openRename(row)"
              />
            </UTooltip>
            <UTooltip text="删除">
              <UButton
                color="red"
                variant="ghost"
                size="xs"
                icon="i-weui-delete-outlined"
                @click="confirmDelete(row)"
              />
            </UTooltip>
          </div>
        </template>
      </UTable>

      <div v-if="loading && filteredTags.length === 0" class="p-4 space-y-3">
        <USkeleton v-for="i in 8" :key="i" class="h-12 w-full" />
      </div>

      <div v-if="!loading && filteredTags.length === 0" class="py-16 text-center">
        <UIcon name="i-solar-tag-horizontal-bold-duotone" class="w-12 h-12 mx-auto mb-3 text-gray-300 dark:text-gray-600" />
        <p class="text-gray-500 dark:text-gray-400">{{ searchKeyword ? '未找到匹配的标签' : '暂无标签数据' }}</p>
      </div>
    </div>

    <!-- 卡片视图（移动端） -->
    <div v-if="viewMode === 'card'" class="space-y-3">
      <div
        v-for="tag in filteredTags"
        :key="tag.name + tag.username"
        class="bg-white dark:bg-gray-800 rounded-xl p-4 shadow-sm border border-gray-100 dark:border-gray-700"
      >
        <div class="flex items-start justify-between gap-3">
          <div class="min-w-0 flex-1">
            <NuxtLink
              :to="'/tags/' + tag.username + '/' + tag.name"
              target="_blank"
              class="text-sm font-medium text-[#576b95] hover:underline block truncate"
            >
              {{ tag.name }}
            </NuxtLink>
            <div class="mt-1 text-xs text-gray-400">
              <span>@{{ tag.username }}</span>
              <span class="mx-1">·</span>
              <span>{{ tag.count }} 次使用</span>
            </div>
          </div>
          <div class="flex items-center space-x-0.5 flex-shrink-0">
            <UTooltip text="查看">
              <UButton
                color="gray"
                variant="ghost"
                size="2xs"
                icon="i-heroicons:arrow-top-right-on-square"
                :to="'/tags/' + tag.username + '/' + tag.name"
                target="_blank"
              />
            </UTooltip>
            <UTooltip text="重命名">
              <UButton
                color="primary"
                variant="ghost"
                size="2xs"
                icon="i-weui-pencil-outlined"
                @click="openRename(tag)"
              />
            </UTooltip>
            <UTooltip text="删除">
              <UButton
                color="red"
                variant="ghost"
                size="2xs"
                icon="i-weui-delete-outlined"
                @click="confirmDelete(tag)"
              />
            </UTooltip>
          </div>
        </div>
      </div>

      <div v-if="loading && filteredTags.length === 0" class="space-y-3">
        <USkeleton v-for="i in 5" :key="i" class="h-24 w-full" />
      </div>

      <div v-if="!loading && filteredTags.length === 0" class="py-16 text-center">
        <UIcon name="i-solar-tag-horizontal-bold-duotone" class="w-12 h-12 mx-auto mb-3 text-gray-300 dark:text-gray-600" />
        <p class="text-gray-500 dark:text-gray-400">{{ searchKeyword ? '未找到匹配的标签' : '暂无标签数据' }}</p>
      </div>
    </div>

    <!-- 重命名弹窗 -->
    <UModal v-model="showRenameModal">
      <div class="p-6 sm:p-8">
        <div class="flex items-center space-x-4 pb-6 mb-6 border-b border-gray-100 dark:border-gray-800">
          <div class="w-12 h-12 rounded-full bg-blue-50 dark:bg-blue-900/20 flex items-center justify-center flex-shrink-0">
            <UIcon name="i-weui-pencil-outlined" class="w-6 h-6 text-blue-500 dark:text-blue-400" />
          </div>
          <div>
            <h3 class="text-lg font-semibold text-gray-900 dark:text-white">重命名标签</h3>
            <p class="text-sm text-gray-500 dark:text-gray-400 mt-0.5">将修改所有关联动态中的标签</p>
          </div>
        </div>

        <div class="mb-8">
          <UInput
            v-model="newTagName"
            placeholder="请输入新标签名"
            size="md"
            class="w-full"
          />
          <p v-if="renameError" class="mt-2 text-sm text-red-500">{{ renameError }}</p>
        </div>

        <div class="flex justify-end space-x-3">
          <UButton
            color="gray"
            variant="ghost"
            size="md"
            :disabled="renaming"
            class="px-5"
            @click="showRenameModal = false"
          >
            取消
          </UButton>
          <UButton
            :loading="renaming"
            color="primary"
            variant="solid"
            size="md"
            class="px-6"
            @click="doRename"
          >
            {{ renaming ? '保存中...' : '确认' }}
          </UButton>
        </div>
      </div>
    </UModal>

    <!-- 删除确认弹窗 -->
    <UModal v-model="showDeleteModal">
      <div class="p-6 sm:p-8">
        <div class="flex items-center space-x-4 pb-6 mb-6 border-b border-gray-100 dark:border-gray-800">
          <div class="w-12 h-12 rounded-full bg-red-50 dark:bg-red-900/20 flex items-center justify-center flex-shrink-0">
            <UIcon name="i-weui-delete-outlined" class="w-6 h-6 text-red-500 dark:text-red-400" />
          </div>
          <div>
            <h3 class="text-lg font-semibold text-gray-900 dark:text-white">删除标签</h3>
            <p class="text-sm text-gray-500 dark:text-gray-400 mt-0.5">此操作不可逆</p>
          </div>
        </div>

        <div class="mb-8">
          <p class="text-base text-gray-700 dark:text-gray-300 leading-relaxed">
            确定要删除标签 <span class="font-semibold text-gray-900 dark:text-white">{{ deleteTarget?.name }}</span> 吗？<br>
            该标签将从所有关联动态中移除。
          </p>
        </div>

        <div class="flex justify-end space-x-3">
          <UButton
            color="gray"
            variant="ghost"
            size="md"
            :disabled="deleting"
            class="px-5"
            @click="showDeleteModal = false"
          >
            取消
          </UButton>
          <UButton
            :loading="deleting"
            color="red"
            variant="solid"
            size="md"
            class="px-6 bg-red-600 hover:bg-red-700 text-white font-medium shadow-sm"
            @click="doDelete"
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

interface TagItem {
  name: string
  count: number
  userId: number
  username: string
}

interface TagListResponse {
  tags: TagItem[]
}

const tags = ref<TagItem[]>([])
const loading = ref(false)
const searchKeyword = ref('')
const isMobile = ref(false)
const viewMode = computed(() => isMobile.value ? 'card' : 'table')

const showRenameModal = ref(false)
const renameTarget = ref<TagItem | null>(null)
const newTagName = ref('')
const renaming = ref(false)
const renameError = ref('')

const showDeleteModal = ref(false)
const deleteTarget = ref<TagItem | null>(null)
const deleting = ref(false)

const columns = [
  { key: 'name', label: '标签名', class: 'min-w-[160px]' },
  { key: 'username', label: '使用者', class: 'w-40' },
  { key: 'count', label: '数量', class: 'w-24' },
  { key: 'actions', label: '操作', class: 'w-28 text-right' },
]

const tableUi = {
  base: 'divide-y divide-gray-200 dark:divide-gray-700',
  thead: 'bg-gray-50 dark:bg-gray-800/50',
  tbody: 'divide-y divide-gray-200 dark:divide-gray-700',
  tr: { base: 'hover:bg-gray-50 dark:hover:bg-gray-800/50 transition-colors' },
  th: { base: 'px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider' },
  td: { base: 'px-4 py-3' },
}

const filteredTags = computed(() => {
  if (!searchKeyword.value) return tags.value
  const keyword = searchKeyword.value.toLowerCase()
  return tags.value.filter(t => t.name.toLowerCase().includes(keyword))
})

const totalTags = computed(() => tags.value.length)

const checkMobile = () => {
  isMobile.value = window.innerWidth < 768
}

const clearSearch = () => {
  searchKeyword.value = ''
}

const loadTags = async () => {
  loading.value = true
  try {
    const res = await useMyFetch<TagListResponse>('/tag/list', { scope: 'all' })
    if (res) {
      tags.value = (res.tags || []).map(t => ({
        name: t.name,
        count: t.count,
        userId: t.userId,
        username: t.username || 'admin',
      }))
    }
  } catch (error: any) {
    console.error('加载标签失败:', error)
    toast.error(error.message || '加载标签数据失败')
  } finally {
    loading.value = false
  }
}

const openRename = (tag: TagItem) => {
  renameTarget.value = tag
  newTagName.value = tag.name
  renameError.value = ''
  showRenameModal.value = true
}

const doRename = async () => {
  if (!renameTarget.value) return
  const name = newTagName.value.trim()
  if (!name) {
    renameError.value = '标签名不能为空'
    return
  }
  if (name.includes(',')) {
    renameError.value = '标签名不能包含逗号'
    return
  }
  if (name === renameTarget.value.name) {
    showRenameModal.value = false
    return
  }

  renaming.value = true
  try {
    await useMyFetch('/tag/rename', {
      oldName: renameTarget.value.name,
      newName: name,
      userId: renameTarget.value.userId,
    })
    toast.success('重命名成功')
    showRenameModal.value = false
    await loadTags()
  } catch (error: any) {
    toast.error(error.message || '重命名失败')
  } finally {
    renaming.value = false
  }
}

const confirmDelete = (tag: TagItem) => {
  deleteTarget.value = tag
  showDeleteModal.value = true
}

const doDelete = async () => {
  if (!deleteTarget.value) return
  deleting.value = true
  try {
    await useMyFetch('/tag/delete', {
      name: deleteTarget.value.name,
      userId: deleteTarget.value.userId,
    })
    toast.success('删除成功')
    showDeleteModal.value = false
    await loadTags()
  } catch (error: any) {
    toast.error(error.message || '删除失败')
  } finally {
    deleting.value = false
  }
}

onMounted(() => {
  checkMobile()
  window.addEventListener('resize', checkMobile)
  loadTags()
})

onUnmounted(() => {
  window.removeEventListener('resize', checkMobile)
})
</script>
