<template>
  <div class="space-y-4">
    <!-- 操作栏 -->
    <div class="bg-white dark:bg-gray-800 rounded-xl p-4 shadow-sm border border-gray-100 dark:border-gray-700 flex flex-col sm:flex-row items-center justify-between gap-4">
      <div class="flex flex-wrap items-center gap-3 w-full sm:w-auto">
        <!-- 筛选 -->
        <USelect
          v-model="filterType"
          :options="filterOptions"
          placeholder="筛选类型"
          size="sm"
          class="w-full sm:w-32"
        />
        <UInput
          v-model="searchText"
          placeholder="搜索文件名"
          size="sm"
          icon="i-solar-magnifer-bold-duotone"
          class="w-full sm:w-48"
        />
      </div>
      <UButton
          color="primary"
          icon="i-solar-refresh-bold-duotone"
          :loading="loading"
          @click="loadFileStats"
          size="sm"
        >
          刷新
      </UButton>
    </div>

    <!-- 统计卡片 -->
    <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
      <div class="bg-white dark:bg-gray-800 rounded-xl p-4 shadow-sm border border-gray-100 dark:border-gray-700 group hover:scale-[1.02] transition-all duration-300">
        <div class="flex items-center justify-between mb-3">
          <span class="text-sm text-gray-500 dark:text-gray-400">总文件数</span>
          <div class="w-10 h-10 rounded-lg bg-blue-50 dark:bg-blue-900/30 flex items-center justify-center group-hover:scale-110 transition-transform">
            <UIcon name="i-solar-gallery-minimalistic-bold-duotone" class="w-5 h-5 text-blue-500" />
          </div>
        </div>
        <div class="text-2xl font-bold text-gray-900 dark:text-white">{{ stats.totalFiles }}</div>
        <div class="text-xs text-gray-400 mt-1">所有上传文件</div>
      </div>

      <div class="bg-white dark:bg-gray-800 rounded-xl p-4 shadow-sm border border-gray-100 dark:border-gray-700 group hover:scale-[1.02] transition-all duration-300">
        <div class="flex items-center justify-between mb-3">
          <span class="text-sm text-gray-500 dark:text-gray-400">已使用</span>
          <div class="w-10 h-10 rounded-lg bg-green-50 dark:bg-green-900/30 flex items-center justify-center group-hover:scale-110 transition-transform">
            <UIcon name="i-solar-check-circle-bold-duotone" class="w-5 h-5 text-green-500" />
          </div>
        </div>
        <div class="text-2xl font-bold text-gray-900 dark:text-white">{{ stats.usedFiles }}</div>
        <div class="text-xs text-gray-400 mt-1">关联动态的文件</div>
      </div>

      <div class="bg-white dark:bg-gray-800 rounded-xl p-4 shadow-sm border border-gray-100 dark:border-gray-700 group hover:scale-[1.02] transition-all duration-300 cursor-pointer" @click="confirmCleanUnused">
        <div class="flex items-center justify-between mb-3">
          <span class="text-sm text-gray-500 dark:text-gray-400">未使用</span>
          <div class="w-10 h-10 rounded-lg bg-orange-50 dark:bg-orange-900/30 flex items-center justify-center group-hover:scale-110 transition-transform">
            <UIcon name="i-solar-trash-bin-minimalistic-bold-duotone" class="w-5 h-5 text-orange-500" />
          </div>
        </div>
        <div class="text-2xl font-bold text-gray-900 dark:text-white">{{ stats.unusedFiles }}</div>
        <div class="text-xs text-gray-400 mt-1">点击可清理</div>
      </div>

      <div class="bg-white dark:bg-gray-800 rounded-xl p-4 shadow-sm border border-gray-100 dark:border-gray-700 group hover:scale-[1.02] transition-all duration-300">
        <div class="flex items-center justify-between mb-3">
          <span class="text-sm text-gray-500 dark:text-gray-400">图片占比</span>
          <div class="w-10 h-10 rounded-lg bg-purple-50 dark:bg-purple-900/30 flex items-center justify-center group-hover:scale-110 transition-transform">
            <UIcon name="i-solar-gallery-wide-bold-duotone" class="w-5 h-5 text-purple-500" />
          </div>
        </div>
        <div class="text-2xl font-bold text-gray-900 dark:text-white">{{ imagePercentage }}%</div>
        <div class="text-xs text-gray-400 mt-1">图片文件比例</div>
      </div>
    </div>

    <!-- 文件列表 -->
    <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-100 dark:border-gray-700 overflow-hidden">
      <div class="px-4 py-3 bg-gray-50 dark:bg-gray-800/50 border-b border-gray-100 dark:border-gray-700 flex items-center justify-between">
        <h3 class="text-sm font-semibold text-gray-900 dark:text-white flex items-center space-x-2">
          <UIcon name="i-solar-folder-bold-duotone" class="w-4 h-4 text-blue-500" />
          <span>文件列表</span>
          <span class="text-xs font-normal text-gray-500">
            ({{ filteredFiles.length }})
          </span>
        </h3>
        <div class="flex items-center space-x-2">
          <USelect
            v-model="sortBy"
            :options="sortOptions"
            size="xs"
            class="w-32"
          />
        </div>
      </div>
      <div class="p-4">
        <div v-if="filteredFiles.length > 0" class="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5 xl:grid-cols-6 gap-3">
          <div
            v-for="(file, index) in sortedFiles"
            :key="file.url"
            class="group relative aspect-square rounded-lg overflow-hidden bg-gray-100 dark:bg-gray-700"
            :class="{ 'ring-2 ring-orange-500': !file.isUsed }"
          >
            <!-- 图片封面 -->
            <img
              v-if="isImage(file.name)"
              :src="file.url"
              :alt="file.name"
              class="w-full h-full object-cover group-hover:scale-110 transition-transform duration-300 cursor-pointer"
              loading="lazy"
              @click="previewFile(file)"
            />
            <!-- 视频封面 -->
            <div
              v-else-if="isVideo(file.name)"
              class="w-full h-full flex flex-col items-center justify-center text-gray-400 bg-gradient-to-br from-gray-100 to-gray-200 dark:from-gray-700 dark:to-gray-800"
              @click="previewFile(file)"
            >
              <UIcon name="i-solar-video-bold-duotone" class="w-10 h-10 mb-1 text-blue-500" />
              <span class="text-xs px-2 text-center truncate w-full">{{ file.name }}</span>
            </div>
            <!-- 音频图标 -->
            <div
              v-else-if="isAudio(file.name)"
              class="w-full h-full flex flex-col items-center justify-center text-gray-400 bg-gradient-to-br from-gray-100 to-gray-200 dark:from-gray-700 dark:to-gray-800"
              @click="previewFile(file)"
            >
              <UIcon name="i-solar-music-note-bold-duotone" class="w-10 h-10 mb-1 text-purple-500" />
              <span class="text-xs px-2 text-center truncate w-full">{{ file.name }}</span>
            </div>
            <!-- 其他文件 -->
            <div
              v-else
              class="w-full h-full flex flex-col items-center justify-center text-gray-400 bg-gradient-to-br from-gray-100 to-gray-200 dark:from-gray-700 dark:to-gray-800"
              @click="previewFile(file)"
            >
              <UIcon name="i-solar-document-text-bold-duotone" class="w-10 h-10 mb-1" />
              <span class="text-xs px-2 text-center truncate w-full">{{ file.name }}</span>
            </div>

            <!-- 悬浮操作栏 -->
            <div class="absolute inset-0 bg-gradient-to-t from-black/70 via-black/20 to-transparent opacity-0 group-hover:opacity-100 transition-opacity duration-200">
              <div class="absolute bottom-0 left-0 right-0 p-2.5">
                <p class="text-xs text-white truncate mb-1.5">{{ file.name }}</p>
                <div class="flex items-center justify-between">
                  <div class="flex items-center space-x-1">
                    <UButton
                      size="xs"
                      color="white"
                      variant="solid"
                      icon="i-solar-eye-bold-duotone"
                      @click.stop="previewFile(file)"
                    />
                    <UButton
                      size="xs"
                      color="white"
                      variant="solid"
                      icon="i-solar-link-bold-duotone"
                      @click.stop="copyFileUrl(file)"
                    />
                  </div>
                  <UButton
                    size="xs"
                    color="red"
                    variant="solid"
                    icon="i-solar-trash-bin-trash-bold-duotone"
                    @click.stop="confirmDeleteFile(file)"
                  />
                </div>
              </div>
            </div>

            <!-- 未使用标签 -->
            <div v-if="!file.isUsed" class="absolute top-1.5 left-1.5">
              <span class="text-xs px-2 py-0.5 rounded-full bg-orange-500 text-white">未使用</span>
            </div>

            <!-- 存储类型标签 -->
            <div class="absolute top-1.5 right-1.5">
              <span
                class="text-xs px-2 py-0.5 rounded-full"
                :class="file.isS3 ? 'bg-cyan-500 text-white' : 'bg-gray-500 text-white'"
              >
                {{ file.isS3 ? 'S3' : '本地' }}
              </span>
            </div>
          </div>
        </div>

        <div v-else-if="loading" class="py-12 text-center">
          <UIcon name="i-solar-refresh-bold-duotone" class="w-10 h-10 mx-auto text-gray-400 animate-spin" />
          <p class="text-sm text-gray-500 mt-2.5">加载中...</p>
        </div>

        <div v-else class="py-12 text-center">
          <UIcon name="i-solar-folder-bold-duotone" class="w-14 h-14 mx-auto text-gray-300 dark:text-gray-600" />
          <p class="text-sm text-gray-500 mt-3">暂无文件</p>
        </div>
      </div>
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
          <UButton color="primary" size="sm" @click="navigateToUrl(previewTarget.url)" class="mt-4">
            在新标签页打开
          </UButton>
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

definePageMeta({
  layout: 'admin',
});

const sysConfig = useState('sysConfig');

// 状态
const loading = ref(false);
const cleaning = ref(false);
const deleting = ref(false);
const searchText = ref('');
const filterType = ref('all');
const sortBy = ref('newest');
const showPreviewModal = ref(false);
const showCleanModal = ref(false);
const showDeleteModal = ref(false);
const previewTarget = ref<FileItem | null>(null);
const deleteTarget = ref<FileItem | null>(null);
const lastUpdateTime = ref('-');

// 文件相关
const allFiles = ref<FileItem[]>([]);
const usedUrls = ref<Set<string>>(new Set());

// 统计
const stats = ref({
  totalFiles: 0,
  usedFiles: 0,
  unusedFiles: 0,
});

// 筛选选项
const filterOptions = [
  { label: '全部', value: 'all' },
  { label: '图片', value: 'image' },
  { label: '视频', value: 'video' },
  { label: '音频', value: 'audio' },
  { label: '其他', value: 'other' },
  { label: '未使用', value: 'unused' },
];

const sortOptions = [
  { label: '最新', value: 'newest' },
  { label: '文件名', value: 'name' },
];

// 计算属性
const imagePercentage = computed(() => {
  if (stats.value.totalFiles === 0) return 0;
  const imageCount = allFiles.value.filter(f => isImage(f.name)).length;
  return Math.round((imageCount / stats.value.totalFiles) * 100);
});

const filteredFiles = computed(() => {
  let result = [...allFiles.value];

  // 搜索
  if (searchText.value) {
    const search = searchText.value.toLowerCase();
    result = result.filter(f => f.name.toLowerCase().includes(search));
  }

  // 类型筛选
  if (filterType.value === 'image') {
    result = result.filter(f => isImage(f.name));
  } else if (filterType.value === 'video') {
    result = result.filter(f => isVideo(f.name));
  } else if (filterType.value === 'audio') {
    result = result.filter(f => isAudio(f.name));
  } else if (filterType.value === 'other') {
    result = result.filter(f => !isImage(f.name) && !isVideo(f.name) && !isAudio(f.name));
  } else if (filterType.value === 'unused') {
    result = result.filter(f => !f.isUsed);
  }

  return result;
});

const sortedFiles = computed(() => {
  const result = [...filteredFiles.value];
  if (sortBy.value === 'name') {
    result.sort((a, b) => a.name.localeCompare(b.name));
  }
  return result;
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

const isS3File = (url: string) => {
  return !url.startsWith('/upload/');
};

// 文件操作
const previewFile = (file: FileItem) => {
  previewTarget.value = file;
  showPreviewModal.value = true;
};

const copyFileUrl = (file: FileItem) => {
  const fullUrl = file.url.startsWith('http') ? file.url : window.location.origin + file.url;
  navigator.clipboard.writeText(fullUrl).then(() => {
    toast.success('链接已复制');
  }).catch(() => {
    toast.error('复制失败');
  });
};

const navigateToUrl = (url: string) => {
  const fullUrl = url.startsWith('http') ? url : window.location.origin + url;
  window.open(fullUrl, '_blank');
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
  loading.value = true;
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
      lastUpdateTime.value = new Date().toLocaleString('zh-CN');
    }
  } catch (err) {
    console.error('加载文件统计失败:', err);
    toast.error('加载文件统计失败');
  } finally {
    loading.value = false;
  }
};

onMounted(() => {
  loadFileStats();
});
</script>
