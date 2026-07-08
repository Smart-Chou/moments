<template>
  <div class="space-y-4">
    <div class="flex items-center justify-between">
      <div class="inline-flex items-center gap-1 p-1 bg-gray-100 dark:bg-gray-800 rounded-full">
        <button
          @click="activeTab = 'pages'"
          :class="[
            'px-4 py-1.5 text-sm rounded-full transition-colors',
            activeTab === 'pages'
              ? 'bg-white dark:bg-gray-700 text-gray-900 dark:text-white shadow-sm'
              : 'text-gray-500 dark:text-gray-400 hover:text-gray-700 dark:hover:text-gray-200'
          ]"
        >
          页面
        </button>
        <button
          @click="activeTab = 'projects'"
          :class="[
            'px-4 py-1.5 text-sm rounded-full transition-colors',
            activeTab === 'projects'
              ? 'bg-white dark:bg-gray-700 text-gray-900 dark:text-white shadow-sm'
              : 'text-gray-500 dark:text-gray-400 hover:text-gray-700 dark:hover:text-gray-200'
          ]"
        >
          项目
        </button>
        <button
          @click="activeTab = 'friends'"
          :class="[
            'px-4 py-1.5 text-sm rounded-full transition-colors',
            activeTab === 'friends'
              ? 'bg-white dark:bg-gray-700 text-gray-900 dark:text-white shadow-sm'
              : 'text-gray-500 dark:text-gray-400 hover:text-gray-700 dark:hover:text-gray-200'
          ]"
        >
          友链
        </button>
      </div>
      <UButton
        v-if="activeTab === 'pages'"
        @click="openCreateModal"
        class="bg-[#07C160] hover:bg-[#06ad56] text-white rounded-md"
      >
        添加页面
      </UButton>
      <UButton
        v-else-if="activeTab === 'projects'"
        @click="openProjectModal()"
        class="bg-[#07C160] hover:bg-[#06ad56] text-white rounded-md"
      >
        添加项目
      </UButton>
      <UButton
        v-else
        @click="openFriendModal()"
        class="bg-[#07C160] hover:bg-[#06ad56] text-white rounded-md"
      >
        添加友链
      </UButton>
    </div>

    <div v-if="activeTab === 'pages'" class="bg-white dark:bg-gray-800 rounded-xl border border-gray-100 dark:border-gray-700 divide-y divide-gray-100 dark:divide-gray-700">
      <div v-if="pages.length === 0" class="py-16 text-center">
        <div class="w-12 h-12 rounded-full bg-gray-100 dark:bg-gray-700 flex items-center justify-center mx-auto mb-3">
          <UIcon name="i-heroicons-document-text" class="w-6 h-6 text-gray-400" />
        </div>
        <p class="text-gray-500 dark:text-gray-400 text-sm">暂无页面</p>
      </div>

      <div
        v-for="page in pages"
        :key="page.id"
        class="flex items-center gap-4 px-4 py-3 hover:bg-gray-50 dark:hover:bg-gray-700/30 transition-colors"
      >
        <div class="w-9 h-9 rounded-lg bg-[#07C160]/10 flex items-center justify-center shrink-0">
          <UIcon name="i-heroicons-document-text" class="w-4 h-4 text-[#07C160]" />
        </div>

        <div class="flex-1 min-w-0">
          <div class="flex items-center gap-2">
            <span class="font-medium text-gray-900 dark:text-white truncate">{{ page.title }}</span>
            <span
              :class="[
                'inline-flex items-center px-2 py-0.5 rounded-md text-[11px] font-medium shrink-0',
                page.status === 1
                  ? 'bg-green-50 text-green-700 dark:bg-green-900/30 dark:text-green-400'
                  : 'bg-gray-100 text-gray-600 dark:bg-gray-700 dark:text-gray-400'
              ]"
            >
              {{ page.status === 1 ? '已发布' : '草稿' }}
            </span>
          </div>
          <div class="flex items-center gap-2 mt-1">
            <code class="text-xs text-gray-500 dark:text-gray-400 font-mono">/{{ page.slug }}</code>
            <span v-if="page.description" class="text-xs text-gray-400 dark:text-gray-500 truncate">· {{ page.description }}</span>
          </div>
        </div>

        <div class="flex items-center gap-1">
          <NuxtLink
            :href="`/${page.slug}`"
            target="_blank"
            class="p-2 rounded-lg text-gray-400 hover:text-gray-600 hover:bg-gray-100 dark:hover:text-gray-300 dark:hover:bg-gray-700 transition-colors"
            title="预览"
          >
            <UIcon name="i-heroicons-arrow-top-right-on-square" class="w-4 h-4" />
          </NuxtLink>
          <button
            @click="editPage(page)"
            class="p-2 rounded-lg text-gray-400 hover:text-blue-600 hover:bg-blue-50 dark:hover:text-blue-400 dark:hover:bg-blue-900/20 transition-colors"
            title="编辑"
          >
            <UIcon name="i-heroicons-pencil" class="w-4 h-4" />
          </button>
          <button
            @click="confirmDelete(page)"
            class="p-2 rounded-lg text-gray-400 hover:text-red-600 hover:bg-red-50 dark:hover:text-red-400 dark:hover:bg-red-900/20 transition-colors"
            title="删除"
          >
            <UIcon name="i-heroicons-trash" class="w-4 h-4" />
          </button>
        </div>
      </div>
    </div>

    <div v-else-if="activeTab === 'projects'" class="bg-white dark:bg-gray-800 rounded-xl border border-gray-100 dark:border-gray-700 divide-y divide-gray-100 dark:divide-gray-700">
      <div v-if="projects.length === 0" class="py-16 text-center">
        <div class="w-12 h-12 rounded-full bg-gray-100 dark:bg-gray-700 flex items-center justify-center mx-auto mb-3">
          <UIcon name="i-heroicons-photo" class="w-6 h-6 text-gray-400" />
        </div>
        <p class="text-gray-500 dark:text-gray-400 text-sm">暂无项目</p>
      </div>

      <div
        v-for="project in projects"
        :key="project.id"
        class="flex items-center gap-4 px-4 py-3 hover:bg-gray-50 dark:hover:bg-gray-700/30 transition-colors"
      >
        <img
          v-if="project.coverUrl"
          :src="project.coverUrl"
          :alt="project.name"
          class="w-12 h-12 rounded-lg object-cover shrink-0 bg-gray-100 dark:bg-neutral-800"
        />
        <div v-else class="w-12 h-12 rounded-lg bg-gray-100 dark:bg-neutral-800 flex items-center justify-center shrink-0">
          <UIcon name="i-heroicons-photo" class="w-4 h-4 text-gray-400" />
        </div>

        <div class="flex-1 min-w-0">
          <div class="flex items-center gap-2">
            <span class="font-medium text-gray-900 dark:text-white truncate">{{ project.name }}</span>
          </div>
          <p v-if="project.description" class="text-xs text-gray-500 dark:text-gray-400 mt-1 truncate">
            {{ project.description }}
          </p>
        </div>

        <div class="flex items-center gap-1">
          <a
            v-if="project.url"
            :href="project.url"
            target="_blank"
            class="p-2 rounded-lg text-gray-400 hover:text-gray-600 hover:bg-gray-100 dark:hover:text-gray-300 dark:hover:bg-gray-700 transition-colors"
            title="预览"
          >
            <UIcon name="i-heroicons-arrow-top-right-on-square" class="w-4 h-4" />
          </a>
          <button
            @click="editProject(project)"
            class="p-2 rounded-lg text-gray-400 hover:text-blue-600 hover:bg-blue-50 dark:hover:text-blue-400 dark:hover:bg-blue-900/20 transition-colors"
            title="编辑"
          >
            <UIcon name="i-heroicons-pencil" class="w-4 h-4" />
          </button>
          <button
            @click="confirmDeleteProject(project)"
            class="p-2 rounded-lg text-gray-400 hover:text-red-600 hover:bg-red-50 dark:hover:text-red-400 dark:hover:bg-red-900/20 transition-colors"
            title="删除"
          >
            <UIcon name="i-heroicons-trash" class="w-4 h-4" />
          </button>
        </div>
      </div>
    </div>

    <div v-else class="bg-white dark:bg-gray-800 rounded-xl border border-gray-100 dark:border-gray-700 divide-y divide-gray-100 dark:divide-gray-700">
      <div v-if="friends.length === 0" class="py-16 text-center">
        <div class="w-12 h-12 rounded-full bg-gray-100 dark:bg-gray-700 flex items-center justify-center mx-auto mb-3">
          <UIcon name="i-heroicons-link" class="w-6 h-6 text-gray-400" />
        </div>
        <p class="text-gray-500 dark:text-gray-400 text-sm">暂无友链</p>
      </div>

      <div
        v-for="friend in friends"
        :key="friend.id"
        class="flex items-center gap-4 px-4 py-3 hover:bg-gray-50 dark:hover:bg-gray-700/30 transition-colors"
      >
        <img
          :src="friend.icon"
          :alt="friend.name"
          class="w-9 h-9 rounded-full object-cover shrink-0 bg-gray-100 dark:bg-neutral-800"
        />

        <div class="flex-1 min-w-0">
          <div class="flex items-center gap-2">
            <span class="font-medium text-gray-900 dark:text-white truncate">{{ friend.name }}</span>
          </div>
          <p v-if="friend.desc" class="text-xs text-gray-500 dark:text-gray-400 mt-1 truncate">
            {{ friend.desc }}
          </p>
          <code class="text-[11px] text-gray-400 dark:text-gray-500 truncate block mt-0.5">{{ friend.url }}</code>
        </div>

        <div class="flex items-center gap-1">
          <NuxtLink
            :href="friend.url"
            target="_blank"
            class="p-2 rounded-lg text-gray-400 hover:text-gray-600 hover:bg-gray-100 dark:hover:text-gray-300 dark:hover:bg-gray-700 transition-colors"
            title="访问"
          >
            <UIcon name="i-heroicons-arrow-top-right-on-square" class="w-4 h-4" />
          </NuxtLink>
          <button
            @click="editFriend(friend)"
            class="p-2 rounded-lg text-gray-400 hover:text-blue-600 hover:bg-blue-50 dark:hover:text-blue-400 dark:hover:bg-blue-900/20 transition-colors"
            title="编辑"
          >
            <UIcon name="i-heroicons-pencil" class="w-4 h-4" />
          </button>
          <button
            @click="confirmDeleteFriend(friend)"
            class="p-2 rounded-lg text-gray-400 hover:text-red-600 hover:bg-red-50 dark:hover:text-red-400 dark:hover:bg-red-900/20 transition-colors"
            title="删除"
          >
            <UIcon name="i-heroicons-trash" class="w-4 h-4" />
          </button>
        </div>
      </div>
    </div>

    <USlideover
      v-model="showModal"
      :ui="drawerUi"
    >
      <div class="sticky top-0 z-10 flex items-center justify-between px-4 py-3 border-b border-gray-200 dark:border-gray-700 bg-white dark:bg-gray-900">
        <div class="flex items-center">
          <UIcon
            @click="showModal = false"
            name="i-carbon-chevron-left"
            class="w-5 h-5 cursor-pointer mr-3 text-gray-500 hover:text-gray-700 dark:text-gray-400 dark:hover:text-gray-200 transition-colors"
          />
          <h2 class="text-base font-medium text-gray-900 dark:text-white">
            {{ editingPage?.id ? '编辑' : '添加' }}
          </h2>
        </div>
        <UButton
          @click="savePage"
          size="sm"
          class="bg-[#07C160] hover:bg-[#06ad56] text-white"
        >
          保存
        </UButton>
      </div>

      <div class="h-[calc(100vh-57px)] overflow-y-auto p-4 space-y-4">
        <UInput v-model="formState.title" placeholder="标题" size="lg" />

        <div class="flex items-center text-sm text-gray-500 dark:text-gray-400">
          <span class="whitespace-nowrap">{{ siteDomain }}/</span>
          <input
            v-model="formState.slug"
            type="text"
            placeholder="路径标识，如 about"
            class="mx-1 px-2 py-1 min-w-[120px] bg-yellow-100 dark:bg-yellow-900/30 text-gray-900 dark:text-white rounded outline-none focus:ring-2 focus:ring-yellow-300 dark:focus:ring-yellow-700"
          />
        </div>

        <div>
          <div class="flex items-center justify-between px-1 py-2">
            <div class="flex items-center gap-1">
              <button
                v-for="tool in markdownTools"
                :key="tool.name"
                @click="handleToolClick(tool)"
                class="p-1.5 rounded transition-colors text-gray-400 dark:text-gray-500 hover:text-gray-600 dark:hover:text-gray-300"
                :title="tool.title"
              >
                <UIcon :name="tool.icon" class="w-4 h-4" />
              </button>
            </div>
            <div class="flex items-center text-xs">
              <button
                @click="showPreview = false"
                :class="[
                  'px-2 py-1 transition-colors',
                  !showPreview ? 'text-gray-900 dark:text-white font-medium' : 'text-gray-400 dark:text-gray-500 hover:text-gray-600 dark:hover:text-gray-300'
                ]"
              >
                撰写
              </button>
              <button
                @click="showPreview = true"
                :class="[
                  'px-2 py-1 transition-colors',
                  showPreview ? 'text-gray-900 dark:text-white font-medium' : 'text-gray-400 dark:text-gray-500 hover:text-gray-600 dark:hover:text-gray-300'
                ]"
              >
                预览
              </button>
            </div>
          </div>
          <div class="border border-gray-200 dark:border-gray-700 rounded-lg overflow-hidden">
            <textarea
              v-if="!showPreview"
              ref="contentTextarea"
              v-model="formState.content"
              class="w-full h-96 p-4 bg-white dark:bg-gray-800 text-gray-900 dark:text-gray-100 resize-none focus:outline-none font-mono text-sm leading-relaxed"
              placeholder="支持 Markdown..."
            ></textarea>
            <div v-else class="h-96 overflow-y-auto p-4 bg-white dark:bg-gray-800 markdown-content" v-html="renderedPreview"></div>
          </div>
          <input ref="imageFileInput" type="file" accept="image/*" class="hidden" @change="handleImageUpload" />
        </div>

        <div>
          <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1.5">
            描述
          </label>
          <UInput v-model="formState.description" placeholder="简短描述，用于SEO" size="md" />
        </div>

        <div class="grid grid-cols-2 gap-4">
          <div>
            <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1.5">
              状态
            </label>
            <USelect v-model="formState.status" :options="[{ value: 1, label: '已发布' }, { value: 0, label: '草稿' }]" size="md" />
          </div>
          <div>
            <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1.5">
              排序
            </label>
            <UInput v-model.number="formState.sortOrder" type="number" placeholder="0" size="md" />
          </div>
        </div>

      </div>
    </USlideover>

    <USlideover
      v-model="showProjectModal"
      :ui="drawerUi"
    >
      <div class="sticky top-0 z-10 flex items-center justify-between px-4 py-3 border-b border-gray-200 dark:border-gray-700 bg-white dark:bg-gray-900">
        <div class="flex items-center">
          <UIcon
            @click="showProjectModal = false"
            name="i-carbon-chevron-left"
            class="w-5 h-5 cursor-pointer mr-3 text-gray-500 hover:text-gray-700 dark:text-gray-400 dark:hover:text-gray-200 transition-colors"
          />
          <h2 class="text-base font-medium text-gray-900 dark:text-white">
            {{ editingProject ? '编辑' : '添加' }}
          </h2>
        </div>
        <UButton
          @click="saveProject"
          size="sm"
          :loading="projectSaving || screenshotLoading"
          :disabled="projectSaving || screenshotLoading"
          class="bg-[#07C160] hover:bg-[#06ad56] text-white"
        >
          {{ screenshotLoading ? '获取截图中...' : '保存' }}
        </UButton>
      </div>

      <div class="h-[calc(100vh-57px)] overflow-y-auto p-4 space-y-4">
        <UInput v-model="projectForm.name" placeholder="项目名称" size="lg" />
        <UInput v-model="projectForm.url" placeholder="项目链接" size="lg" />
        <div>
          <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1.5">封面</label>
          <div class="flex items-center gap-4">
            <div class="relative shrink-0">
              <img
                v-if="projectForm.coverUrl"
                :src="projectForm.coverUrl"
                class="w-20 h-20 rounded-lg object-cover bg-gray-100 dark:bg-neutral-800 ring-2 ring-gray-100 dark:ring-gray-700"
              />
              <div
                v-else
                class="w-20 h-20 rounded-lg bg-gray-100 dark:bg-neutral-800 ring-2 ring-gray-100 dark:ring-gray-700 flex items-center justify-center"
              >
                <UIcon name="i-heroicons-photo" class="w-6 h-6 text-gray-400" />
              </div>
              <button
                type="button"
                @click="projectCoverInput?.click()"
                class="absolute -bottom-1.5 -right-1.5 w-7 h-7 rounded-full bg-white dark:bg-gray-700 border border-gray-200 dark:border-gray-600 flex items-center justify-center text-gray-500 hover:text-gray-700 dark:text-gray-400 dark:hover:text-gray-200 shadow-sm transition-colors"
              >
                <UIcon name="i-heroicons-camera" class="w-3.5 h-3.5" />
              </button>
            </div>
            <div class="flex-1 min-w-0">
              <input
                ref="projectCoverInput"
                type="file"
                accept="image/*"
                class="hidden"
                @change="handleProjectCoverUpload"
              />
              <UInput
                v-model="projectForm.coverUrl"
                placeholder="输入封面地址，或点击上传"
                size="md"
              />
              <div class="mt-2 flex items-center gap-2">
                <UButton
                  v-if="!projectForm.coverUrl && projectForm.url.trim()"
                  type="button"
                  size="2xs"
                  variant="soft"
                  color="gray"
                  :loading="screenshotLoading"
                  :disabled="screenshotLoading"
                  @click="autoFetchScreenshot"
                >
                  <UIcon name="i-heroicons-globe-alt" class="w-3.5 h-3.5 mr-1" />
                  自动获取截图
                </UButton>
                <p class="text-xs text-gray-400 dark:text-gray-500">建议 16:9 或 4:3</p>
              </div>
            </div>
          </div>
        </div>
        <UInput v-model.number="projectForm.sortOrder" type="number" placeholder="排序（可选）" size="lg" />
        <div>
          <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1.5">描述</label>
          <textarea
            v-model="projectForm.description"
            placeholder="项目描述"
            rows="4"
            class="w-full px-3 py-2 text-sm bg-white dark:bg-gray-800 border border-gray-200 dark:border-gray-700 rounded-lg text-gray-900 dark:text-gray-100 focus:outline-none focus:ring-2 focus:ring-[#07C160]/20 resize-none"
          ></textarea>
        </div>
      </div>
    </USlideover>

    <USlideover
      v-model="showFriendModal"
      :ui="drawerUi"
    >
      <div class="sticky top-0 z-10 flex items-center justify-between px-4 py-3 border-b border-gray-200 dark:border-gray-700 bg-white dark:bg-gray-900">
        <div class="flex items-center">
          <UIcon
            @click="showFriendModal = false"
            name="i-carbon-chevron-left"
            class="w-5 h-5 cursor-pointer mr-3 text-gray-500 hover:text-gray-700 dark:text-gray-400 dark:hover:text-gray-200 transition-colors"
          />
          <h2 class="text-base font-medium text-gray-900 dark:text-white">
            {{ editingFriend ? '编辑' : '添加' }}
          </h2>
        </div>
        <UButton
          @click="saveFriend"
          size="sm"
          class="bg-[#07C160] hover:bg-[#06ad56] text-white"
        >
          保存
        </UButton>
      </div>

      <div class="h-[calc(100vh-57px)] overflow-y-auto p-4 space-y-4">
        <UInput v-model="friendForm.name" placeholder="名称" size="lg" />
        <UInput v-model="friendForm.url" placeholder="网址，须以 http(s):// 开头" size="lg" />
        <div>
          <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1.5">图标</label>
          <div class="flex items-center gap-4">
            <div class="relative shrink-0">
              <img
                v-if="friendForm.icon"
                :src="friendForm.icon"
                class="w-16 h-16 rounded-full object-cover bg-gray-100 dark:bg-neutral-800 ring-2 ring-gray-100 dark:ring-gray-700"
              />
              <div
                v-else
                class="w-16 h-16 rounded-full bg-gray-100 dark:bg-neutral-800 ring-2 ring-gray-100 dark:ring-gray-700 flex items-center justify-center"
              >
                <UIcon name="i-heroicons-link" class="w-6 h-6 text-gray-400" />
              </div>
              <button
                type="button"
                @click="friendIconInput?.click()"
                class="absolute -bottom-0.5 -right-0.5 w-7 h-7 rounded-full bg-white dark:bg-gray-700 border border-gray-200 dark:border-gray-600 flex items-center justify-center text-gray-500 hover:text-gray-700 dark:text-gray-400 dark:hover:text-gray-200 shadow-sm transition-colors"
              >
                <UIcon name="i-heroicons-camera" class="w-3.5 h-3.5" />
              </button>
            </div>
            <div class="flex-1 min-w-0">
              <input
                ref="friendIconInput"
                type="file"
                accept="image/*"
                class="hidden"
                @change="handleFriendIconUpload"
              />
              <UInput
                v-model="friendForm.icon"
                placeholder="输入图标地址，或点击头像上传"
                size="md"
              />
              <p class="mt-1.5 text-xs text-gray-400 dark:text-gray-500">建议上传 128×128 的方形图片</p>
            </div>
          </div>
        </div>
        <UInput v-model="friendForm.desc" placeholder="描述（可选）" size="lg" />
      </div>
    </USlideover>

    <UModal v-model="showDeleteModal">
      <div class="bg-white dark:bg-gray-800 rounded-xl shadow-xl p-6">
        <div class="flex items-start gap-4">
          <div class="w-10 h-10 rounded-full bg-red-100 dark:bg-red-900/30 flex items-center justify-center flex-shrink-0">
            <UIcon name="i-heroicons-exclamation-triangle" class="w-5 h-5 text-red-600 dark:text-red-400" />
          </div>
          <div>
            <h3 class="font-semibold text-gray-900 dark:text-white">确认删除</h3>
            <p class="text-sm text-gray-500 dark:text-gray-400 mt-1">
              确定要删除「{{ deletingPage?.title || deletingProject?.name || deletingFriend?.name }}」吗？
            </p>
          </div>
        </div>
        <div class="mt-5 flex justify-end gap-2">
          <UButton variant="ghost" size="sm" @click="closeDeleteModal">取消</UButton>
          <UButton @click="doDelete" :loading="deleting || projectSaving" size="sm" color="red">删除</UButton>
        </div>
      </div>
    </UModal>
  </div>
</template>

<script setup lang="ts">
import type { PageVO, ProjectItem, Friend } from '~/types'
import { toast } from 'vue-sonner'
import { useMyFetch, useUpload, renderMarkdown } from '~/utils'

definePageMeta({
  layout: 'admin',
})

const drawerUi = {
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
}

const pages = ref<PageVO[]>([])
const deleting = ref(false)
const showModal = ref(false)
const showDeleteModal = ref(false)
const showPreview = ref(true)
const editingPage = ref<PageVO | null>(null)
const deletingPage = ref<PageVO | null>(null)
const contentTextarea = ref<HTMLTextAreaElement | null>(null)
const imageFileInput = ref<HTMLInputElement | null>(null)

const activeTab = ref<'pages' | 'projects' | 'friends'>('pages')

const showProjectModal = ref(false)
const projectSaving = ref(false)
const screenshotLoading = ref(false)
const projects = ref<ProjectItem[]>([])
const editingProject = ref<ProjectItem | null>(null)
const deletingProject = ref<ProjectItem | null>(null)
const projectCoverInput = ref<HTMLInputElement | null>(null)

const projectForm = reactive({
  id: 0,
  name: '',
  url: '',
  coverUrl: '',
  description: '',
  sortOrder: 0,
})

const friends = ref<Friend[]>([])
const showFriendModal = ref(false)
const editingFriend = ref<Friend | null>(null)
const deletingFriend = ref<Friend | null>(null)
const friendIconInput = ref<HTMLInputElement | null>(null)

const friendForm = reactive({
  id: 0,
  name: '',
  url: '',
  icon: '',
  desc: '',
})

const markdownTools = [
  { name: 'bold', icon: 'i-heroicons-bold', title: '粗体', before: '**', after: '**', type: 'wrap' },
  { name: 'italic', icon: 'i-heroicons-italic', title: '斜体', before: '*', after: '*', type: 'wrap' },
  { name: 'heading', icon: 'i-heroicons-hashtag', title: '标题', before: '# ', after: '', type: 'wrap' },
  { name: 'link', icon: 'i-heroicons-link', title: '链接', before: '[', after: '](url)', type: 'wrap' },
  { name: 'image', icon: 'i-heroicons-photo', title: '插入图片', type: 'image' },
  { name: 'code', icon: 'i-heroicons-code-bracket', title: '行内代码', before: '`', after: '`', type: 'wrap' },
  { name: 'codeblock', icon: 'i-heroicons-code-bracket-square', title: '代码块', before: '\n```\n', after: '\n```\n', type: 'wrap' },
  { name: 'quote', icon: 'i-carbon-quotes', title: '引用', before: '> ', after: '', type: 'wrap' },
]

const formState = reactive({
  id: 0,
  title: '',
  slug: '',
  content: '',
  description: '',
  status: 1,
  sortOrder: 0,
})

const renderedPreview = computed(() => {
  return renderMarkdown(formState.content)
})

const siteDomain = computed(() => {
  if (typeof window !== 'undefined') {
    return window.location.origin
  }
  return ''
})

const loadPages = async () => {
  try {
    const res = await useMyFetch<{ list: PageVO[]; total: number }>('/page/adminList', { page: 1, size: 100 })
    if (res) {
      pages.value = res.list || []
    }
  } catch (e: any) {
    toast.error(e.message || '加载失败')
  }
}

const openCreateModal = () => {
  editingPage.value = null
  Object.assign(formState, {
    id: 0,
    title: '',
    slug: '',
    content: '',
    description: '',
    status: 1,
    sortOrder: 0,
  })
  showPreview.value = false
  showModal.value = true
}

const editPage = (page: PageVO) => {
  editingPage.value = page
  Object.assign(formState, {
    id: page.id,
    title: page.title,
    slug: page.slug,
    content: page.content,
    description: page.description,
    status: page.status,
    sortOrder: page.sortOrder,
  })
  showPreview.value = false
  showModal.value = true
}

const savePage = async () => {
  if (!formState.title.trim()) {
    toast.warning('请输入标题')
    return
  }
  if (!formState.slug.trim()) {
    toast.warning('请输入路径标识')
    return
  }

  try {
    const res = await useMyFetch<PageVO>('/page/save', {
      id: formState.id || undefined,
      title: formState.title,
      slug: formState.slug,
      content: formState.content,
      description: formState.description,
      status: formState.status,
      sortOrder: formState.sortOrder,
      ext: editingPage.value?.ext || '',
    })
    if (res) {
      toast.success(editingPage.value ? '更新成功' : '创建成功')
      showModal.value = false
      await loadPages()
    }
  } catch (e: any) {
    toast.error(e.message || '保存失败')
  }
}

const confirmDelete = (page: PageVO) => {
  deletingPage.value = page
  deletingProject.value = null
  showDeleteModal.value = true
}

const deletePage = async () => {
  if (!deletingPage.value) return
  deleting.value = true
  try {
    await useMyFetch(`/page/delete?id=${deletingPage.value.id}`, null, 'POST')
    toast.success('删除成功')
    showDeleteModal.value = false
    await loadPages()
  } catch (e: any) {
    toast.error(e.message || '删除失败')
  } finally {
    deleting.value = false
  }
}

const closeDeleteModal = () => {
  showDeleteModal.value = false
  deletingPage.value = null
  deletingProject.value = null
  deletingFriend.value = null
}

const doDelete = async () => {
  if (deletingFriend.value) {
    await deleteFriend()
  } else if (deletingProject.value) {
    await deleteProject()
  } else {
    await deletePage()
  }
}

const loadProjects = async () => {
  try {
    const res = await useMyFetch<{ list: ProjectItem[] }>('/project/list')
    if (res) {
      projects.value = res.list || []
    }
  } catch (e: any) {
    toast.error(e.message || '加载项目失败')
  }
}

const openProjectModal = () => {
  editingProject.value = null
  Object.assign(projectForm, {
    id: 0,
    name: '',
    url: '',
    coverUrl: '',
    description: '',
    sortOrder: 0,
  })
  showProjectModal.value = true
}

const editProject = (item: ProjectItem) => {
  editingProject.value = item
  Object.assign(projectForm, {
    id: item.id,
    name: item.name,
    url: item.url || '',
    coverUrl: item.coverUrl || '',
    description: item.description || '',
    sortOrder: item.sortOrder || 0,
  })
  showProjectModal.value = true
}

const confirmDeleteProject = (item: ProjectItem) => {
  deletingProject.value = item
  deletingPage.value = null
  showDeleteModal.value = true
}

const deleteProject = async () => {
  if (!deletingProject.value) return

  projectSaving.value = true
  try {
    await useMyFetch(`/project/delete?id=${deletingProject.value.id}`, null, 'POST')
    toast.success('删除成功')
    showDeleteModal.value = false
    deletingProject.value = null
    await loadProjects()
  } catch (e: any) {
    toast.error(e.message || '删除失败')
  } finally {
    projectSaving.value = false
  }
}

const fetchProjectScreenshot = async (url: string) => {
  const res = await useMyFetch<{ url: string }>('/project/screenshot', { url }, 'POST')
  return res?.url || ''
}

const autoFetchScreenshot = async () => {
  if (!projectForm.url.trim()) {
    toast.warning('请先填写项目链接')
    return
  }
  screenshotLoading.value = true
  try {
    const screenshotUrl = await fetchProjectScreenshot(projectForm.url.trim())
    if (screenshotUrl) {
      projectForm.coverUrl = screenshotUrl
      toast.success('已获取首页截图')
    }
  } catch (e: any) {
    toast.error(e.message || '获取截图失败，请手动上传封面')
  } finally {
    screenshotLoading.value = false
  }
}

const saveProject = async () => {
  if (!projectForm.name.trim()) {
    toast.warning('请输入项目名称')
    return
  }

  projectSaving.value = true
  try {
    // 新增项目且未上传封面、填写了网址时，自动获取首页截图
    if (!editingProject.value && !projectForm.coverUrl && projectForm.url.trim()) {
      screenshotLoading.value = true
      try {
        const screenshotUrl = await fetchProjectScreenshot(projectForm.url.trim())
        if (screenshotUrl) {
          projectForm.coverUrl = screenshotUrl
          toast.success('已自动获取首页截图')
        }
      } catch (e: any) {
        toast.warning(e.message || '自动获取截图失败，请手动上传封面')
      } finally {
        screenshotLoading.value = false
      }
    }

    await useMyFetch('/project/save', {
      id: projectForm.id || undefined,
      name: projectForm.name,
      url: projectForm.url,
      coverUrl: projectForm.coverUrl,
      description: projectForm.description,
      sortOrder: Number(projectForm.sortOrder) || 0,
    })
    toast.success(editingProject.value ? '更新成功' : '添加成功')
    showProjectModal.value = false
    editingProject.value = null
    await loadProjects()
  } catch (e: any) {
    toast.error(e.message || '保存失败')
  } finally {
    projectSaving.value = false
  }
}

const loadFriends = async () => {
  try {
    const res = await useMyFetch<{ list: Friend[] }>('/friend/list')
    if (res) {
      friends.value = res.list || []
    }
  } catch (e: any) {
    toast.error(e.message || '加载友链失败')
  }
}

const openFriendModal = () => {
  editingFriend.value = null
  Object.assign(friendForm, {
    id: 0,
    name: '',
    url: '',
    icon: '',
    desc: '',
  })
  showFriendModal.value = true
}

const editFriend = (friend: Friend) => {
  editingFriend.value = friend
  Object.assign(friendForm, {
    id: friend.id,
    name: friend.name,
    url: friend.url,
    icon: friend.icon,
    desc: friend.desc || '',
  })
  showFriendModal.value = true
}

const confirmDeleteFriend = (friend: Friend) => {
  deletingFriend.value = friend
  deletingPage.value = null
  deletingProject.value = null
  showDeleteModal.value = true
}

const deleteFriend = async () => {
  if (!deletingFriend.value) return
  deleting.value = true
  try {
    await useMyFetch(`/friend/delete?id=${deletingFriend.value.id}`, null, 'POST')
    toast.success('删除成功')
    showDeleteModal.value = false
    deletingFriend.value = null
    await loadFriends()
  } catch (e: any) {
    toast.error(e.message || '删除失败')
  } finally {
    deleting.value = false
  }
}

const saveFriend = async () => {
  if (!friendForm.name.trim()) {
    toast.warning('请输入友链名称')
    return
  }
  if (!friendForm.url.trim()) {
    toast.warning('请输入友链网址')
    return
  }
  if (!friendForm.icon.trim()) {
    toast.warning('请上传或输入友链图标')
    return
  }

  try {
    const payload = {
      name: friendForm.name,
      url: friendForm.url,
      icon: friendForm.icon,
      desc: friendForm.desc,
    }
    if (editingFriend.value) {
      await useMyFetch('/friend/update', { id: friendForm.id, ...payload })
      toast.success('更新成功')
    } else {
      await useMyFetch('/friend/add', payload)
      toast.success('添加成功')
    }
    showFriendModal.value = false
    editingFriend.value = null
    await loadFriends()
  } catch (e: any) {
    toast.error(e.message || '保存失败')
  }
}

const handleProjectCoverUpload = async (e: Event) => {
  const target = e.target as HTMLInputElement
  const files = target.files
  if (!files || files.length === 0) return

  for (let i = 0; i < files.length; i++) {
    if (files[i].type.indexOf('image') < 0) {
      toast.error('只能上传图片')
      target.value = ''
      return
    }
  }

  try {
    const result = await useUpload(files)
    if (result && result.length > 0) {
      projectForm.coverUrl = result[0]
      toast.success('封面上传成功')
    }
  } catch (e: any) {
    toast.error(e.message || '上传失败')
  } finally {
    target.value = ''
  }
}

const handleFriendIconUpload = async (e: Event) => {
  const target = e.target as HTMLInputElement
  const files = target.files
  if (!files || files.length === 0) return

  for (let i = 0; i < files.length; i++) {
    if (files[i].type.indexOf('image') < 0) {
      toast.error('只能上传图片')
      target.value = ''
      return
    }
  }

  try {
    const result = await useUpload(files)
    if (result && result.length > 0) {
      friendForm.icon = result[0]
      toast.success('图标已上传')
    }
  } catch (e: any) {
    toast.error(e.message || '上传失败')
  } finally {
    target.value = ''
  }
}

const handleToolClick = (tool: any) => {
  if (tool.type === 'image') {
    imageFileInput.value?.click()
    return
  }
  if (!showPreview.value) {
    insertMarkdown(tool.before, tool.after)
  }
}

const handleImageUpload = async (e: Event) => {
  const target = e.target as HTMLInputElement
  const files = target.files
  if (!files || files.length === 0) return

  for (let i = 0; i < files.length; i++) {
    if (files[i].type.indexOf('image') < 0) {
      toast.error('只能上传图片')
      return
    }
  }

  try {
    const result = await useUpload(files)
    if (result && result.length > 0) {
      const textarea = contentTextarea.value
      const insertPos = textarea ? textarea.selectionStart : formState.content.length
      const imageMarkdown = `\n![image](${result[0]})\n`
      formState.content = formState.content.substring(0, insertPos) + imageMarkdown + formState.content.substring(insertPos)
      toast.success('图片已插入')
      showPreview.value = false
      nextTick(() => {
        if (textarea) {
          textarea.focus()
          const newPos = insertPos + imageMarkdown.length
          textarea.setSelectionRange(newPos, newPos)
        }
      })
    }
  } catch (e: any) {
    toast.error(e.message || '上传失败')
  } finally {
    target.value = ''
  }
}

const insertMarkdown = (before: string, after: string) => {
  const textarea = contentTextarea.value
  if (!textarea) return

  const start = textarea.selectionStart
  const end = textarea.selectionEnd
  const selectedText = formState.content.substring(start, end)
  const newText = before + selectedText + after

  formState.content = formState.content.substring(0, start) + newText + formState.content.substring(end)

  nextTick(() => {
    textarea.focus()
    textarea.setSelectionRange(start + before.length, start + before.length + selectedText.length)
  })
}

watch(activeTab, (tab) => {
  if (tab === 'projects' && projects.value.length === 0) {
    loadProjects()
  }
  if (tab === 'friends' && friends.value.length === 0) {
    loadFriends()
  }
})

onMounted(async () => {
  await loadPages()
  await loadProjects()
  await loadFriends()
})
</script>
