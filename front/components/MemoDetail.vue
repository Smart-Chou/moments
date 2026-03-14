<template>
  <div v-if="item" class="min-h-screen bg-gray-100 dark:bg-neutral-900">
    <!-- 遮罩层 - 全屏覆盖 -->
    <div
      v-if="moreToolbar"
      class="fixed inset-0 bg-gray-900/60 backdrop-blur-sm z-[100]"
      @click="moreToolbar = false"
    ></div>

    <!-- 更多按钮 - 与下拉菜单同层次 -->
    <div
      v-if="global.userinfo.id === 1 || global.userinfo.id === item.userId"
      class="fixed top-4 right-4 md:right-[calc(50%-283px+16px)] z-[101]"
    >
      <UIcon
        name="i-weui-more-filled"
        class="w-5 h-5 cursor-pointer"
        :class="{
          'text-[#202020] dark:text-[#F5F5F5]': y > 100,
          'text-gray-800 dark:text-gray-100': y <= 100
        }"
        @click="moreToolbar = !moreToolbar"
      />
    </div>

    <!-- 下拉菜单 - 相对于整个页面右上角定位 -->
    <div
      v-if="moreToolbar"
      class="fixed top-14 right-4 md:right-[calc(50%-283px+16px)] w-64 bg-white dark:bg-neutral-800 rounded-xl shadow-2xl z-[101] overflow-hidden border border-gray-100 dark:border-neutral-700"
    >
      <!-- 标题 -->
      <div class="px-4 py-3 border-b border-gray-100 dark:border-neutral-700">
        <h3 class="text-base font-medium text-center text-gray-800 dark:text-gray-200">
          操作选项
        </h3>
      </div>
      <!-- 选项列表 -->
      <div class="p-2 space-y-1">
        <!-- 置顶 -->
        <div
          v-if="global.userinfo.id === 1"
          class="flex items-center gap-4 p-3 rounded-lg hover:bg-gray-50 dark:hover:bg-neutral-700 cursor-pointer transition-colors"
          @click="setPinned(item.id)"
        >
          <div class="w-10 h-10 rounded-full bg-blue-100 dark:bg-blue-900/30 flex items-center justify-center flex-shrink-0">
            <UIcon class="w-5 h-5 text-blue-600 dark:text-blue-400" name="i-carbon-pin" />
          </div>
          <div class="flex-1">
            <div class="text-base text-gray-800 dark:text-gray-200">{{ item.pinned ? '取消置顶' : '置顶' }}</div>
            <div class="text-xs text-gray-500 dark:text-gray-400">{{ item.pinned ? '取消此置顶' : '置顶到顶部' }}</div>
          </div>
          <UIcon class="w-5 h-5 text-gray-400" name="i-carbon-chevron-right" />
        </div>
        <!-- 编辑 -->
        <div
          v-if="global.userinfo.id === item.userId"
          class="flex items-center gap-4 p-3 rounded-lg hover:bg-gray-50 dark:hover:bg-neutral-700 cursor-pointer transition-colors"
          @click="go2Edit(item.id)"
        >
          <div class="w-10 h-10 rounded-full bg-green-100 dark:bg-green-900/30 flex items-center justify-center flex-shrink-0">
            <UIcon class="w-5 h-5 text-green-600 dark:text-green-400" name="i-weui-pencil-outlined" />
          </div>
          <div class="flex-1">
            <div class="text-base text-gray-800 dark:text-gray-200">编辑</div>
            <div class="text-xs text-gray-500 dark:text-gray-400">修改此内容</div>
          </div>
          <UIcon class="w-5 h-5 text-gray-400" name="i-carbon-chevron-right" />
        </div>
        <!-- 删除 -->
        <div
          class="flex items-center gap-4 p-3 rounded-lg hover:bg-gray-50 dark:hover:bg-neutral-700 cursor-pointer transition-colors"
          @click="confirmDelete"
        >
          <div class="w-10 h-10 rounded-full bg-red-100 dark:bg-red-900/30 flex items-center justify-center flex-shrink-0">
            <UIcon class="w-5 h-5 text-red-600 dark:text-red-400" name="i-weui-delete-outlined" />
          </div>
          <div class="flex-1">
            <div class="text-base text-gray-800 dark:text-gray-200">删除</div>
            <div class="text-xs text-gray-500 dark:text-gray-400">永久删除此内容</div>
          </div>
          <UIcon class="w-5 h-5 text-gray-400" name="i-carbon-chevron-right" />
        </div>
      </div>
    </div>

    <!-- 主体内容容器 - 参考 Memo.vue 的结构 -->
    <div class="w-full md:w-[567px] mx-auto min-h-screen bg-white dark:bg-neutral-800 shadow-2xl">
      <!-- 顶部导航栏 -->
      <div
        :class="{
          'bg-[#F5F5F5] dark:bg-[#202020] backdrop-blur-md text-[#202020] dark:text-[#F5F5F5] border-b border-gray-200 dark:border-neutral-700': y > 100,
          'bg-white/95 dark:bg-neutral-800/95 text-gray-800 dark:text-gray-100 border-b border-gray-100 dark:border-neutral-700': y <= 100
        }"
        class="sticky top-0 z-50 flex items-center justify-between p-4 transition-all duration-300"
      >
        <div class="flex items-center gap-3">
          <UIcon
            @click="goBack"
            name="i-carbon-chevron-left"
            class="w-5 h-5 cursor-pointer"
          />
          <span class="text-base font-medium">详情</span>
        </div>
        <!-- 更多按钮已移到遮罩层同层次 -->
      </div>

      <!-- 内容区 - 左侧头像，右侧内容 (参考 Memo.vue 的两栏布局) -->
      <div class="p-4 pb-24 text-[15px]">
        <div class="flex gap-2">
          <!-- 左侧头像 -->
          <div class="flex-shrink-0">
            <NuxtLink :to="`/user/${item.user.id}`">
              <UAvatar :src="item.user.avatarUrl" alt="Avatar" />
            </NuxtLink>
          </div>

          <!-- 右侧内容 -->
          <div class="flex flex-col gap-1 flex-1">
            <!-- 用户名 -->
            <NuxtLink
              :to="`/user/${item.user.id}`"
              class="text-[#576b95] font-medium text-base cursor-pointer"
            >
              {{ item.user.nickname }}
            </NuxtLink>

            <!-- 内容 -->
            <div class="markdown-content" v-html="content"></div>

            <!-- 图片 -->
            <div v-if="imgConfigs.length > 0" class="mt-2">
              <UploadImagePreview :imgConfigs="imgConfigs" />
            </div>

            <!-- 外部链接预览 -->
            <div v-if="item.externalFavicon && item.externalTitle" class="mt-2">
              <ExternalUrlPreview
                :favicon="item.externalFavicon"
                :title="item.externalTitle"
                :url="item.externalUrl"
              />
            </div>

            <!-- 音乐/视频 -->
            <div v-if="extJSON.music && extJSON.music.id" class="mt-2">
              <MusicPreview v-bind="extJSON.music" />
            </div>
            <div v-if="extJSON.video && extJSON.video.value" class="mt-2">
              <VideoPreviewIframe
                v-if="extJSON.video.type === 'bilibili'"
                :url="extJSON.video.value"
              />
              <VideoPreview
                v-else-if="extJSON.video.type === 'online'"
                :url="extJSON.video.value"
              />
            </div>

            <!-- 标签 -->
            <div v-if="tags.length > 0" class="flex flex-wrap gap-2 mt-3">
              <NuxtLink
                v-for="(tag, index) in tags"
                :key="index"
                :to="`/tags/${item.user.username}/${tag}`"
              >
                <UBadge
                  size="sm"
                  color="gray"
                  variant="soft"
                  class="px-3 py-1.5 text-xs transition-all duration-300 hover:scale-105 hover:shadow-lg cursor-pointer bg-gradient-to-r from-gray-50 to-gray-100 dark:from-gray-800/50 dark:to-gray-700/50 hover:from-gray-100 hover:to-gray-200 dark:hover:from-gray-700/70 dark:hover:to-gray-600/70 border border-gray-200/50 dark:border-gray-600/30"
                >
                  <UIcon name="i-carbon-hashtag" />
                  <span class="text-gray-700 dark:text-gray-200">{{ tag }}</span>
                </UBadge>
              </NuxtLink>
            </div>

            <!-- 底部栏：时间 + 工具栏 -->
            <div class="flex justify-between items-center mt-3 relative">
              <div class="flex text-xs text-[#9DA4B0] items-center gap-2">
                <span>{{ formatTime(item.createdAt) }}</span>
                <div v-if="item.location" class="flex items-center gap-0.5">
                  <UIcon name="i-carbon-location" />
                  <span>{{ item.location.replaceAll(' ', ' · ') }}</span>
                </div>
                <UIcon v-if="item.pinned" name="i-carbon-pin" class="text-yellow-500" />
                <UIcon v-if="item.showType === 0" name="i-carbon-locked" />
              </div>

              <!-- 工具栏按钮 -->
              <div
                @click="showToolbar = !showToolbar"
                class="px-2 py-1 bg-[#f7f7f7] dark:bg-slate-700 hover:bg-[#dedede] cursor-pointer rounded flex items-center justify-center"
              >
                <img
                  class="w-3 h-3"
                  src="data:image/svg+xml,%3csvg%20t='1709204592505'%20class='icon'%20viewBox='0%200%201024%201024'%20version='1.1'%20xmlns='http://www.w3.org/2000/svg'%20p-id='16237'%20width='16'%20height='16'%3e%3cpath%20d='M229.2%20512m-140%200a140%20140%200%201%200%20280%200%20140%20140%200%201%200-280%200Z'%20p-id='16238'%20fill='%238a8a8a'%3e%3c/path%3e%3cpath%20d='M794.8%20512m-140%200a140%20140%200%201%200%20280%200%20140%20140%200%201%200-280%200Z'%20p-id='16239'%20fill='%238a8a8a'%3e%3c/path%3e%3c/svg%3e"
                />
              </div>

              <!-- 工具栏弹出层 -->
              <div
                v-if="showToolbar"
                ref="toolbarRef"
                class="absolute top-[-8px] right-[32px] bg-[#4c4c4c] rounded text-white p-2 z-20 whitespace-nowrap"
              >
                <div class="flex flex-row gap-2">
                  <div
                    class="flex flex-row gap-1 cursor-pointer items-center px-4"
                    @click="toggleLike"
                  >
                    <UIcon
                      v-if="liked"
                      name="i-weui-like-filled"
                      class="w-5 h-5 text-red-400"
                    />
                    <UIcon v-else name="i-weui-like-outlined" class="w-5 h-5" />
                    <div>{{ liked ? '取消' : '赞' }}</div>
                  </div>
                  <template v-if="sysConfig.enableComment">
                    <span class="bg-[#6b7280] h-[20px] w-[1px]"></span>
                    <div
                      class="flex flex-row gap-1 cursor-pointer items-center px-4"
                      @click="showCommentInput"
                    >
                      <UIcon name="i-weui-comment-outlined" class="w-5 h-5 relative" />
                      <div>评论</div>
                    </div>
                  </template>
                </div>
              </div>
            </div>
          </div>         
        </div>
        <!-- 点赞/评论/阅读 统计区 -->
        <div
            v-if="(likeInfo && likeInfo.length > 0) || (sysConfig.enableComment && item.comments && item.comments.length > 0) || item.viewCount"
            class="mt-3 p-3 bg-gray-50 dark:bg-neutral-700/50 rounded-lg"
        >
            <!-- 点赞和阅读统计 -->
            <div
            v-if="item.viewCount || (likeInfo && likeInfo.length > 0)"
            class="flex items-center justify-between mb-2"
            >
            <div v-if="likeInfo && likeInfo.length > 0" class="flex items-center gap-2">
                <UIcon name="i-carbon-favorite" class="w-4 h-4 text-red-500" />
                <span class="text-xs text-gray-500 dark:text-gray-400">{{ likeNum }} 人觉得很赞</span>
            </div>
            <div
                v-if="item.viewCount"
                class="flex items-center gap-2"
                :class="{ 'ml-auto': likeInfo && likeInfo.length > 0 }"
            >
                <span class="text-xs text-gray-500 dark:text-gray-400">{{ formatViewCount(item.viewCount) }} 阅读</span>
            </div>
            </div>

            <!-- 点赞用户头像 -->
            <div v-if="likeInfo && likeInfo.length > 0">
            <div class="flex flex-wrap gap-1.5">
                <img
                v-for="like in visibleLikeInfo.slice(0, 30)"
                :key="like.id"
                :src="getLikeAvatar(like)"
                class="w-7 h-7 rounded-sm object-cover"
                :title="like.name || '访客'"
                />
                <div
                v-if="likeNum > 30"
                class="w-7 h-7 rounded-sm bg-gray-200 dark:bg-neutral-600 flex items-center justify-center text-xs text-gray-500 dark:text-gray-400"
                >
                +{{ likeNum - 30 }}
                </div>
            </div>
            </div>

            <!-- 评论区 -->
            <div
            v-if="sysConfig.enableComment && item.comments && item.comments.length > 0"
            :class="{ 'mt-4': likeInfo && likeInfo.length > 0 }"
            >
            <div class="text-sm text-gray-500 dark:text-gray-400 mb-2">
                评论 ({{ item.comments.length }})
            </div>
            <div class="space-y-3">
                <div
                v-for="comment in item.comments"
                :key="comment.id"
                class="flex gap-2"
                >
                <!-- 注册用户头像 -->
                <img
                    v-if="comment.avatarUrl"
                    :src="comment.avatarUrl"
                    class="w-8 h-8 rounded-md object-cover flex-shrink-0 self-start"
                />
                <!-- 自定义游客头像 -->
                <div
                    v-else-if="comment.username && comment.username !== '游客'"
                    class="w-8 h-8 rounded-md flex-shrink-0 flex items-center justify-center text-sm font-medium text-white self-start"
                    :style="{ backgroundColor: getAvatarColor(comment.username) }"
                >
                    {{ comment.username.charAt(0).toUpperCase() }}
                </div>
                <!-- 随机游客默认图标 -->
                <div
                    v-else
                    class="w-8 h-8 rounded-md bg-gray-200 dark:bg-neutral-600 flex-shrink-0 flex items-center justify-center self-start"
                >
                    <UIcon name="i-weui-me-outlined" class="w-5 h-5 text-gray-400 dark:text-gray-500" />
                </div>

                <!-- 评论内容 -->
                <div class="flex-1 min-w-0 pt-0.5">
                    <div class="flex items-center gap-2">
                    <!-- 用户名 -->
                    <NuxtLink
                        v-if="comment.author"
                        :to="`/user/${comment.author}`"
                        class="text-[#576b95] text-sm font-medium cursor-pointer hover:underline leading-none"
                    >
                        {{ comment.username }}
                    </NuxtLink>
                    <a
                        v-else-if="comment.website"
                        :href="formatWebsite(comment.website)"
                        target="_blank"
                        class="text-[#576b95] text-sm font-medium cursor-pointer hover:underline leading-none"
                    >
                        {{ comment.username }}
                    </a>
                    <span v-else class="text-[#576b95] text-sm font-medium leading-none">
                        {{ comment.username }}
                    </span>
                    <!-- 删除按钮 -->
                    <UIcon
                        v-if="global.userinfo.id === item.userId || global.userinfo.id === Number(comment.author) || global.userinfo.id === 1"
                        @click="removeComment(comment.id)"
                        name="i-weui-delete-outlined"
                        class="w-3.5 h-3.5 text-gray-400 hover:text-red-400 cursor-pointer transition-colors"
                    />
                    <!-- 时间 -->
                    <span class="text-xs text-gray-400 ml-auto">{{ $dayjs(comment.createdAt).fromNow() }}</span>
                    </div>
                    <!-- 评论文本 -->
                    <div
                    class="text-gray-700 dark:text-gray-300 text-sm mt-1 leading-relaxed cursor-pointer"
                    @click="replyComment(comment)"
                    >
                    <template v-if="comment.replyTo">
                        <span class="text-gray-500">回复</span>
                        <span class="text-[#576b95] mx-1">{{ comment.replyTo }}</span>
                        <span class="text-gray-500">:</span>
                    </template>
                    <span v-html="renderedCommentContent(comment.content)"></span>
                    </div>
                </div>
                </div>
            </div>
            </div>
        </div>
      </div>
    </div>

    <!-- 底部评论输入栏 -->
    <div
      v-if="sysConfig.enableComment"
      class="fixed bottom-0 left-0 right-0 md:left-1/2 md:-translate-x-1/2 md:w-[567px] bg-white dark:bg-neutral-800 px-4 py-3 z-40"
    >
      <div class="flex items-end gap-2">
        <div class="flex-1">
          <UTextarea
            ref="commentInputRef"
            v-model="commentContent"
            :rows="1"
            :maxrows="4"
            autoresize
            :placeholder="replyTo ? `回复 ${replyTo}` : '评论'"
            class="w-full text-sm"
            :ui="{
              base: 'px-4 py-2 bg-gray-100 dark:bg-neutral-700 text-gray-800 dark:text-gray-200 placeholder:text-gray-400 dark:placeholder:text-gray-500',
              rounded: 'rounded-full',
            }"
            @keydown.enter.prevent="submitComment"
          />
        </div>
        <div class="flex items-center gap-2">
          <UIcon
            v-if="!global.userinfo.token"
            class="text-gray-500 dark:text-gray-400 w-6 h-6 cursor-pointer"
            :name="showUserInfo ? 'weui-keyboard-outlined' : 'i-ep-user'"
            @click="toggleUserInfo"
          />
          <UIcon
            class="text-gray-500 dark:text-gray-400 w-6 h-6 cursor-pointer"
            :name="showEmoji ? 'weui-keyboard-outlined' : 'i-weui-sticker-outlined'"
            @click="toggleEmoji"
          />
          <UButton
            :disabled="!commentContent.trim()"
            :color="commentContent.trim() ? 'primary' : 'gray'"
            size="sm"
            class="rounded-full px-4"
            @click="submitComment"
          >
            发送
          </UButton>
        </div>
      </div>
      <!-- 表情面板 -->
      <div v-if="showEmoji" class="mt-2 pt-2 border-t border-gray-100 dark:border-neutral-700">
        <Emoji @selected="addEmoji" />
      </div>
      <!-- 游客信息输入 -->
      <div v-if="showUserInfo && !global.userinfo.token" class="mt-3 grid grid-cols-1 gap-2 md:grid-cols-3">
        <UInput placeholder="姓名" v-model="localCommentUserinfo.username" size="sm" />
        <UInput placeholder="网站" v-model="localCommentUserinfo.website" size="sm" />
        <UInput placeholder="邮箱" v-model="localCommentUserinfo.email" size="sm" />
      </div>
    </div>

    <!-- 删除确认对话框 -->
    <UModal v-model="showDeleteModal">
      <UCard>
        <template #header>
          <h3 class="text-lg font-semibold text-gray-800 dark:text-gray-200">确认删除</h3>
        </template>
        <p class="text-gray-600 dark:text-gray-400">确定要删除此内容吗？此操作不可恢复。</p>
        <div class="flex justify-end gap-3 mt-4">
          <UButton color="gray" @click="showDeleteModal = false">取消</UButton>
          <UButton :loading="deleting" color="red" @click="doDelete">删除</UButton>
        </div>
      </UCard>
    </UModal>
  </div>
</template>

<script setup lang="ts">
import type { MemoVO, CommentVO, SysConfigVO, UserVO } from '~/types'
import { toast } from 'vue-sonner'
import { memoChangedEvent, messageChangedEvent, memoReloadEvent } from '~/event'
import { useGlobalState } from '~/store'
import { md, getGuestId } from '~/utils'
import { useStorage } from '@vueuse/core'
import Emoji from '~/components/Emoji.vue'
import UploadImagePreview from '~/components/UploadImagePreview.vue'
import ExternalUrlPreview from '~/components/ExternalUrlPreview.vue'
import MusicPreview from '~/components/MusicPreview.vue'
import VideoPreview from '~/components/VideoPreview.vue'
import VideoPreviewIframe from '~/components/VideoPreviewIframe.vue'

const props = defineProps<{
  memo: MemoVO
}>()

const item = computed(() => props.memo)
const sysConfig = useState<SysConfigVO>('sysConfig')
const global = useGlobalState()
const router = useRouter()
const { y } = useWindowScroll()

// ==================== 点赞相关 ====================
const liked = ref(false)
const likeInfo = ref<{ id: number | string; name: string; avatarUrl?: string }[]>([])
const likeNum = ref(0)
const isLoading = ref(false)
const userAvatarCache = ref<Map<number, string>>(new Map())

const visibleLikeInfo = computed(() => {
  if (!likeInfo.value) return []
  return likeInfo.value.filter((info) => info.name && info.name !== info.id)
})

const getLikeAvatar = (like: { id: number | string; name: string; avatarUrl?: string }) => {
  if (like.avatarUrl) return like.avatarUrl
  if (typeof like.id === 'number') {
    const cached = userAvatarCache.value.get(like.id)
    if (cached) return cached
    fetchUserAvatar(like.id)
    return item.value.user.avatarUrl || `https://api.dicebear.com/7.x/avataaars/svg?seed=${like.id}`
  }
  return `https://api.dicebear.com/7.x/avataaars/svg?seed=${like.id}`
}

const fetchUserAvatar = async (userId: number) => {
  if (userAvatarCache.value.has(userId)) return userAvatarCache.value.get(userId)
  try {
    const user = await useMyFetch<UserVO>(`/user/get?id=${userId}`)
    if (user?.avatarUrl) {
      userAvatarCache.value.set(userId, user.avatarUrl)
      return user.avatarUrl
    }
  } catch (error) {
    console.error('获取用户头像失败:', error)
  }
  return null
}

const toggleLike = async () => {
  if (isLoading.value) return
  isLoading.value = true
  try {
    const guestId = await getGuestId()
    if (!guestId) return
    let params = `id=${item.value.id}&guestId=${guestId}`
    const guestName = localCommentUserinfo.value.username
    if (guestName) params += `&guestName=${encodeURIComponent(guestName)}`

    if (liked.value) {
      if (!global.value.userinfo.token) {
        toast.warning('访客不允许取消点赞！')
        return
      }
      await useMyFetch(`/like/remove?${params}`)
      liked.value = false
      likeNum.value--
      likeInfo.value = likeInfo.value.filter(
        (l) => l.id !== (global.value.userinfo.token ? global.value.userinfo.id : guestId)
      )
      toast.success('取消点赞成功')
    } else {
      if (sysConfig.value.enableGoogleRecaptcha) {
        await new Promise<void>((resolve) => {
          grecaptcha.ready(() => {
            grecaptcha.execute(sysConfig.value.googleSiteKey, { action: 'newComment' }).then(async (token) => {
              await useMyFetch(`/like/add?${params}&token=${token}`)
              resolve()
            })
          })
        })
      } else {
        await useMyFetch(`/like/add?${params}`)
      }
      liked.value = true
      likeNum.value++
      toast.success('点赞成功')
    }
    memoChangedEvent.emit(item.value.id)
    if (global.value.userinfo.id !== item.value.userId) {
      messageChangedEvent.emit(liked.value ? 1 : -1)
    }
  } catch (error) {
    console.error('点赞操作失败:', error)
    toast.error('操作失败，请稍后重试')
  } finally {
    isLoading.value = false
  }
}

const getLike = async () => {
  const guestId = await getGuestId()
  if (!guestId) return
  try {
    const response = await useMyFetch<{
      likes: { id: number | string; name: string; avatarUrl?: string }[]
      total: number
    }>(`/like/get?id=${item.value.id}&guestId=${guestId}`)
    likeInfo.value = (response.likes || []).sort((a, b) => {
      return Number(typeof b.id === 'number') - Number(typeof a.id === 'number')
    })
    likeNum.value = response.total
    likeInfo.value.forEach((like) => {
      if (typeof like.id === 'number' && like.avatarUrl) {
        userAvatarCache.value.set(like.id, like.avatarUrl)
      }
    })
    if (global.value.userinfo.token) {
      liked.value = likeInfo.value?.some((info) => info.id === global.value.userinfo.id) || false
    } else {
      liked.value = likeInfo.value?.some((info) => info.id === guestId) || false
    }
  } catch (error) {
    console.error('获取点赞信息失败:', error)
  }
}

// ==================== 评论相关 ====================
const commentContent = ref('')
const replyTo = ref('')
const replyEmail = ref('')
const showEmoji = ref(false)
const showUserInfo = ref(false)
const commentInputRef = ref()

const localCommentUserinfo = useStorage('localCommentUserinfo', {
  username: '',
  website: '',
  email: '',
})

const showCommentInput = () => {
  replyTo.value = ''
  replyEmail.value = ''
  commentInputRef.value?.$el?.querySelector('textarea')?.focus()
}

const replyComment = (comment: CommentVO) => {
  replyTo.value = comment.username
  replyEmail.value = comment.email || ''
  commentInputRef.value?.$el?.querySelector('textarea')?.focus()
}

const toggleEmoji = () => {
  showEmoji.value = !showEmoji.value
}

const toggleUserInfo = () => {
  showUserInfo.value = !showUserInfo.value
}

const addEmoji = (emoji: string) => {
  commentContent.value += emoji
}

const submitComment = async () => {
  if (!commentContent.value.trim()) return
  if (commentContent.value.length > sysConfig.value.maxCommentLength) {
    toast.error(`评论字数超过限制长度: ${sysConfig.value.maxCommentLength}`)
    return
  }
  try {
    const guestId = await getGuestId()
    if (!guestId) return
    const params = {
      memoId: item.value.id,
      content: commentContent.value,
      replyTo: replyTo.value,
      replyEmail: replyEmail.value,
      username: localCommentUserinfo.value.username,
      website: localCommentUserinfo.value.website,
      email: localCommentUserinfo.value.email,
      guestId: guestId,
    }
    if (sysConfig.value.enableGoogleRecaptcha) {
      await new Promise<void>((resolve) => {
        grecaptcha.ready(() => {
          grecaptcha.execute(sysConfig.value.googleSiteKey, { action: 'newComment' }).then(async (token) => {
            await useMyFetch('/comment/add', { ...params, token })
            resolve()
          })
        })
      })
    } else {
      await useMyFetch('/comment/add', params)
    }
    toast.success('评论成功')
    commentContent.value = ''
    replyTo.value = ''
    showEmoji.value = false
    memoChangedEvent.emit(item.value.id)
    if (global.value.userinfo.id !== item.value.userId) {
      messageChangedEvent.emit(1)
    }
  } catch (error) {
    console.error('评论失败:', error)
    toast.error('评论失败，请稍后重试')
  }
}

const removeComment = async (commentId: number) => {
  try {
    await useMyFetch(`/comment/remove?id=${commentId}`)
    toast.success('删除成功')
    memoChangedEvent.emit(item.value.id)
    if (global.value.userinfo.id !== item.value.userId) {
      messageChangedEvent.emit(-1)
    }
  } catch (error) {
    console.error('删除评论失败:', error)
    toast.error('删除失败')
  }
}

// ==================== 工具栏 ====================
const showToolbar = ref(false)
const toolbarRef = ref(null)

onClickOutside(toolbarRef, () =>
  setTimeout(() => {
    showToolbar.value = false
  }, 10)
)

// ==================== 计算属性 ====================
const extJSON = computed(() => {
  try {
    return JSON.parse(item.value.ext || '{}')
  } catch {
    return {}
  }
})

const imgConfigs = computed(() => item.value.imgConfigs || [])

const tags = computed(() => {
  const tagsStr = item.value.tags
  if (!tagsStr) return []
  return tagsStr.split(',').filter(Boolean)
})

const content = computed(() => {
  if (item.value.content) {
    try {
      return md.render(item.value.content)
    } catch (e) {
      return '内容渲染错误'
    }
  }
  return ''
})

// ==================== 工具方法 ====================
const formatTime = (time: string) => {
  if (sysConfig.value.timeFormat === 'timeAgo') {
    return useDayjs()(time).fromNow()
  }
  return useDayjs()(time).format('YYYY-MM-DD HH:mm')
}

const formatViewCount = (count: number) => {
  if (count >= 10000) {
    return (count / 10000).toFixed(1).replace(/\.0$/, '') + 'w'
  }
  if (count >= 1000) {
    return (count / 1000).toFixed(1).replace(/\.0$/, '') + 'k'
  }
  return count.toString()
}

const getAvatarColor = (username: string) => {
  const colors = ['#EF4444', '#F97316', '#F59E0B', '#84CC16', '#10B981', '#06B6D4', '#3B82F6', '#6366F1', '#8B5CF6', '#EC4899']
  let hash = 0
  for (let i = 0; i < username.length; i++) {
    hash = username.charCodeAt(i) + ((hash << 5) - hash)
  }
  return colors[Math.abs(hash) % colors.length]
}

const renderedCommentContent = (content: string) => {
  return md.renderInline(content || '')
}

const formatWebsite = (website: string) => {
  if (/^https?:\/\//i.test(website)) return website
  return `http://${website}`
}

// ==================== 导航和操作 ====================
const moreToolbar = ref(false)
const showDeleteModal = ref(false)
const deleting = ref(false)

const goBack = () => {
  if (window.history.length > 1) {
    router.back()
  } else {
    navigateTo('/')
  }
}

const go2Edit = (id: number) => {
  navigateTo(`/edit/${id}`)
}

const setPinned = async (id: number) => {
  try {
    await useMyFetch(`/memo/setPinned?id=${id}`)
    toast.success('操作成功')
    moreToolbar.value = false
    memoReloadEvent.emit()
  } catch (error) {
    toast.error('操作失败')
  }
}

const confirmDelete = () => {
  showDeleteModal.value = true
  moreToolbar.value = false
}

const doDelete = async () => {
  if (!item.value) return
  deleting.value = true
  try {
    await useMyFetch(`/memo/remove?id=${item.value.id}`)
    toast.success('删除成功')
    showDeleteModal.value = false
    navigateTo('/')
  } catch (error) {
    toast.error('删除失败')
  } finally {
    deleting.value = false
  }
}

// ==================== 生命周期 ====================
onMounted(() => {
  getLike()
})

// 监听外部事件
memoChangedEvent.on(() => {
  getLike()
})
</script>

<style scoped>
.markdown-content :deep(p) {
  margin-bottom: 0.5rem;
}
.markdown-content :deep(p:last-child) {
  margin-bottom: 0;
}
</style>
