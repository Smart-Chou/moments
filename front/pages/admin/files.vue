<template>
  <div class="space-y-4">
    <!-- 操作栏 -->
    <div class="bg-white dark:bg-gray-800 rounded-xl p-4 shadow-sm border border-gray-100 dark:border-gray-700">
      <div class="flex flex-col sm:flex-row items-start sm:items-center justify-between gap-3">
        <div class="flex items-center space-x-2 w-full sm:w-auto">
          <UInput
            v-model="state.keyword"
            placeholder="搜索文件名..."
            icon="i-weui-search-outlined"
            size="sm"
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
        </div>
        <div class="flex items-center space-x-2">
          <div class="text-sm text-gray-600 dark:text-gray-400">
            未使用: {{ stats.unusedFiles }} 个
          </div>
          <UButton
            color="gray"
            icon="i-solar-trash-bin-minimalistic-bold-duotone"
            :loading="cleaning"
            @click="confirmCleanUnused"
            size="sm"
          >
            清理
          </UButton>
        </div>
      </div>
    </div>

    <!-- 文件列表 -->
    <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-100 dark:border-gray-700 overflow-hidden">
      <div class="px-4 py-3 bg-gray-50 dark:bg-gray-800/50 border-b border-gray-100 dark:border-gray-700 flex items-center justify-between">
        <h3 class="text-sm font-semibold text-gray-900 dark:text-white flex items-center space-x-2">
          <UIcon name="i-solar-folder-bold-duotone" class="w-4 h-4 text-blue-500" />
          <span>文件列表</span>
          <span class="text-xs font-normal text-gray-500">
            ({{ total }})
          </span>
        </h3>
        <USelect
          v-model="state.type"
          :options="filterOptions"
          size="sm"
          class="w-32"
        />
      </div>
      <div class="p-4">
        <!-- 桌面端表格视图 -->
        <div v-if="currentPageFiles.length > 0" class="hidden md:block overflow-x-auto">
          <table class="w-full">
            <thead class="bg-gray-50 dark:bg-gray-800/50">
              <tr>
                <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">预览</th>
                <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">文件名</th>
                <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">类型</th>
                <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">状态</th>
                <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">存储</th>
                <th class="px-4 py-3 text-right text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">操作</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-gray-100 dark:divide-gray-700">
              <tr
                v-for="(file, index) in currentPageFiles"
                :key="file.url"
                class="hover:bg-gray-50 dark:hover:bg-gray-700/50 transition-colors"
              >
                <td class="px-4 py-3">
                  <div class="w-12 h-12 rounded-lg overflow-hidden bg-gray-100 dark:bg-gray-700 flex items-center justify-center cursor-pointer" @click="previewFile(file)">
                    <img
                      v-if="isImage(file.name)"
                      :src="file.url"
                      :alt="file.name"
                      class="w-full h-full object-cover"
                    />
                    <UIcon v-else-if="isVideo(file.name)" name="i-solar-video-bold-duotone" class="w-6 h-6 text-blue-500" />
                    <UIcon v-else-if="isAudio(file.name)" name="i-solar-music-note-bold-duotone" class="w-6 h-6 text-purple-500" />
                    <UIcon v-else name="i-solar-document-text-bold-duotone" class="w-6 h-6 text-gray-400" />
                  </div>
                </td>
                <td class="px-4 py-3">
                  <p class="text-sm text-gray-900 dark:text-white truncate max-w-xs" :title="file.name">{{ file.name }}</p>
                </td>
                <td class="px-4 py-3">
                  <span class="text-xs px-2 py-1 rounded-full" :class="getFileTypeClass(file.name)">
                    {{ getFileTypeLabel(file.name) }}
                  </span>
                </td>
                <td class="px-4 py-3">
                  <span
                    v-if="!file.isUsed"
                    class="text-xs px-2 py-1 rounded-full bg-orange-100 text-orange-700 dark:bg-orange-900/30 dark:text-orange-400"
                  >
                    未使用
                  </span>
                  <span
                    v-else
                    class="text-xs px-2 py-1 rounded-full bg-green-100 text-green-700 dark:bg-green-900/30 dark:text-green-400"
                  >
                    已使用
                  </span>
                </td>
                <td class="px-4 py-3">
                  <span
                    class="text-xs px-2 py-1 rounded-full"
                    :class="file.isS3 ? 'bg-cyan-100 text-cyan-700 dark:bg-cyan-900/30 dark:text-cyan-400' : 'bg-gray-100 text-gray-700 dark:bg-gray-700 dark:text-gray-400'"
                  >
                    {{ file.isS3 ? 'S3' : '本地' }}
                  </span>
                </td>
                <td class="px-4 py-3 text-right">
                  <div class="flex items-center justify-end">
                    <UButton
                      size="xs"
                      color="red"
                      variant="ghost"
                      icon="i-solar-trash-bin-trash-bold-duotone"
                      @click="confirmDeleteFile(file)"
                    />
                  </div>
                </td>
              </tr>
            </tbody>
          </table>
        </div>

        <!-- 移动端卡片视图 -->
        <div v-if="currentPageFiles.length > 0" class="md:hidden space-y-3">
          <div
            v-for="(file, index) in currentPageFiles"
            :key="file.url"
            class="bg-gray-50 dark:bg-gray-800/50 rounded-lg p-3 flex items-center gap-3"
          >
            <div class="w-14 h-14 rounded-lg overflow-hidden bg-gray-100 dark:bg-gray-700 flex items-center justify-center cursor-pointer shrink-0" @click="previewFile(file)">
              <img
                v-if="isImage(file.name)"
                :src="file.url"
                :alt="file.name"
                class="w-full h-full object-cover"
              />
              <UIcon v-else-if="isVideo(file.name)" name="i-solar-video-bold-duotone" class="w-6 h-6 text-blue-500" />
              <UIcon v-else-if="isAudio(file.name)" name="i-solar-music-note-bold-duotone" class="w-6 h-6 text-purple-500" />
              <UIcon v-else name="i-solar-document-text-bold-duotone" class="w-6 h-6 text-gray-400" />
            </div>
            <div class="flex-1 min-w-0">
              <p class="text-sm text-gray-900 dark:text-white truncate" :title="file.name">{{ file.name }}</p>
              <div class="flex items-center gap-2 mt-1">
                <span class="text-xs px-2 py-0.5 rounded-full" :class="getFileTypeClass(file.name)">
                  {{ getFileTypeLabel(file.name) }}
                </span>
              </div>
            </div>
            <UButton
              size="xs"
              color="red"
              variant="ghost"
              icon="i-solar-trash-bin-trash-bold-duotone"
              @click="confirmDeleteFile(file)"
            />
          </div>
        </div>

        <div v-else-if="loading" class="space-y-3 p-4">
          <USkeleton v-for="i in 5" :key="i" class="h-24 w-full" />
        </div>

        <div v-else class="py-16 text-center">
          <UIcon name="i-solar-folder-bold-duotone" class="w-12 h-12 mx-auto mb-3 text-gray-300 dark:text-gray-600" />
          <p class="text-gray-500 dark:text-gray-400">暂无文件数据</p>
        </div>
      </div>
    </div>

    <div v-if="hasNext && currentPageFiles.length > 0" class="text-center py-4">
      <UButton :loading="loadingMore" variant="ghost" size="sm" @click="loadMore">
        加载更多
      </UButton>
    </div>
    <div v-else-if="currentPageFiles.length > 0" class="text-center py-4 text-xs text-gray-400">
      已经到底啦
    </div>

    <!-- 预览弹窗 -->
    <UModal v-model="showPreviewModal">
      <div class="max-w-3xl max-h-[80vh] overflow-hidden p-6 sm:p-8">
        <img
          v-if="previewTarget && isImage(previewTarget.name)"
          :src="previewTarget.url"
          :alt="previewTarget.name"
          class="max-w-full max-h-[60vh] mx-auto object-contain"
        />
        <div
          v-else-if="previewTarget && isVideo(previewTarget.name)"
          class="flex items-center justify-center bg-gray-900 rounded-lg p-8"
        >
          <video
            :src="previewTarget.url"
            controls
            class="max-w-full max-h-[60vh]"
          />
        </div>
        <div
          v-else-if="previewTarget && isAudio(previewTarget.name)"
          class="flex items-center justify-center bg-gray-100 dark:bg-gray-800 rounded-lg p-8"
        >
          <audio
            :src="previewTarget.url"
            controls
            class="w-full"
          />
        </div>
        <div v-else-if="previewTarget" class="text-center py-8">
          <UIcon name="i-solar-document-text-bold-duotone" class="w-16 h-16 mx-auto text-gray-400" />
          <p class="text-sm text-gray-600 dark:text-gray-400 mt-3">{{ previewTarget.name }}</p>
        </div>
        <div v-if="previewTarget" class="mt-4 text-center text-sm text-gray-500">
          <p class="truncate">{{ previewTarget.url }}</p>
        </div>
      </div>
    </UModal>

    <!-- 清理确认弹窗 -->
    <UModal v-model="showCleanModal" class="max-w-md">
      <div class="p-4 sm:p-5">
        <div class="flex items-center space-x-3 pb-4 mb-4 border-b border-gray-100 dark:border-gray-800">
          <div class="w-10 h-10 rounded-full bg-red-50 dark:bg-red-900/20 flex items-center justify-center flex-shrink-0">
            <UIcon name="i-solar-trash-bin-trash-bold-duotone" class="w-5 h-5 text-red-500 dark:text-red-400" />
          </div>
          <div>
            <h3 class="text-base font-semibold text-gray-900 dark:text-white">清理未使用文件</h3>
            <p class="text-xs text-gray-500 dark:text-gray-400 mt-0.5">此操作不可逆</p>
          </div>
        </div>

        <div class="mb-6">
          <p class="text-sm text-gray-700 dark:text-gray-300 leading-relaxed">
            确定要清理所有未使用的文件吗？文件将移动到 <code class="bg-gray-100 dark:bg-gray-700 px-1.5 py-0.5 rounded text-xs">{uploadDir}/removed</code> 目录下。
          </p>
        </div>

        <div class="flex justify-end space-x-2">
          <UButton
            color="gray"
            variant="ghost"
            size="sm"
            @click="showCleanModal = false"
            :disabled="cleaning"
            class="px-4"
          >
            取消
          </UButton>
          <UButton
            :loading="cleaning"
            color="red"
            variant="solid"
            size="sm"
            @click="doCleanUnused"
            class="px-5 bg-red-600 hover:bg-red-700 text-white font-medium shadow-sm"
          >
            {{ cleaning ? '清理中...' : '确认' }}
          </UButton>
        </div>
      </div>
    </UModal>

    <!-- 删除确认弹窗 -->
    <UModal v-model="showDeleteModal" class="max-w-md">
      <div class="p-4 sm:p-5">
        <div class="flex items-center space-x-3 pb-4 mb-4 border-b border-gray-100 dark:border-gray-800">
          <div class="w-10 h-10 rounded-full bg-red-50 dark:bg-red-900/20 flex items-center justify-center flex-shrink-0">
            <UIcon name="i-solar-trash-bin-trash-bold-duotone" class="w-5 h-5 text-red-500 dark:text-red-400" />
          </div>
          <div>
            <h3 class="text-base font-semibold text-gray-900 dark:text-white">删除文件</h3>
            <p class="text-xs text-gray-500 dark:text-gray-400 mt-0.5">此操作不可逆</p>
          </div>
        </div>

        <div class="mb-6">
          <p class="text-sm text-gray-700 dark:text-gray-300 leading-relaxed mb-3">
            确定要删除文件吗？
          </p>
          
          <div class="bg-gray-50 dark:bg-gray-800 rounded-lg p-2.5 mb-3">
            <p class="text-xs font-medium text-gray-900 dark:text-white truncate" :title="deleteTarget?.name">
              {{ deleteTarget?.name }}
            </p>
          </div>
          
          <p v-if="deleteTarget?.isUsed" class="text-xs text-red-600 dark:text-red-400 bg-red-50 dark:bg-red-900/10 rounded-lg p-2.5 mb-3">
            <strong class="font-medium">警告：</strong>
            此文件正在被使用，删除可能会导致相关动态无法正常显示。
          </p>
          
          <p class="text-xs text-gray-500 dark:text-gray-400 bg-gray-50 dark:bg-gray-800 rounded-lg p-2.5">
            <UIcon name="i-solar-information-circle-bold-duotone" class="w-3.5 h-3.5 inline mr-0.5" />
            文件将移动到 <code class="bg-gray-200 dark:bg-gray-700 px-1 py-0.5 rounded text-[10px]">{uploadDir}/removed</code> 目录下，可手动删除以释放磁盘空间。
          </p>
        </div>

        <div class="flex justify-end space-x-2">
          <UButton
            color="gray"
            variant="ghost"
            size="sm"
            @click="showDeleteModal = false"
            :disabled="deleting"
            class="px-4"
          >
            取消
          </UButton>
          <UButton
            :loading="deleting"
            color="red"
            variant="solid"
            size="sm"
            @click="doDeleteFile"
            class="px-5 bg-red-600 hover:bg-red-700 text-white font-medium shadow-sm"
          >
            {{ deleting ? '删除中...' : '确认' }}
          </UButton>
        </div>
      </div>
    </UModal>
  </div>
</template>

<script setup lang="ts">
import type { FileItem } from '~/types';
import { toast } from 'vue-sonner';
import { watch } from 'vue';

definePageMeta({
  layout: 'admin',
});

const sysConfig = useState('sysConfig');

// 状态
const loading = ref(false);
const cleaning = ref(false);
const deleting = ref(false);
const state = reactive({
  page: 1,
  size: 15,
  keyword: '',
  type: 'all',
})

const showPreviewModal = ref(false)
const showCleanModal = ref(false)
const showDeleteModal = ref(false)
const previewTarget = ref<FileItem | null>(null)
const deleteTarget = ref<FileItem | null>(null)

// 文件相关
const allFiles = ref<FileItem[]>([])
const loadingMore = ref(false)

// 统计
const stats = ref({
  totalFiles: 0,
  usedFiles: 0,
  unusedFiles: 0,
})

// 筛选选项
const filterOptions = [
  { label: '全部', value: 'all' },
  { label: '图片', value: 'image' },
  { label: '视频', value: 'video' },
  { label: '音频', value: 'audio' },
  { label: '其他', value: 'other' },
  { label: '未使用', value: 'unused' },
]

// 计算属性
const filteredFiles = computed(() => {
  let result = [...allFiles.value];

  // 搜索
  if (state.keyword) {
    const search = state.keyword.toLowerCase();
    result = result.filter(f => f.name.toLowerCase().includes(search));
  }

  // 类型筛选
  if (state.type === 'image') {
    result = result.filter(f => isImage(f.name));
  } else if (state.type === 'video') {
    result = result.filter(f => isVideo(f.name));
  } else if (state.type === 'audio') {
    result = result.filter(f => isAudio(f.name));
  } else if (state.type === 'other') {
    result = result.filter(f => !isImage(f.name) && !isVideo(f.name) && !isAudio(f.name));
  } else if (state.type === 'unused') {
    result = result.filter(f => !f.isUsed);
  }

  return result;
});

// 分页计算
const currentPageFiles = computed(() => {
  const start = (state.page - 1) * state.size;
  const end = state.page * state.size;
  return filteredFiles.value.slice(0, end);
});

const hasNext = computed(() => {
  return currentPageFiles.value.length < filteredFiles.value.length;
});

const total = computed(() => filteredFiles.value.length);

// 监听筛选变化，重置页码
watch(() => [state.keyword, state.type], () => {
  state.page = 1;
});

// 工具函数
const isImage = (name: string) => {
  const ext = name.split('.').pop()?.toLowerCase();
  return ['jpg', 'jpeg', 'png', 'gif', 'webp', 'svg', 'bmp', 'ico'].includes(ext || '');
};

const isVideo = (name: string) => {
  const ext = name.split('.').pop()?.toLowerCase();
  return ['mp4', 'webm', 'avi', 'mov', 'wmv', 'flv', 'mkv'].includes(ext || '');
};

const isAudio = (name: string) => {
  const ext = name.split('.').pop()?.toLowerCase();
  return ['mp3', 'wav', 'ogg', 'flac', 'aac', 'm4a'].includes(ext || '');
};

const getFileTypeLabel = (name: string) => {
  if (isImage(name)) return '图片';
  if (isVideo(name)) return '视频';
  if (isAudio(name)) return '音频';
  return '其他';
};

const getFileTypeClass = (name: string) => {
  if (isImage(name)) return 'bg-pink-100 text-pink-700 dark:bg-pink-900/30 dark:text-pink-400';
  if (isVideo(name)) return 'bg-blue-100 text-blue-700 dark:bg-blue-900/30 dark:text-blue-400';
  if (isAudio(name)) return 'bg-purple-100 text-purple-700 dark:bg-purple-900/30 dark:text-purple-400';
  return 'bg-gray-100 text-gray-700 dark:bg-gray-700 dark:text-gray-400';
};

// 文件操作
const previewFile = (file: FileItem) => {
  previewTarget.value = file;
  showPreviewModal.value = true;
};

const confirmDeleteFile = (file: FileItem) => {
  deleteTarget.value = file;
  showDeleteModal.value = true;
};

const doDeleteFile = async () => {
  if (!deleteTarget.value) return;

  deleting.value = true;
  try {
    await useMyFetch('/file/delete', {
      url: deleteTarget.value.url,
    }, 'POST');
    toast.success('文件已删除');
    showDeleteModal.value = false;
    await loadFileStats();
  } catch (err) {
    toast.error('删除失败，请重试');
  } finally {
    deleting.value = false;
  }
};

// 统计和清理
const confirmCleanUnused = () => {
  if (stats.value.unusedFiles === 0) {
    toast.info('没有可清理的文件');
    return;
  }
  showCleanModal.value = true;
};

const doCleanUnused = async () => {
  cleaning.value = true;
  try {
    const res = await useMyFetch<{ num: number }>('/file/clean', null, 'POST');
    toast.success(`成功清理 ${res?.num || 0} 个未使用的文件`);
    showCleanModal.value = false;
    await loadFileStats();
  } catch (err) {
    toast.error('清理失败，请重试');
  } finally {
    cleaning.value = false;
  }
};

const loadFileStats = async () => {
  state.page = 1
  loading.value = true
  try {
    const res = await useMyFetch<{
      files: FileItem[];
      totalFiles: number;
      usedFiles: number;
      unusedFiles: number;
    }>('/file/list');
    if (res) {
      allFiles.value = res.files || [];
      stats.value.totalFiles = res.totalFiles || 0;
      stats.value.usedFiles = res.usedFiles || 0;
      stats.value.unusedFiles = res.unusedFiles || 0;
    }
  } finally {
    loading.value = false;
  }
};

const handleSearch = () => {
  state.page = 1;
};

const clearSearch = () => {
  state.keyword = '';
  state.page = 1;
};

const loadMore = async () => {
  if (loadingMore.value) return;
  loadingMore.value = true;
  try {
    state.page++;
  } finally {
    loadingMore.value = false;
  }
};

onMounted(() => {
  loadFileStats();
});
</script>
