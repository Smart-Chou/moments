<template>
  <div class="p-4 space-y-4">
    <AdminHeader title="独立页面" />

    <div class="flex items-center justify-between gap-3">
      <div class="inline-flex items-center rounded-full border border-gray-200 dark:border-white/10 p-0.5">
        <button
          v-for="tab in [
            { key: 'pages', label: '页面' },
            { key: 'projects', label: '项目' },
            { key: 'friends', label: '友链' },
          ]"
          :key="tab.key"
          class="px-2.5 py-1 rounded-full text-xs transition-colors"
          :class="activeTab === tab.key ? 'bg-[#07C160] text-white font-medium' : 'text-gray-500 dark:text-gray-400 hover:bg-black/5 dark:hover:bg-white/10'"
          @click="activeTab = tab.key"
        >
          {{ tab.label }}
        </button>
      </div>
      <UButton
        v-if="activeTab === 'pages'"
        @click="openCreateModal"
        class="bg-[#07C160] hover:bg-[#06ad56] text-white rounded-full py-1.5 shrink-0 text-xs px-3"
      >
        添加页面
      </UButton>
      <UButton
        v-else-if="activeTab === 'projects'"
        @click="openProjectModal()"
        class="bg-[#07C160] hover:bg-[#06ad56] text-white rounded-full py-1.5 shrink-0 text-xs px-3"
      >
        添加项目
      </UButton>
      <UButton
        v-else
        @click="openFriendModal()"
        class="bg-[#07C160] hover:bg-[#06ad56] text-white rounded-full py-1.5 shrink-0 text-xs px-3"
      >
        添加友链
      </UButton>
    </div>

    <div v-if="activeTab === 'pages'" class="bg-white dark:bg-[#2A2A2A] rounded-xl shadow-sm overflow-hidden divide-y divide-black/5 dark:divide-white/10">
      <div v-if="pages.length === 0" class="py-16 text-center">
        <div class="w-12 h-12 rounded-full bg-gray-100 dark:bg-white/5 flex items-center justify-center mx-auto mb-3">
          <UIcon name="i-carbon-document" class="w-6 h-6 text-gray-400" />
        </div>
        <p class="text-gray-500 dark:text-gray-400 text-sm">暂无页面</p>
      </div>

      <div
        v-for="page in pages"
        :key="page.id"
        class="flex items-center gap-3 px-4 py-2.5 hover:bg-[#F0F0F0] dark:hover:bg-white/5 transition-colors"
      >
        <img
          v-if="page.coverUrl"
          :src="page.coverUrl"
          :alt="page.title"
          class="w-9 h-9 rounded-lg object-cover shrink-0 bg-gray-100 dark:bg-white/5"
        />
        <div v-else class="w-9 h-9 rounded-lg bg-[#07C160]/10 flex items-center justify-center shrink-0">
          <UIcon name="i-carbon-document" class="w-4 h-4 text-[#07C160]" />
        </div>

        <div class="flex-1 min-w-0">
          <div class="flex items-center gap-2 flex-wrap">
            <span class="text-sm font-medium text-gray-900 dark:text-white truncate max-w-[200px]">{{ page.title }}</span>
            <span
              :class="[
                'inline-flex items-center px-1.5 py-0.5 rounded-full text-[10px] font-medium shrink-0',
                page.status === 1
                  ? 'bg-[#07C160]/10 text-[#07C160]'
                  : 'bg-gray-100 text-gray-500 dark:bg-white/5 dark:text-gray-400'
              ]"
            >
              {{ page.status === 1 ? '已发布' : '草稿' }}
            </span>
            <span
              v-if="page.enableComment"
              class="inline-flex items-center px-1.5 py-0.5 rounded-full text-[10px] font-medium shrink-0 bg-blue-50 text-blue-700 dark:bg-blue-900/30 dark:text-blue-400"
            >
              评论
            </span>
            <span
              v-if="getPageTemplate(page.template).key !== 'default'"
              class="inline-flex items-center px-1.5 py-0.5 rounded-full text-[10px] font-medium shrink-0 bg-purple-50 text-purple-700 dark:bg-purple-900/30 dark:text-purple-400"
            >
              {{ getPageTemplate(page.template).label }}
            </span>
          </div>
          <div class="flex items-center gap-2 mt-0.5 min-w-0">
            <code class="text-xs text-gray-400 dark:text-gray-500 font-mono shrink-0">/{{ page.slug }}</code>
            <span v-if="page.description" class="text-xs text-gray-400 dark:text-gray-500 truncate">· {{ page.description }}</span>
          </div>
        </div>

        <div class="flex items-center gap-0.5 shrink-0">
          <UTooltip text="预览">
            <UButton color="gray" variant="ghost" size="xs" icon="i-carbon-launch" :to="`/${page.slug}`" target="_blank" />
          </UTooltip>
          <UTooltip text="编辑">
            <UButton color="primary" variant="ghost" size="xs" icon="i-weui-pencil-outlined" @click="editPage(page)" />
          </UTooltip>
          <UTooltip text="删除">
            <UButton color="red" variant="ghost" size="xs" icon="i-weui-delete-outlined" @click="confirmDelete(page)" />
          </UTooltip>
        </div>
      </div>
    </div>

    <div v-else-if="activeTab === 'projects'" class="bg-white dark:bg-[#2A2A2A] rounded-xl shadow-sm overflow-hidden divide-y divide-black/5 dark:divide-white/10">
      <div v-if="projects.length === 0" class="py-16 text-center">
        <div class="w-12 h-12 rounded-full bg-gray-100 dark:bg-white/5 flex items-center justify-center mx-auto mb-3">
          <UIcon name="i-carbon-image" class="w-6 h-6 text-gray-400" />
        </div>
        <p class="text-gray-500 dark:text-gray-400 text-sm">暂无项目</p>
      </div>

      <div
        v-for="project in projects"
        :key="project.id"
        class="flex items-center gap-3 px-4 py-2.5 hover:bg-[#F0F0F0] dark:hover:bg-white/5 transition-colors"
      >
        <img
          v-if="project.coverUrl"
          :src="project.coverUrl"
          :alt="project.name"
          class="w-12 h-12 rounded-lg object-cover shrink-0 bg-gray-100 dark:bg-white/5"
        />
        <div v-else class="w-12 h-12 rounded-lg bg-gray-100 dark:bg-white/5 flex items-center justify-center shrink-0">
          <UIcon name="i-carbon-image" class="w-4 h-4 text-gray-400" />
        </div>

        <div class="flex-1 min-w-0">
          <span class="text-sm font-medium text-gray-900 dark:text-white truncate block">{{ project.name }}</span>
          <p v-if="project.description" class="text-xs text-gray-500 dark:text-gray-400 mt-0.5 truncate">
            {{ project.description }}
          </p>
        </div>

        <div class="flex items-center gap-0.5 shrink-0">
          <UTooltip v-if="project.url" text="预览">
            <UButton color="gray" variant="ghost" size="xs" icon="i-carbon-launch" :href="project.url" target="_blank" />
          </UTooltip>
          <UTooltip text="编辑">
            <UButton color="primary" variant="ghost" size="xs" icon="i-weui-pencil-outlined" @click="editProject(project)" />
          </UTooltip>
          <UTooltip text="删除">
            <UButton color="red" variant="ghost" size="xs" icon="i-weui-delete-outlined" @click="confirmDeleteProject(project)" />
          </UTooltip>
        </div>
      </div>
    </div>

    <div v-else class="bg-white dark:bg-[#2A2A2A] rounded-xl shadow-sm overflow-hidden divide-y divide-black/5 dark:divide-white/10">
      <div v-if="friends.length === 0" class="py-16 text-center">
        <div class="w-12 h-12 rounded-full bg-gray-100 dark:bg-white/5 flex items-center justify-center mx-auto mb-3">
          <UIcon name="i-carbon-link" class="w-6 h-6 text-gray-400" />
        </div>
        <p class="text-gray-500 dark:text-gray-400 text-sm">暂无友链</p>
      </div>

      <div
        v-for="friend in friends"
        :key="friend.id"
        class="flex items-center gap-3 px-4 py-2.5 hover:bg-[#F0F0F0] dark:hover:bg-white/5 transition-colors"
      >
        <img
          :src="friend.icon"
          :alt="friend.name"
          class="w-9 h-9 rounded-full object-cover shrink-0 bg-gray-100 dark:bg-white/5"
        />

        <div class="flex-1 min-w-0">
          <span class="text-sm font-medium text-gray-900 dark:text-white truncate block">{{ friend.name }}</span>
          <p v-if="friend.desc" class="text-xs text-gray-500 dark:text-gray-400 mt-0.5 truncate">
            {{ friend.desc }}
          </p>
          <code class="text-[11px] text-gray-400 dark:text-gray-500 truncate block mt-0.5">{{ friend.url }}</code>
        </div>

        <div class="flex items-center gap-0.5 shrink-0">
          <UTooltip text="访问">
            <UButton color="gray" variant="ghost" size="xs" icon="i-carbon-launch" :href="friend.url" target="_blank" />
          </UTooltip>
          <UTooltip text="编辑">
            <UButton color="primary" variant="ghost" size="xs" icon="i-weui-pencil-outlined" @click="editFriend(friend)" />
          </UTooltip>
          <UTooltip text="删除">
            <UButton color="red" variant="ghost" size="xs" icon="i-weui-delete-outlined" @click="confirmDeleteFriend(friend)" />
          </UTooltip>
        </div>
      </div>
    </div>

    <USlideover
      v-model="showModal"
      :ui="drawerUi"
    >
      <div class="sticky top-0 z-10 flex items-center justify-between px-4 py-3 border-b border-black/5 dark:border-white/10 bg-white dark:bg-[#2A2A2A]">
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
          class="bg-[#07C160] hover:bg-[#06ad56] text-white rounded-full"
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
            class="mx-1 px-2 py-1 min-w-0 flex-1 bg-yellow-100 dark:bg-yellow-900/30 text-gray-900 dark:text-white rounded outline-none focus:ring-2 focus:ring-yellow-300 dark:focus:ring-yellow-700"
          />
        </div>

        <div>
          <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1.5">模板</label>
          <USelectMenu
            v-model="formState.template"
            :options="templateOptions"
            value-attribute="value"
            option-attribute="label"
            placeholder="选择模板"
            :popper="{ placement: 'bottom-start' }"
            size="md"
            class="w-full"
            @change="handleTemplateChange"
          >
            <template #leading>
              <UIcon :name="getPageTemplate(formState.template).icon" class="w-4 h-4 shrink-0 text-[#07C160]" />
            </template>
            <template #option="{ option }">
              <div class="flex items-start gap-2.5 w-full py-0.5">
                <UIcon :name="option.icon" class="w-4 h-4 mt-0.5 shrink-0 text-[#07C160]" />
                <div class="min-w-0 flex-1">
                  <div class="text-sm font-medium text-gray-900 dark:text-white leading-5">{{ option.label }}</div>
                  <div class="text-xs text-gray-400 dark:text-gray-500 leading-4 mt-0.5">{{ option.description }}</div>
                </div>
              </div>
            </template>
          </USelectMenu>
          <p class="mt-1.5 text-xs text-gray-400 dark:text-gray-500">{{ getPageTemplate(formState.template).description }}</p>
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
          <div class="border border-black/5 dark:border-white/10 rounded-lg overflow-hidden">
            <textarea
              v-if="!showPreview"
              ref="contentTextarea"
              v-model="formState.content"
              class="w-full h-96 p-4 bg-transparent text-gray-900 dark:text-gray-100 resize-none focus:outline-none font-mono text-sm leading-relaxed"
              placeholder="支持 Markdown..."
            ></textarea>
            <div v-else class="h-96 overflow-y-auto p-4 bg-transparent markdown-content" v-html="renderedPreview"></div>
          </div>
          <input ref="imageFileInput" type="file" accept="image/*" class="hidden" @change="handleImageUpload" />
        </div>

        <div>
          <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1.5">封面</label>
          <div class="flex items-start gap-4">
            <div class="relative shrink-0">
              <img
                v-if="formState.coverUrl"
                :src="formState.coverUrl"
                class="w-24 h-[72px] rounded-lg object-cover bg-gray-100 dark:bg-white/5 ring-1 ring-black/5 dark:ring-white/10"
              />
              <div
                v-else
                class="w-24 h-[72px] rounded-lg bg-gray-100 dark:bg-white/5 ring-1 ring-black/5 dark:ring-white/10 flex items-center justify-center"
              >
                <UIcon name="i-carbon-image" class="w-6 h-6 text-gray-400" />
              </div>
              <button
                type="button"
                @click="pageCoverInput?.click()"
                class="absolute -bottom-1.5 -right-1.5 w-7 h-7 rounded-full bg-white dark:bg-[#2A2A2A] border border-black/5 dark:border-white/10 flex items-center justify-center text-gray-500 hover:text-gray-700 dark:text-gray-400 dark:hover:text-gray-200 shadow-sm transition-colors"
              >
                <UIcon name="i-carbon-camera" class="w-3.5 h-3.5" />
              </button>
            </div>
            <div class="flex-1 min-w-0">
              <input
                ref="pageCoverInput"
                type="file"
                accept="image/*"
                class="hidden"
                @change="handlePageCoverUpload"
              />
              <UInput
                v-model="formState.coverUrl"
                placeholder="输入封面地址，或点击上传"
                size="md"
                class="w-full max-w-full"
              />
              <p class="mt-2 text-xs text-gray-400 dark:text-gray-500">展示在发现页入口卡片，建议 4:3</p>
            </div>
          </div>
        </div>

        <div>
          <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1.5">
            描述
          </label>
          <UInput v-model="formState.description" placeholder="简短描述，用于SEO" size="md" />
        </div>

        <div class="grid grid-cols-1 gap-4">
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

        <div class="flex items-center justify-between">
          <label class="text-sm font-medium text-gray-700 dark:text-gray-300">
            开启评论
          </label>
          <UToggle v-model="formState.enableComment" color="primary" />
        </div>

      </div>
    </USlideover>

    <USlideover
      v-model="showProjectModal"
      :ui="drawerUi"
    >
      <div class="sticky top-0 z-10 flex items-center justify-between px-4 py-3 border-b border-black/5 dark:border-white/10 bg-white dark:bg-[#2A2A2A]">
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
          :loading="projectSaving"
          :disabled="projectSaving"
          class="bg-[#07C160] hover:bg-[#06ad56] text-white rounded-full"
        >
          保存
        </UButton>
      </div>

      <div class="h-[calc(100vh-57px)] overflow-y-auto p-4 space-y-4">
        <UInput v-model="projectForm.name" placeholder="项目名称" size="lg" />
        <UInput v-model="projectForm.url" placeholder="项目链接" size="lg" />
        <div>
          <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1.5">封面</label>
          <div class="flex items-start gap-4">
            <div class="relative shrink-0">
              <img
                v-if="projectForm.coverUrl"
                :src="projectForm.coverUrl"
                class="w-20 h-20 rounded-lg object-cover bg-gray-100 dark:bg-white/5 ring-1 ring-black/5 dark:ring-white/10"
              />
              <div
                v-else
                class="w-20 h-20 rounded-lg bg-gray-100 dark:bg-white/5 ring-1 ring-black/5 dark:ring-white/10 flex items-center justify-center"
              >
                <UIcon name="i-carbon-image" class="w-6 h-6 text-gray-400" />
              </div>
              <button
                type="button"
                @click="projectCoverInput?.click()"
                class="absolute -bottom-1.5 -right-1.5 w-7 h-7 rounded-full bg-white dark:bg-[#2A2A2A] border border-black/5 dark:border-white/10 flex items-center justify-center text-gray-500 hover:text-gray-700 dark:text-gray-400 dark:hover:text-gray-200 shadow-sm transition-colors"
              >
                <UIcon name="i-carbon-camera" class="w-3.5 h-3.5" />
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
                class="w-full max-w-full"
              />
              <p class="mt-2 text-xs text-gray-400 dark:text-gray-500">建议 16:9 或 4:3</p>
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
            class="w-full px-3 py-2 text-sm bg-transparent border border-black/5 dark:border-white/10 rounded-lg text-gray-900 dark:text-gray-100 focus:outline-none focus:ring-2 focus:ring-[#07C160]/20 resize-none"
          ></textarea>
        </div>
      </div>
    </USlideover>

    <USlideover
      v-model="showFriendModal"
      :ui="drawerUi"
    >
      <div class="sticky top-0 z-10 flex items-center justify-between px-4 py-3 border-b border-black/5 dark:border-white/10 bg-white dark:bg-[#2A2A2A]">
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
          class="bg-[#07C160] hover:bg-[#06ad56] text-white rounded-full"
        >
          保存
        </UButton>
      </div>

      <div class="h-[calc(100vh-57px)] overflow-y-auto p-4 space-y-4">
        <UInput v-model="friendForm.name" placeholder="名称" size="lg" />
        <UInput v-model="friendForm.url" placeholder="网址，须以 http(s):// 开头" size="lg" />
        <div>
          <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1.5">图标</label>
          <div class="flex items-start gap-4">
            <div class="relative shrink-0">
              <img
                v-if="friendForm.icon"
                :src="friendForm.icon"
                class="w-16 h-16 rounded-full object-cover bg-gray-100 dark:bg-white/5 ring-1 ring-black/5 dark:ring-white/10"
              />
              <div
                v-else
                class="w-16 h-16 rounded-full bg-gray-100 dark:bg-white/5 ring-1 ring-black/5 dark:ring-white/10 flex items-center justify-center"
              >
                <UIcon name="i-carbon-link" class="w-6 h-6 text-gray-400" />
              </div>
              <button
                type="button"
                @click="friendIconInput?.click()"
                class="absolute -bottom-0.5 -right-0.5 w-7 h-7 rounded-full bg-white dark:bg-[#2A2A2A] border border-black/5 dark:border-white/10 flex items-center justify-center text-gray-500 hover:text-gray-700 dark:text-gray-400 dark:hover:text-gray-200 shadow-sm transition-colors"
              >
                <UIcon name="i-carbon-camera" class="w-3.5 h-3.5" />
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
                class="w-full max-w-full"
              />
              <p class="mt-1.5 text-xs text-gray-400 dark:text-gray-500">建议上传 128×128 的方形图片</p>
            </div>
          </div>
        </div>
        <UInput v-model="friendForm.desc" placeholder="描述（可选）" size="lg" />
      </div>
    </USlideover>

    <Confirm
      v-model="showDeleteModal"
      :title="deletingPage ? '删除页面' : deletingProject ? '删除项目' : '删除友链'"
      :message="`确定要删除「${deletingPage?.title || deletingProject?.name || deletingFriend?.name}」吗？`"
      :loading="deleting || projectSaving"
      @confirm="doDelete"
    />
  </div>
</template>

<script setup lang="ts">
import type { PageVO, ProjectItem, Friend } from '~/types'
import { toast } from 'vue-sonner'
import { useMyFetch, useUpload, renderMarkdown } from '~/utils'
import { pageTemplates, getPageTemplate } from '~/utils/pageTemplates'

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
  { name: 'bold', icon: 'i-carbon-text-bold', title: '粗体', before: '**', after: '**', type: 'wrap' },
  { name: 'italic', icon: 'i-carbon-text-italic', title: '斜体', before: '*', after: '*', type: 'wrap' },
  { name: 'heading', icon: 'i-carbon-heading', title: '标题', before: '# ', after: '', type: 'wrap' },
  { name: 'link', icon: 'i-carbon-link', title: '链接', before: '[', after: '](url)', type: 'wrap' },
  { name: 'image', icon: 'i-carbon-image', title: '插入图片', type: 'image' },
  { name: 'code', icon: 'i-carbon-code', title: '行内代码', before: '`', after: '`', type: 'wrap' },
  { name: 'codeblock', icon: 'i-carbon-terminal', title: '代码块', before: '\n```\n', after: '\n```\n', type: 'wrap' },
  { name: 'quote', icon: 'i-carbon-quotes', title: '引用', before: '> ', after: '', type: 'wrap' },
]

const formState = reactive({
  id: 0,
  title: '',
  slug: '',
  content: '',
  coverUrl: '',
  description: '',
  status: 1,
  sortOrder: 0,
  enableComment: false,
  template: 'default',
})

const pageCoverInput = ref<HTMLInputElement | null>(null)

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
    coverUrl: '',
    description: '',
    status: 1,
    sortOrder: 0,
    enableComment: false,
    template: 'default',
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
    coverUrl: page.coverUrl || '',
    description: page.description,
    status: page.status,
    sortOrder: page.sortOrder,
    enableComment: page.enableComment,
    template: page.template || 'default',
  })
  showPreview.value = false
  showModal.value = true
}

const templateOptions = pageTemplates.map(t => ({ value: t.key, label: t.label, icon: t.icon, description: t.description }))

// 用户切换模板时联动（程序赋值不触发）：留言板模板依赖评论区，选择时自动开启
const handleTemplateChange = () => {
  if (formState.template === 'guestbook') {
    formState.enableComment = true
  }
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
      coverUrl: formState.coverUrl,
      description: formState.description,
      status: formState.status,
      sortOrder: formState.sortOrder,
      enableComment: formState.enableComment,
      template: formState.template,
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

const saveProject = async () => {
  if (!projectForm.name.trim()) {
    toast.warning('请输入项目名称')
    return
  }

  projectSaving.value = true
  try {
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

const handlePageCoverUpload = async (e: Event) => {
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
      formState.coverUrl = result[0]
      toast.success('封面上传成功')
    }
  } catch (e: any) {
    toast.error(e.message || '上传失败')
  } finally {
    target.value = ''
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
