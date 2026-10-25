<template>
  <div class="p-4 space-y-4">
    <AdminHeader title="文件" searchable v-model:keyword="state.keyword" />

    <div class="bg-white dark:bg-[#2A2A2A] rounded-xl shadow-sm overflow-hidden">
      <div class="px-3 sm:px-4 py-2.5 border-b border-black/5 dark:border-white/10 flex flex-wrap items-center justify-between gap-x-2 gap-y-1.5">
        <div class="inline-flex items-center rounded-full border border-gray-200 dark:border-white/10 p-0.5 max-w-full">
          <div class="relative shrink-0">
            <button
              class="flex items-center gap-1 pl-2.5 pr-2 py-1 rounded-full text-xs text-gray-600 dark:text-gray-300 hover:bg-black/5 dark:hover:bg-white/10 transition-colors whitespace-nowrap"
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
            清理文件
          </button>
          <div class="w-px h-4 bg-gray-200 dark:bg-white/10 mx-1 shrink-0"></div>
          <button
            class="flex items-center gap-1 px-2.5 py-1 rounded-full text-xs text-gray-600 dark:text-gray-300 hover:bg-black/5 dark:hover:bg-white/10 transition-colors whitespace-nowrap shrink-0"
            @click="openRecycle"
          >
            <UIcon name="i-carbon-trash-can" class="w-3.5 h-3.5" />
            回收站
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
              :src="file.isS3 ? file.url : getThumbUrl(file.url)"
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
            <p class="text-sm text-gray-900 dark:text-white truncate" :title="file.originalName || file.name">
              {{ file.originalName || file.name.split('/').pop() }}
            </p>
            <div class="flex items-center gap-0.5 flex-shrink-0">
              <UTooltip text="打开文件">
                <a :href="file.url" target="_blank" rel="noopener" class="inline-flex">
                  <UButton size="xs" color="gray" variant="ghost" icon="i-carbon-launch" />
                </a>
              </UTooltip>
                <UTooltip v-if="!file.isS3" text="删除文件">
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

    <Confirm
      v-model="showCleanModal"
      title="清理未使用文件"
      confirm-text="清理"
      :loading="cleaning"
      @confirm="doCleanUnused"
    >
      <template #message>
        确定清理吗？可在回收站中恢复。
      </template>
    </Confirm>

    <Confirm
      v-model="showDeleteModal"
      title="删除文件"
      :loading="deleting"
      @confirm="doDeleteFile"
    >
      <template #message>确定要删除这个文件吗？文件将移入回收站，可在回收站中恢复或彻底删除。</template>
      <p v-if="deleteTarget?.isUsed" class="mt-2 text-xs text-red-500 dark:text-red-400">
        警告：删除可能导致相关动态显示异常！
      </p>
    </Confirm>

    <USlideover v-model="showRecycleModal" :ui="drawerUi">
      <div class="h-full flex flex-col">
        <div class="shrink-0 flex items-center justify-between px-4 py-3 border-b border-black/5 dark:border-white/10 bg-white dark:bg-[#2A2A2A]">
          <div class="flex items-center gap-2">
            <UIcon
              name="i-carbon-chevron-left"
              class="w-5 h-5 text-gray-500 dark:text-gray-400 cursor-pointer hover:text-gray-700 dark:hover:text-gray-200"
              @click="showRecycleModal = false"
            />
            <span class="text-sm font-medium text-gray-900 dark:text-white">回收站</span>
            <span class="text-xs text-gray-400 dark:text-gray-500 pt-1">共 {{ recycleFiles.length }} 个</span>
          </div>
          <div ref="recycleMenuRef" class="relative flex items-center">
            <UIcon
              name="i-weui-more-filled"
              class="w-5 h-5 text-gray-500 dark:text-gray-400 cursor-pointer hover:text-gray-700 dark:hover:text-gray-200"
              @click="recycleMenuOpen = !recycleMenuOpen"
            />
            <div
              v-if="recycleMenuOpen"
              class="absolute top-full right-0 mt-2 w-36 bg-white dark:bg-[#242424] rounded-xl shadow-xl z-[160] p-2 space-y-1 border border-black/5 dark:border-white/10"
            >
              <button
                class="w-full px-4 py-2.5 rounded-lg text-left text-[15px] text-gray-700 dark:text-gray-200 hover:bg-gray-100 dark:hover:bg-[#2C2C2C] flex items-center gap-2.5 disabled:opacity-50 disabled:cursor-not-allowed"
                :disabled="recycleFiles.length === 0 || restoringAll"
                @click="recycleMenuOpen = false; doRestoreAll()"
              >
                <UIcon name="i-carbon-undo" class="w-5 h-5" />
                <span>{{ restoringAll ? '恢复中…' : '全部恢复' }}</span>
              </button>
              <button
                class="w-full px-4 py-2.5 rounded-lg text-left text-[15px] text-red-500 hover:bg-red-50 dark:hover:bg-red-500/10 flex items-center gap-2.5 disabled:opacity-50 disabled:cursor-not-allowed"
                :disabled="recycleFiles.length === 0"
                @click="recycleMenuOpen = false; showClearRecycleModal = true"
              >
                <UIcon name="i-carbon-trash-can" class="w-5 h-5" />
                <span>清空</span>
              </button>
            </div>
          </div>
        </div>

        <div class="flex-1 min-h-0 overflow-y-auto divide-y divide-black/5 dark:divide-white/10">
          <div v-if="recycleLoading" class="p-4 space-y-3">
            <USkeleton v-for="i in 3" :key="i" class="h-12 w-full" />
          </div>
          <div v-else-if="recycleFiles.length === 0" class="py-14 text-center">
            <UIcon name="i-carbon-checkmark-outline" class="w-10 h-10 mx-auto text-gray-300 dark:text-gray-600" />
            <p class="text-sm text-gray-500 dark:text-gray-400 mt-2">回收站是空的</p>
          </div>
          <div v-else>
            <div
              v-for="file in recycleFiles"
              :key="file.path"
              class="flex items-center gap-3 px-4 py-2.5 hover:bg-[#F0F0F0] dark:hover:bg-white/5 transition-colors"
            >
              <div class="w-9 h-9 rounded-lg bg-gray-100 dark:bg-white/5 flex items-center justify-center shrink-0">
                <UIcon :name="getFileIcon(file.name)" class="w-4 h-4 text-gray-400" />
              </div>
              <div class="flex-1 min-w-0">
                <p class="text-sm text-gray-900 dark:text-white truncate" :title="file.path">{{ file.name }}</p>
                <div class="flex items-center gap-2 flex-wrap mt-0.5 text-xs text-gray-400 dark:text-gray-500">
                  <span
                    v-if="file.isUsed"
                    class="text-[10px] px-1.5 py-0.5 rounded-full bg-red-100 text-red-700 dark:bg-red-900/30 dark:text-red-400"
                  >
                    仍被引用
                  </span>
                  <span>{{ file.modTime ? $dayjs(file.modTime).format('YYYY-MM-DD HH:mm') : '-' }}</span>
                  <span>{{ formatSize(file.size) }}</span>
                </div>
              </div>
              <UButton
                size="xs"
                variant="soft"
                icon="i-carbon-undo"
                :loading="restoringPath === file.path"
                :disabled="restoringPath !== ''"
                @click="doRestore(file)"
              >
                恢复
              </UButton>
            </div>
          </div>
        </div>

        <div class="shrink-0 px-4 py-2.5 border-t border-black/5 dark:border-white/10 text-xs text-gray-400 dark:text-gray-500 text-center">
          注意：清空回收站后文件将永久删除，无法恢复。
        </div>
      </div>
    </USlideover>

    <Confirm
      v-model="showClearRecycleModal"
      title="清空回收站"
      confirm-text="清空"
      :loading="clearing"
      @confirm="doClearRecycle"
    >
      <template #message>
        确定要清空回收站吗？其中 {{ recycleFiles.length }} 个文件将被永久删除，无法恢复！
      </template>
    </Confirm>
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
const drawerUi = {
  width: 'w-screen max-w-md',
  overlay: {
    base: 'fixed inset-0 bg-gray-900/50 backdrop-blur-sm',
  },
  background: 'bg-white dark:bg-[#2A2A2A]',
  ring: '',
  rounded: '',
  shadow: 'shadow-xl',
  padding: 'p-0',
  margin: '',
  height: 'h-screen',
}
const showCleanModal = ref(false)
const showDeleteModal = ref(false)
const showRecycleModal = ref(false)
const showClearRecycleModal = ref(false)
const previewTarget = ref<FileItem | null>(null)
const deleteTarget = ref<FileItem | null>(null)

interface RecycleItem {
  path: string
  name: string
  size: number
  modTime?: string
  isUsed: boolean
  refType?: string
  refId?: number
  refTitle?: string
  refSlug?: string
}

const recycleLoading = ref(false)
const clearing = ref(false)
const restoringPath = ref('')
const restoringAll = ref(false)
const recycleFiles = ref<RecycleItem[]>([])
const recycleMenuOpen = ref(false)
const recycleMenuRef = ref<HTMLElement | null>(null)
onClickOutside(recycleMenuRef, () => { recycleMenuOpen.value = false })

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
    result = result.filter(f =>
      f.name.toLowerCase().includes(search) ||
      (f.originalName || '').toLowerCase().includes(search)
    );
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

const loadRecycle = async () => {
  recycleLoading.value = true
  try {
    const res = await useMyFetch<{
      files: RecycleItem[];
      total: number;
    }>('/file/recycle/list', null, 'POST');
    recycleFiles.value = res?.files || [];
  } catch (err) {
    toast.error('获取回收站列表失败');
  } finally {
    recycleLoading.value = false;
  }
};

const openRecycle = () => {
  showRecycleModal.value = true;
  loadRecycle();
};

const doRestore = async (file: RecycleItem) => {
  restoringPath.value = file.path;
  try {
    const res = await useMyFetch<{ num: number }>('/file/recycle/restore', {
      paths: [file.path],
    }, 'POST');
    toast.success(`文件已恢复到原位置`);
    recycleFiles.value = recycleFiles.value.filter(f => f.path !== file.path);
    await loadFileStats();
  } catch (err) {
    toast.error('恢复失败，请重试');
  } finally {
    restoringPath.value = '';
  }
};

const doRestoreAll = async () => {
  restoringAll.value = true;
  try {
    const paths = recycleFiles.value.map(f => f.path);
    const res = await useMyFetch<{ num: number }>('/file/recycle/restore', {
      paths,
    }, 'POST');
    toast.success(`已恢复 ${res?.num || 0} 个文件`);
    recycleFiles.value = [];
    await loadFileStats();
  } catch (err) {
    toast.error('恢复失败，请重试');
  } finally {
    restoringAll.value = false;
  }
};

const doClearRecycle = async () => {
  clearing.value = true;
  try {
    await useMyFetch('/file/recycle/clear', null, 'POST');
    toast.success('回收站已清空');
    showClearRecycleModal.value = false;
    recycleFiles.value = [];
    await loadFileStats();
  } catch (err) {
    toast.error('清空失败，请重试');
  } finally {
    clearing.value = false;
  }
};

const formatSize = (size: number) => {
  if (!size) return '0 B';
  const units = ['B', 'KB', 'MB', 'GB'];
  let i = 0;
  let v = size;
  while (v >= 1024 && i < units.length - 1) {
    v /= 1024;
    i++;
  }
  return `${v.toFixed(v >= 100 || i === 0 ? 0 : 1)} ${units[i]}`;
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
