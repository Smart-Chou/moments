<template>
  <div class="p-4 space-y-4">
    <AdminHeader title="标签" searchable v-model:keyword="searchKeyword" />

    <div class="bg-white dark:bg-[#2A2A2A] rounded-xl shadow-sm overflow-hidden">
      <div class="px-4 py-2.5 border-b border-black/5 dark:border-white/10 flex items-center justify-between">
        <h3 class="text-sm font-semibold text-gray-900 dark:text-white">全部标签</h3>
        <span class="text-xs text-gray-400 dark:text-gray-500">共 {{ totalTags }} 个</span>
      </div>
      <div v-if="!loading && filteredTags.length > 0" class="p-3 grid grid-cols-2 gap-2">
        <div
          v-for="tag in filteredTags"
          :key="tag.name + tag.username"
          class="rounded-xl border border-black/5 dark:border-white/10 px-3 py-2.5 hover:bg-[#F0F0F0] dark:hover:bg-white/5 hover:border-[#07C160]/30 transition-colors"
        >
          <div class="flex items-center gap-2 min-w-0">
            <UIcon name="i-carbon-tag" class="w-4 h-4 text-[#07C160] shrink-0" />
            <NuxtLink
              :to="'/tags/' + tag.username + '/' + tag.name"
              target="_blank"
              class="text-sm font-medium text-gray-900 dark:text-white hover:text-[#07C160] truncate flex-1 min-w-0"
              :title="'@' + tag.username + ' · 查看标签动态'"
            >
              {{ tag.name }}
            </NuxtLink>
            <span class="inline-flex items-center px-1.5 py-0.5 rounded-full text-[10px] font-medium bg-[#07C160]/10 text-[#07C160] shrink-0">
              {{ tag.count }} 条
            </span>
          </div>
          <div class="flex items-center justify-between mt-1.5">
            <span class="text-xs text-gray-400 dark:text-gray-500 truncate">@{{ tag.username }}</span>
            <div class="flex items-center gap-0.5 shrink-0">
              <UTooltip text="重命名">
                <UButton
                  color="primary"
                  variant="ghost"
                  size="2xs"
                  icon="i-weui-pencil-outlined"
                  :padded="false"
                  class="p-1"
                  @click="openRename(tag)"
                />
              </UTooltip>
              <UTooltip text="删除">
                <UButton
                  color="red"
                  variant="ghost"
                  size="2xs"
                  icon="i-weui-delete-outlined"
                  :padded="false"
                  class="p-1"
                  @click="confirmDelete(tag)"
                />
              </UTooltip>
            </div>
          </div>
        </div>
      </div>

      <div v-if="loading && filteredTags.length === 0" class="p-3 grid grid-cols-2 gap-2">
        <USkeleton v-for="i in 8" :key="i" class="h-[62px] rounded-xl" />
      </div>

      <div v-if="!loading && filteredTags.length === 0" class="py-16 text-center">
        <UIcon name="i-carbon-tag" class="w-12 h-12 mx-auto mb-3 text-gray-300 dark:text-gray-600" />
        <p class="text-gray-500 dark:text-gray-400">{{ searchKeyword ? '未找到匹配的标签' : '暂无标签数据' }}</p>
      </div>
    </div>

    <UModal v-model="showRenameModal">
      <div class="p-6">
        <div class="flex items-center space-x-4 pb-6 mb-6 border-b border-black/5 dark:border-white/10">
          <div class="w-12 h-12 rounded-full bg-[#07C160]/10 flex items-center justify-center flex-shrink-0">
            <UIcon name="i-weui-pencil-outlined" class="w-6 h-6 text-[#07C160]" />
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
            class="px-6 rounded-full bg-[#07C160] hover:bg-[#06ad56] text-white"
            @click="doRename"
          >
            {{ renaming ? '保存中...' : '确认' }}
          </UButton>
        </div>
      </div>
    </UModal>

    <UModal v-model="showDeleteModal">
      <div class="p-6">
        <div class="flex items-center space-x-4 pb-6 mb-6 border-b border-black/5 dark:border-white/10">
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

const showRenameModal = ref(false)
const renameTarget = ref<TagItem | null>(null)
const newTagName = ref('')
const renaming = ref(false)
const renameError = ref('')

const showDeleteModal = ref(false)
const deleteTarget = ref<TagItem | null>(null)
const deleting = ref(false)

const filteredTags = computed(() => {
  if (!searchKeyword.value) return tags.value
  const keyword = searchKeyword.value.toLowerCase()
  return tags.value.filter(t => t.name.toLowerCase().includes(keyword))
})

const totalTags = computed(() => tags.value.length)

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
  loadTags()
})
</script>
