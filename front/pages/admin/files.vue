<template>
  <div class="p-4 space-y-4">
    <AdminHeader title="文件" searchable v-model:keyword="state.keyword" />

    <div class="bg-white dark:bg-[#2A2A2A] rounded-xl shadow-sm overflow-hidden">
      <div class="px-4 py-2.5 border-b border-black/5 dark:border-white/10 flex items-center justify-between gap-2">
        <div class="inline-flex items-center rounded-full border border-gray-200 dark:border-white/10 p-0.5">
          <div class="relative">
            <button
              class="flex items-center gap-1 pl-2.5 pr-2 py-1 rounded-full text-xs text-gray-600 dark:text-gray-300 hover:bg-black/5 dark:hover:bg-white/10 transition-colors"
              @click="typeMenuOpen = !typeMenuOpen"
            >
              {{ currentTypeLabel }}
              <UIcon name="i-heroicons-chevron-down-20-solid" :class="['w-3 h-3 text-gray-400 transition-transform', typeMenuOpen && 'rotate-180']" />
            </button>
            <div
              v-show="typeMenuOpen"
              class="absolute left-0 top-full mt-2 w-32 bg-white dark:bg-[#2A2A2A] rounded-xl shadow-lg border border-black/5 dark:border-white/10 py-1.5 z-30"
            >
              <button
                v-for="opt in filterOptions"
                :key="opt.value"
                class="w-full flex items-center justify-between px-3 py-1.5 text-xs text-gray-600 dark:text-gray-300 hover:bg-[#F0F0F0] dark:hover:bg-white/5 transition-colors"
                @click="selectType(opt.value)"
              >
                <span :class="state.type === opt.value ? 'text-[#07C160] font-medium' : ''">{{ opt.label }}</span>
                <UIcon v-if="state.type === opt.value" name="i-carbon-checkmark" class="w-3.5 h-3.5 text-[#07C160]" />
              </button>
            </div>
          </div>
          <div class="w-px h-4 bg-gray-200 dark:bg-white/10 mx-1 shrink-0"></div>
          <button
            class="flex items-center gap-1 px-2.5 py-1 rounded-full text-xs text-red-500 hover:bg-red-50 dark:hover:bg-red-500/10 transition-colors whitespace-nowrap shrink-0"
            :disabled="cleaning"
            @click="confirmCleanUnused"
          >
            <UIcon name="i-carbon-clean" :class="['w-3.5 h-3.5', cleaning && 'animate-spin']" />
            清理未使用文件
          </button>
        </div>
        <span class="text-xs text-gray-400 dark:text-gray-500 shrink-0">共 {{ total }} 个</span>
      </div>

      <div v-if="currentPageFiles.length > 0" class="divide-y divide-black/5 dark:divide-white/10">
        <div
          v-for="file in currentPageFiles"
          :key="file.url"
          class="flex items-start gap-3 px-4 py-2.5 hover:bg-[#F0F0F0] dark:hover:bg-white/5 transition-colors"
        >
          <div
            class="relative w-12 h-12 rounded-lg overflow-hidden bg-gray-100 dark:bg-white/5 flex-shrink-0 cursor-pointer"
            @click="previewFile(file)"
          >
            <img
              v-if="isImage(file.name)"
              :src="getThumbUrl(file.url)"
              :alt="file.name"
              class="w-full h-full object-cover"
              @error="handleThumbError($event, file.url)"
            />
            <div v-else class="w-full h-full flex items-center justify-center">
              <UIcon :name="getFileIcon(file.name)" class="w-6 h-6 text-gray-400" />
            </div>
            <span class="absolute bottom-0 right-0 text-[10px] px-1 py-0.5 rounded-tl bg-black/50 text-white">
              {{ getFileTypeLabel(file.name) }}
            </span>
          </div>

          <div class="flex-1 min-w-0">
            <div class="flex items-start justify-between gap-2">
              <p class="text-sm text-gray-900 dark:text-white truncate" :title="file.name">{{ file.name }}</p>
              <div class="flex items-center gap-0.5 flex-shrink-0">
                <UTooltip text="打开文件">
                  <UButton
                    size="xs"
                    color="gray"
                    variant="ghost"
                    icon="i-carbon-launch"
                    :href="file.url"
                    target="_blank"
                  />
                </UTooltip>
                <UTooltip text="删除文件">
                  <UButton
                    size="xs"
                    color="red"
                    variant="ghost"
                    icon="i-weui-delete-outlined"
                    @click="confirmDeleteFile(file)"
                  />
                </UTooltip>
              </div>
            </div>
            <div class="flex items-center gap-2 flex-wrap mt-1 text-xs text-gray-400 dark:text-gray-500">
              <span
                v-if="!file.isUsed"
                class="text-[10px] px-1.5 py-0.5 rounded-full bg-orange-100 text-orange-700 dark:bg-orange-900/30 dark:text-orange-400"
              >
                未使用
              </span>
              <span v-if="file.uploader">{{ file.uploader }}</span>
              <span>{{ file.createdAt ? $dayjs(file.createdAt).format('YYYY-MM-DD') : '-' }}</span>
            </div>
            <div v-if="file.refType === 'project' || (file.refId && file.refType)" class="mt-0.5 text-xs truncate">
              <span class="text-gray-400 dark:text-gray-500">关联：</span>
              <a
                v-if="(file.refType === 'project' || file.refType === 'friend') && file.refUrl"
                :href="file.refUrl"
                target="_blank"
                class="text-[#576b95] hover:underline"
                :title="displayRefTitle(file)"
              >
                {{ displayRefTitle(file) }}
              </a>
              <span
                v-else-if="file.refType === 'project' || file.refType === 'friend'"
                class="text-gray-600 dark:text-gray-300"
                :title="displayRefTitle(file)"
              >
                {{ displayRefTitle(file) }}
              </span>
              <NuxtLink
                v-else-if="file.refId && file.refType"
                :to="file.refType === 'page' ? `/${file.refSlug}` : `/memo/${file.refId}`"
                class="text-[#576b95] hover:underline"
                :title="displayRefTitle(file)"
              >
                {{ displayRefTitle(file) }}
              </NuxtLink>
            </div>
          </div>
        </div>
      </div>

      <div v-else-if="loading" class="space-y-3 p-4">
        <USkeleton v-for="i in 5" :key="i" class="h-16 w-full" />
      </div>

      <div v-else class="py-16 text-center">
        <UIcon name="i-carbon-folder" class="w-12 h-12 mx-auto mb-3 text-gray-300 dark:text-gray-600" />
        <p class="text-gray-500 dark:text-gray-400">暂无文件数据</p>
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

    <UModal v-model="showPreviewModal">
      <div class="max-w-md w-full max-h-[80vh] overflow-hidden p-5">
        <img
          v-if="previewTarget && isImage(previewTarget.name)"
          :src="previewTarget.url"
          :alt="previewTarget.name"
          class="max-w-full max-h-[60vh] mx-auto object-contain rounded-lg"
        />
        <div
          v-else-if="previewTarget && isVideo(previewTarget.name)"
          class="flex items-center justify-center bg-gray-900 rounded-lg p-6"
        >
          <video
            :src="previewTarget.url"
            controls
            class="max-w-full max-h-[60vh]"
          />
        </div>
        <div
          v-else-if="previewTarget && isAudio(previewTarget.name)"
          class="flex items-center justify-center bg-gray-100 dark:bg-white/5 rounded-lg p-6"
        >
          <audio
            :src="previewTarget.url"
            controls
            class="w-full"
          />
        </div>
        <div v-else-if="previewTarget" class="text-center py-8">
          <UIcon name="i-carbon-document" class="w-14 h-14 mx-auto text-gray-400" />
          <p class="text-sm text-gray-600 dark:text-gray-400 mt-3">{{ previewTarget.name }}</p>
        </div>
        <div v-if="previewTarget" class="mt-4 text-center text-xs text-gray-500 dark:text-gray-400">
          <p class="truncate">{{ previewTarget.url }}</p>
        </div>
      </div>
    </UModal>

    <UModal v-model="showCleanModal" class="max-w-md">
      <div class="p-5">
        <div class="flex items-center space-x-3 pb-4 mb-4 border-b border-black/5 dark:border-white/10">
          <div class="w-10 h-10 rounded-full bg-red-50 dark:bg-red-900/20 flex items-center justify-center flex-shrink-0">
            <UIcon name="i-weui-delete-outlined" class="w-5 h-5 text-red-500 dark:text-red-400" />
          </div>
          <div>
            <h3 class="text-base font-semibold text-gray-900 dark:text-white">清理未使用文件</h3>
            <p class="text-xs text-gray-500 dark:text-gray-400 mt-0.5">此操作不可逆</p>
          </div>
        </div>

        <div class="mb-6">
          <p class="text-sm text-gray-700 dark:text-gray-300 leading-relaxed">
            确定要清理所有未使用的文件吗？文件将移动到 <code class="bg-gray-100 dark:bg-white/5 px-1.5 py-0.5 rounded text-xs">{uploadDir}/removed</code> 目录下。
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

    <UModal v-model="showDeleteModal" class="max-w-md">
      <div class="p-5">
        <div class="flex items-center space-x-3 pb-4 mb-4 border-b border-black/5 dark:border-white/10">
          <div class="w-10 h-10 rounded-full bg-red-50 dark:bg-red-900/20 flex items-center justify-center flex-shrink-0">
            <UIcon name="i-weui-delete-outlined" class="w-5 h-5 text-red-500 dark:text-red-400" />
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

          <div class="bg-gray-50 dark:bg-white/5 rounded-lg p-2.5 mb-3">
            <p class="text-xs font-medium text-gray-900 dark:text-white truncate" :title="deleteTarget?.name">
              {{ deleteTarget?.name }}
            </p>
          </div>

          <p v-if="deleteTarget?.isUsed" class="text-xs text-red-600 dark:text-red-400 bg-red-50 dark:bg-red-900/10 rounded-lg p-2.5 mb-3">
            <strong class="font-medium">警告：</strong>
            此文件正在被使用，删除可能会导致相关动态无法正常显示。
          </p>

          <p class="text-xs text-gray-500 dark:text-gray-400 bg-gray-50 dark:bg-white/5 rounded-lg p-2.5">
            <UIcon name="i-carbon-information" class="w-3.5 h-3.5 inline mr-0.5" />
            文件将移动到 <code class="bg-gray-200 dark:bg-white/10 px-1 py-0.5 rounded text-[10px]">{uploadDir}/removed</code> 目录下，可手动删除以释放磁盘空间。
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

const sysConfig = useState('sysConfig');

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

const allFiles = ref<FileItem[]>([])
const loadingMore = ref(false)

const stats = ref({
  unusedFiles: 0,
})

const filterOptions = [
  { label: '全部', value: 'all' },
  { label: '图片', value: 'image' },
  { label: '视频', value: 'video' },
  { label: '音频', value: 'audio' },
  { label: '其他', value: 'other' },
  { label: '未使用', value: 'unused' },
]

const typeMenuOpen = ref(false)

const currentTypeLabel = computed(() => filterOptions.find(o => o.value === state.type)?.label || '全部')

const selectType = (value: string) => {
  state.type = value
  typeMenuOpen.value = false
}

const filteredFiles = computed(() => {
  let result = [...allFiles.value];

  if (state.keyword) {
    const search = state.keyword.toLowerCase();
    result = result.filter(f => f.name.toLowerCase().includes(search));
  }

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

const currentPageFiles = computed(() => {
  const start = (state.page - 1) * state.size;
  const end = state.page * state.size;
  return filteredFiles.value.slice(0, end);
});

const hasNext = computed(() => {
  return currentPageFiles.value.length < filteredFiles.value.length;
});

const total = computed(() => filteredFiles.value.length);

watch(() => [state.keyword, state.type], () => {
  state.page = 1;
});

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

const getFileIcon = (name: string) => {
  if (isImage(name)) return 'i-carbon-image';
  if (isVideo(name)) return 'i-carbon-video';
  if (isAudio(name)) return 'i-carbon-music';
  return 'i-carbon-document';
};

const getThumbUrl = (url: string) => {
  const lastDot = url.lastIndexOf('.');
  if (lastDot === -1) return `${url}_thumb`;
  return `${url.slice(0, lastDot)}_thumb${url.slice(lastDot)}`;
};

const handleThumbError = (event: Event, originalUrl: string) => {
  const img = event.target as HTMLImageElement;
  if (img && img.src !== originalUrl) {
    img.src = originalUrl;
  }
};

const truncate = (str: string, len: number) => {
  if (!str) return '';
  const plain = str.replace(/\s+/g, ' ').trim();
  return plain.length > len ? plain.slice(0, len) + '…' : plain;
};

const displayRefTitle = (file: FileItem) => {
  if (file.refTitle) return file.refTitle;
  if (file.refContent) return truncate(file.refContent, 30);
  if (file.refType === 'page') return '无标题页面';
  if (file.refType === 'project') return '未命名项目';
  if (file.refType === 'friend') return '未命名友链';
  return '无标题动态';
};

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
      unusedFiles: number;
    }>('/file/list');
    if (res) {
      allFiles.value = res.files || [];
      stats.value.unusedFiles = res.unusedFiles || 0;
    }
  } finally {
    loading.value = false;
  }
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
