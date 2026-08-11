<template>
  <div v-if="item" class="min-h-screen bg-gray-100 dark:bg-neutral-900">
    <div v-if="moreToolbar" class="fixed inset-0 bg-gray-900/60 backdrop-blur-sm z-[100]" @click="moreToolbar = false"></div>

    <div v-if="global.userinfo.id === 1 || global.userinfo.id === item.userId" class="fixed top-4 right-4 md:right-[calc(50%-283px+16px)] z-[101]">
      <UIcon name="i-weui-more-filled" class="w-5 h-5 cursor-pointer"
        :class="{ 'text-[#202020] dark:text-[#F5F5F5]': y > 100, 'text-gray-800 dark:text-gray-100': y <= 100 }"
        @click="moreToolbar = !moreToolbar" />
    </div>

    <div v-if="moreToolbar" class="fixed top-14 right-4 md:right-[calc(50%-283px+16px)] w-56 bg-white dark:bg-neutral-800 rounded-xl shadow-xl z-[101] overflow-hidden border border-gray-100 dark:border-neutral-700">
      <div class="px-4 py-3 border-b border-gray-100 dark:border-neutral-700">
        <h3 class="text-base font-medium text-center text-gray-800 dark:text-gray-200">操作选项</h3>
      </div>
      <div class="p-2 space-y-1">
        <div v-if="global.userinfo.id === 1" class="flex items-center gap-4 p-3 rounded-lg hover:bg-gray-50 dark:hover:bg-neutral-700 cursor-pointer transition-colors" @click="setPinned(item.id)">
          <div class="w-10 h-10 rounded-full bg-blue-100 dark:bg-blue-900/30 flex items-center justify-center flex-shrink-0">
            <UIcon class="w-5 h-5 text-blue-600 dark:text-blue-400" name="i-carbon-pin" />
          </div>
          <div class="flex-1">
            <div class="text-base text-gray-800 dark:text-gray-200">{{ item.pinned ? '取消置顶' : '置顶' }}</div>
            <div class="text-xs text-gray-500 dark:text-gray-400">{{ item.pinned ? '取消此置顶' : '置顶到顶部' }}</div>
          </div>
          <UIcon class="w-5 h-5 text-gray-400" name="i-carbon-chevron-right" />
        </div>
        <div v-if="global.userinfo.id === item.userId" class="flex items-center gap-4 p-3 rounded-lg hover:bg-gray-50 dark:hover:bg-neutral-700 cursor-pointer transition-colors" @click="go2Edit(item.id)">
          <div class="w-10 h-10 rounded-full bg-green-100 dark:bg-green-900/30 flex items-center justify-center flex-shrink-0">
            <UIcon class="w-5 h-5 text-green-600 dark:text-green-400" name="i-weui-pencil-outlined" />
          </div>
          <div class="flex-1">
            <div class="text-base text-gray-800 dark:text-gray-200">编辑</div>
            <div class="text-xs text-gray-500 dark:text-gray-400">修改此内容</div>
          </div>
          <UIcon class="w-5 h-5 text-gray-400" name="i-carbon-chevron-right" />
        </div>
        <div v-if="global.userinfo.id === 1 || global.userinfo.id === item.userId" class="flex items-center gap-4 p-3 rounded-lg hover:bg-gray-50 dark:hover:bg-neutral-700 cursor-pointer transition-colors" @click="confirmDelete">
          <div class="w-10 h-10 rounded-full bg-red-100 dark:bg-red-900/30 flex items-center justify-center flex-shrink-0">
            <UIcon class="w-5 h-5 text-red-600 dark:text-red-400" name="i-weui-delete-outlined" />
          </div>
          <div class="flex-1">
            <div class="text-base text-gray-800 dark:text-gray-200">删除</div>
            <div class="text-xs text-gray-500 dark:text-gray-400">此操作不可逆</div>
          </div>
          <UIcon class="w-5 h-5 text-gray-400" name="i-carbon-chevron-right" />
        </div>
      </div>
    </div>

    <div class="w-full md:w-[567px] mx-auto min-h-screen bg-white dark:bg-neutral-800">
      <div :class="{ 'backdrop-blur-md text-[#202020] dark:text-[#F5F5F5]': y > 100, 'text-gray-800 dark:text-gray-100': y <= 100 }"
        class="bg-[#F5F5F5] dark:bg-[#202020] sticky top-0 z-50 flex items-center justify-between p-4 transition-all duration-300">
        <div class="flex items-center gap-3">
          <UIcon @click="goBack" name="i-carbon-chevron-left" class="w-5 h-5 cursor-pointer" />
          <span class="text-base font-medium">详情</span>
        </div>
      </div>

      <div class="p-4 pb-24 text-[15px]">
        <div class="flex gap-2">
          <div class="flex-shrink-0">
            <NuxtLink :to="`/user/${item.user.id}`">
              <div :class="[avatarClass, 'w-10 h-10 overflow-hidden']">
                <img :src="item.user.avatarUrl" alt="Avatar" class="w-full h-full object-cover" />
              </div>
            </NuxtLink>
          </div>
          <div class="flex flex-col gap-1 flex-1">
            <NuxtLink :to="`/user/${item.user.id}`" class="text-[#576b95] font-medium text-base cursor-pointer">{{ item.user.nickname }}</NuxtLink>
            <div v-if="item.title" class="font-bold mt-1 dark:text-white">{{ item.title }}</div>
            <div class="markdown-content" v-html="content"></div>
            <div v-if="imgConfigs.length > 0" class="mt-2"><UploadImagePreview :imgConfigs="imgConfigs" /></div>
            <ExternalUrlPreview v-if="item.externalFavicon && item.externalTitle" :favicon="item.externalFavicon" :title="item.externalTitle" :url="item.externalUrl" />
            <MusicPreview v-if="extJSON.music?.id" v-bind="extJSON.music" />
            <VideoPreviewIframe v-if="extJSON.video?.type === 'bilibili' && extJSON.video.value" :url="extJSON.video.value" />
            <VideoPreview v-if="extJSON.video?.type === 'online' && extJSON.video.value" :url="extJSON.video.value" />

            <div v-if="tags.length > 0" class="flex flex-wrap gap-2 mt-3">
              <NuxtLink v-for="(tag, index) in tags" :key="index" :to="`/tags/${item.user.username}/${tag}`">
                <UBadge size="sm" color="gray" variant="soft" :class="tagBadgeClass">
                  <UIcon name="i-carbon-hashtag" /><span class="text-gray-700 dark:text-gray-200">{{ tag }}</span>
                </UBadge>
              </NuxtLink>
            </div>

            <div class="flex justify-between items-center mt-3 relative">
              <div class="flex text-xs text-[#9DA4B0] items-center gap-2">
                <span>{{ formatTime(item.createdAt) }}</span>
                <div v-if="item.location" class="flex items-center gap-0.5"><UIcon name="i-carbon-location" /><span>{{ formatLocation(item.location) }}</span></div>
                <UBadge v-if="item.pinned" size="xs" color="yellow" variant="soft" class="mr-1">
                  <UIcon name="i-carbon-pin-filled" class="w-3 h-3 mr-0.5" />置顶
                </UBadge>
                <UIcon v-if="item.showType === 0" name="i-carbon-locked" />
              </div>
              <div @click="showToolbar = !showToolbar" class="px-2 py-1 bg-[#f7f7f7] dark:bg-slate-700 hover:bg-[#dedede] cursor-pointer rounded flex items-center justify-center">
                <img class="w-3 h-3" :src="moreIconSvg" />
              </div>
              <div v-if="showToolbar" ref="toolbarRef" class="absolute top-[-8px] right-[32px] bg-[#4c4c4c] rounded text-white p-2 z-20 whitespace-nowrap">
                <div class="flex flex-row gap-2">
                  <div class="flex flex-row gap-1 cursor-pointer items-center px-4" @click="handleLike">
                    <UIcon v-if="liked" name="i-weui-like-filled" class="w-5 h-5 text-red-400" />
                    <UIcon v-else name="i-weui-like-outlined" class="w-5 h-5" />
                    <div>{{ liked ? '取消' : '赞' }}</div>
                  </div>
                  <template v-if="sysConfig.enableComment">
                    <span class="bg-[#6b7280] h-[20px] w-[1px]"></span>
                    <div class="flex flex-row gap-1 cursor-pointer items-center px-4" @click="openDetailCommentInput">
                      <UIcon name="i-weui-comment-outlined" class="w-5 h-5 relative" /><div>评论</div>
                    </div>
                  </template>
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- 互动与评论区 -->
        <div v-if="(likeInfo?.length > 0) || item.viewCount || (sysConfig.enableComment && item.comments?.length > 0)" class="mt-3 bg-gray-50 dark:bg-neutral-700/50 rounded-lg p-3">
          <!-- 互动区（点赞 + 阅读量） -->
          <div v-if="(likeInfo?.length > 0) || item.viewCount">
            <div v-if="item.viewCount || likeInfo?.length > 0" class="flex items-center justify-between mb-2">
              <div class="flex items-center gap-2">
                <UIcon name="i-carbon-favorite" class="w-4 h-4 text-red-500" />
                <span v-if="guestLikeNum > 0" class="text-xs text-gray-500 dark:text-gray-400">{{ guestLikeNum }} 人觉得很赞</span>
                <span v-else class="text-xs text-gray-500 dark:text-gray-400">一赞之缘，香沁心田</span>
              </div>
              <div v-if="item.viewCount" class="flex items-center gap-2" :class="{ 'ml-auto': likeInfo?.length > 0 }">
                <span class="text-xs text-gray-500 dark:text-gray-400">{{ formatViewCount(item.viewCount) }} 阅读</span>
              </div>
            </div>
            <div v-if="likeInfo?.length > 0" class="flex flex-wrap gap-1.5">
              <template v-for="like in visibleLikeInfo.slice(0, 30)" :key="like.id">
                <img v-if="like.avatarUrl" :src="like.avatarUrl" class="w-7 h-7 rounded-sm object-cover" :title="like.name || '访客'" />
                <div v-else-if="like.name && like.name !== String(like.id)" class="w-7 h-7 rounded-sm flex items-center justify-center text-xs font-medium text-white" :style="{ backgroundColor: getAvatarColor(like.name) }" :title="like.name">{{ like.name.charAt(0).toUpperCase() }}</div>
                <div v-else class="w-7 h-7 rounded-sm bg-gray-200 dark:bg-neutral-600 flex items-center justify-center" :title="like.name || '访客'"><UIcon name="i-weui-me-outlined" class="w-4 h-4 text-gray-400 dark:text-gray-500" /></div>
              </template>
              <div v-if="likeInfo.length > 30" class="w-7 h-7 rounded-sm bg-gray-200 dark:bg-neutral-600 flex items-center justify-center text-xs text-gray-500 dark:text-gray-400">+{{ likeInfo.length - 30 }}</div>
            </div>
          </div>

          <!-- 评论区 -->
          <div v-if="sysConfig.enableComment && item.comments?.length > 0" :class="{ 'mt-4': (likeInfo?.length > 0) || item.viewCount }">
            <div class="text-[15px] font-bold text-gray-900 dark:text-white mb-4">评论 {{ item.comments.length }}</div>
            <div class="space-y-4">
              <!-- 评论 -->
              <div v-for="comment in rootComments" :key="comment.id" class="flex gap-2.5 items-start">
                <div class="flex-shrink-0 w-8">
                  <img v-if="comment.avatarUrl" :src="comment.avatarUrl" class="w-8 h-8 rounded object-cover" />
                  <div v-else-if="comment.username && comment.username !== '游客'" class="w-8 h-8 rounded flex items-center justify-center text-xs font-medium text-white" :style="{ backgroundColor: getAvatarColor(comment.username) }">{{ comment.username.charAt(0).toUpperCase() }}</div>
                  <div v-else class="w-8 h-8 rounded bg-gray-200 dark:bg-neutral-600 flex items-center justify-center"><UIcon name="i-weui-me-outlined" class="w-4 h-4 text-gray-400" /></div>
                </div>
                <div class="flex-1 min-w-0">
                  <div class="flex items-start justify-between gap-2">
                    <div class="flex items-start gap-1.5 text-[13px] min-w-0 flex-wrap">
                      <NuxtLink v-if="comment.author" :to="`/user/${comment.author}`" class="text-[#576b95] font-bold hover:underline truncate">{{ comment.username }}</NuxtLink>
                      <a v-else-if="comment.website" :href="formatWebsite(comment.website)" target="_blank" class="text-[#576b95] font-bold hover:underline truncate">{{ comment.username }}</a>
                      <span v-else class="text-[#576b95] font-bold truncate">{{ comment.username }}</span>
                      <span v-if="comment.author === item.userId" class="text-[10px] leading-none px-1 py-0.5 bg-[#07C160]/10 text-[#07C160] rounded-sm flex-shrink-0">作者</span>
                      <span v-if="comment.featured" class="text-[10px] leading-none px-1 py-0.5 bg-amber-500/10 text-amber-600 dark:text-amber-400 rounded-sm flex-shrink-0 inline-flex items-center gap-0.5"><UIcon name="i-carbon-star-filled" class="w-2.5 h-2.5" />精选</span>
                      <span class="text-gray-400 dark:text-gray-500 flex-shrink-0">{{ $dayjs(comment.createdAt).fromNow() }}</span>
                    </div>
                    <div class="flex items-start gap-0.5 flex-shrink-0">
                      <UPopover v-if="hasCommentActions(comment)" :popper="{ placement: 'bottom-end' }" mode="click">
                        <button class="text-gray-400 hover:text-gray-600 dark:hover:text-gray-300 transition-colors" title="更多">
                          <UIcon name="i-weui-more-filled" class="w-4 h-4" />
                        </button>
                        <template #panel="{ close }">
                          <div class="w-32 py-1">
                            <button v-if="canFeatureComment(comment)" @click="toggleFeature(comment); close()" class="w-full flex items-center gap-2 px-3 py-2 text-sm text-gray-700 dark:text-gray-200 hover:bg-gray-50 dark:hover:bg-neutral-700 transition-colors">
                              <UIcon :name="comment.featured ? 'i-carbon-star' : 'i-carbon-star-filled'" class="w-4 h-4" :class="comment.featured ? '' : 'text-amber-500'" />
                              <span>{{ comment.featured ? '取消精选' : '精选' }}</span>
                            </button>
                            <button v-if="canEditComment(comment)" @click="startEdit(comment); close()" class="w-full flex items-center gap-2 px-3 py-2 text-sm text-gray-700 dark:text-gray-200 hover:bg-gray-50 dark:hover:bg-neutral-700 transition-colors">
                              <UIcon name="i-weui-pencil-outlined" class="w-4 h-4" />
                              <span>编辑</span>
                            </button>
                            <button v-if="canDeleteComment(comment)" @click="removeComment(comment.id); close()" class="w-full flex items-center gap-2 px-3 py-2 text-sm text-red-500 hover:bg-gray-50 dark:hover:bg-neutral-700 transition-colors">
                              <UIcon name="i-weui-delete-outlined" class="w-4 h-4" />
                              <span>删除</span>
                            </button>
                          </div>
                        </template>
                      </UPopover>
                    </div>
                  </div>
                  <div
                    v-if="editingCommentId !== comment.id"
                    class="text-[15px] text-gray-900 dark:text-gray-100 leading-snug break-all comment-content border-b border-gray-100 dark:border-gray-600 pb-1"
                    :class="{ 'cursor-pointer': !isSelfComment(comment) }"
                    @click="handleCommentClick(comment)"
                  >
                    <span v-html="renderedCommentContent(comment.content)"></span>
                  </div>
                  <CommentEditBox
                    v-else
                    v-model:content="editContent"
                    :saving="editSaving"
                    :maxlength="sysConfig.maxCommentLength || 2000"
                    @save="saveEdit"
                    @cancel="cancelEdit"
                  />
                </div>
              </div>
              <!-- 回复 -->
              <div v-if="replyComments.length > 0" class="space-y-4">
                <div v-for="comment in replyComments" :key="comment.id" class="flex gap-2.5 items-start">
                  <div class="flex-shrink-0 w-8">
                    <img v-if="comment.avatarUrl" :src="comment.avatarUrl" class="w-8 h-8 rounded object-cover" />
                    <div v-else-if="comment.username && comment.username !== '游客'" class="w-8 h-8 rounded flex items-center justify-center text-xs font-medium text-white" :style="{ backgroundColor: getAvatarColor(comment.username) }">{{ comment.username.charAt(0).toUpperCase() }}</div>
                    <div v-else class="w-8 h-8 rounded bg-gray-200 dark:bg-neutral-600 flex items-center justify-center"><UIcon name="i-weui-me-outlined" class="w-4 h-4 text-gray-400" /></div>
                  </div>
                  <div class="flex-1 min-w-0">
                    <div class="flex items-start justify-between gap-2">
                      <div class="flex items-start gap-1.5 text-[13px] min-w-0 flex-wrap">
                        <NuxtLink v-if="comment.author" :to="`/user/${comment.author}`" class="text-[#576b95] font-bold hover:underline truncate">{{ comment.username }}</NuxtLink>
                        <a v-else-if="comment.website" :href="formatWebsite(comment.website)" target="_blank" class="text-[#576b95] font-bold hover:underline truncate">{{ comment.username }}</a>
                        <span v-else class="text-[#576b95] font-bold truncate">{{ comment.username }}</span>
                        <span v-if="comment.author === item.userId" class="text-[10px] leading-none px-1 py-0.5 bg-[#07C160]/10 text-[#07C160] rounded-sm flex-shrink-0">作者</span>
                        <span v-if="comment.featured" class="text-[10px] leading-none px-1 py-0.5 bg-amber-500/10 text-amber-600 dark:text-amber-400 rounded-sm flex-shrink-0 inline-flex items-center gap-0.5"><UIcon name="i-carbon-star-filled" class="w-2.5 h-2.5" />精选</span>
                        <span class="text-gray-400 dark:text-gray-500 flex-shrink-0">{{ $dayjs(comment.createdAt).fromNow() }}</span>
                      </div>
                      <div class="flex items-start gap-0.5 flex-shrink-0">
                        <UPopover v-if="hasCommentActions(comment)" :popper="{ placement: 'bottom-end' }" mode="click">
                          <button class="text-gray-400 hover:text-gray-600 dark:hover:text-gray-300 transition-colors" title="更多">
                            <UIcon name="i-weui-more-filled" class="w-4 h-4" />
                          </button>
                          <template #panel="{ close }">
                            <div class="w-32 py-1">
                              <button v-if="canFeatureComment(comment)" @click="toggleFeature(comment); close()" class="w-full flex items-center gap-2 px-3 py-2 text-sm text-gray-700 dark:text-gray-200 hover:bg-gray-50 dark:hover:bg-neutral-700 transition-colors">
                                <UIcon :name="comment.featured ? 'i-carbon-star' : 'i-carbon-star-filled'" class="w-4 h-4" :class="comment.featured ? '' : 'text-amber-500'" />
                                <span>{{ comment.featured ? '取消精选' : '精选' }}</span>
                              </button>
                              <button v-if="canEditComment(comment)" @click="startEdit(comment); close()" class="w-full flex items-center gap-2 px-3 py-2 text-sm text-gray-700 dark:text-gray-200 hover:bg-gray-50 dark:hover:bg-neutral-700 transition-colors">
                                <UIcon name="i-weui-pencil-outlined" class="w-4 h-4" />
                                <span>编辑</span>
                              </button>
                              <button v-if="canDeleteComment(comment)" @click="removeComment(comment.id); close()" class="w-full flex items-center gap-2 px-3 py-2 text-sm text-red-500 hover:bg-gray-50 dark:hover:bg-neutral-700 transition-colors">
                                <UIcon name="i-weui-delete-outlined" class="w-4 h-4" />
                                <span>删除</span>
                              </button>
                            </div>
                          </template>
                        </UPopover>
                      </div>
                    </div>
                    <div
                      v-if="editingCommentId !== comment.id"
                      class="text-[15px] text-gray-900 dark:text-gray-100 leading-snug break-all comment-content border-b border-gray-100 dark:border-gray-600 pb-1"
                      :class="{ 'cursor-pointer': !isSelfComment(comment) }"
                      @click="handleCommentClick(comment)"
                    >
                      <template v-if="comment.replyTo">
                        <span class="text-gray-500 dark:text-gray-400">回复 </span><span class="text-[#576b95]">{{ comment.replyTo }}</span><span class="text-gray-500 dark:text-gray-400">: </span>
                      </template>
                      <span v-html="renderedCommentContent(comment.content)"></span>
                    </div>
                    <CommentEditBox
                      v-else
                      v-model:content="editContent"
                      :saving="editSaving"
                      :maxlength="sysConfig.maxCommentLength || 2000"
                      @save="saveEdit"
                      @cancel="cancelEdit"
                    />
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>

    <CommentBox 
      v-if="sysConfig.enableComment" 
      ref="commentBoxRef"
      :comment-id="0" 
      :memo-id="item.id" 
      :memo-user-id="item.user.id"
      :reply-to="replyTo"
      :reply-email="replyEmail"
      :is-detail-page="true"
      class="transition-transform duration-300 ease-in-out"
      :class="{ 'translate-y-full': !showCommentBox }"
    />

    <UModal
      v-model="showDeleteModal"
      :ui="{
        container: 'flex justify-center items-center backdrop-blur-sm',
        width: 'sm:max-w-md',
        rounded: 'rounded-xl',
        shadow: 'shadow-2xl'
      }"
    >
      <div class="bg-white dark:bg-gray-800 rounded-xl overflow-hidden">
        <div class="px-6 py-4 border-b border-gray-100 dark:border-gray-700">
          <div class="flex items-center gap-3">
            <div class="w-10 h-10 rounded-full bg-red-100 dark:bg-red-900/30 flex items-center justify-center flex-shrink-0">
              <UIcon name="i-weui-delete-outlined" class="w-5 h-5 text-red-600 dark:text-red-400" />
            </div>
            <div>
              <h3 class="text-base font-medium text-gray-900 dark:text-white">{{ deleteConfig.title }}</h3>
              <p class="text-xs text-gray-500 dark:text-gray-400">此操作不可逆</p>
            </div>
          </div>
        </div>
        <div class="p-6">
          <p class="text-sm text-gray-600 dark:text-gray-400 mb-6">{{ deleteConfig.message }}</p>
          <div class="flex justify-end gap-3">
            <UButton color="gray" variant="ghost" @click="showDeleteModal = false">取消</UButton>
            <UButton :loading="deleting" color="red" @click="doDelete">确认</UButton>
          </div>
        </div>
      </div>
    </UModal>

  </div>
</template>

<script setup lang="ts">
import type { ExtDTO, MemoVO, SysConfigVO, CommentVO } from "~/types"
import { toast } from "vue-sonner"
import { memoChangedEvent, memoReloadEvent, messageChangedEvent } from "~/event"
import CommentEditBox from "~/components/CommentEditBox.vue"
import { useGlobalState } from "~/store"
import { useWindowScroll, onClickOutside } from "@vueuse/core";
import { formatViewCount, getAvatarColor, formatLocation, parseTags, parseExtJSON, renderMarkdown, renderMarkdownInline, formatWebsite, useLike } from "~/utils"
import { nextTick } from "vue"

const props = defineProps<{ memo: MemoVO }>()

const item = computed(() => props.memo)
const sysConfig = useState<SysConfigVO>("sysConfig")
const router = useRouter()
const global = useGlobalState()
const { y } = useWindowScroll()

const extJSON = computed(() => parseExtJSON<ExtDTO>(props.memo.ext))
const imgConfigs = computed(() => item.value.imgConfigs || [])
const tags = computed(() => parseTags(item.value.tags))
const content = computed(() => renderMarkdown(item.value.content || ''))

const avatarClass = computed(() => {
  return sysConfig.value?.useCircleAvatar ? 'rounded-full' : 'rounded'
})

const moreIconSvg = "data:image/svg+xml,%3csvg%20t='1709204592505'%20class='icon'%20viewBox='0%200%201024%201024'%20version='1.1'%20xmlns='http://www.w3.org/2000/svg'%20p-id='16237'%20width='16'%20height='16'%3e%3cpath%20d='M229.2%20512m-140%200a140%20140%200%201%200%20280%200%20140%20140%200%201%200-280%200Z'%20p-id='16238'%20fill='%238a8a8a'%3e%3c/path%3e%3cpath%20d='M794.8%20512m-140%200a140%20140%200%201%200%20280%200%20140%20140%200%201%200-280%200Z'%20p-id='16239'%20fill='%238a8a8a'%3e%3c/path%3e%3c/svg%3e"
const tagBadgeClass = "px-3 py-1.5 text-xs transition-all duration-300 hover:scale-105 hover:shadow-lg cursor-pointer bg-gradient-to-r from-gray-50 to-gray-100 dark:from-gray-800/50 dark:to-gray-700/50 hover:from-gray-100 hover:to-gray-200 dark:hover:from-gray-700/70 dark:hover:to-gray-600/70 border border-gray-200/50 dark:border-gray-600/30"

const showToolbar = ref(false)
const toolbarRef = ref(null)
onClickOutside(toolbarRef, () => { setTimeout(() => { showToolbar.value = false }, 10) })

// 使用点赞 composable
const memoIdRef = computed(() => item.value.id)
const userIdRef = computed(() => item.value.userId)
const { liked, likeInfo, likeNum, visibleLikeInfo, guestLikeNum, handleLike, getLike } = useLike(memoIdRef, userIdRef)

const replyTo = ref('')
const replyEmail = ref('')
const commentBoxRef = ref()

// 详情页底部评论框随滚动方向自动隐藏/显示
const showCommentBox = ref(true)
const lastScrollY = ref(0)
watch(y, (newY) => {
  const delta = newY - lastScrollY.value
  if (delta > 10 && newY > 100) {
    showCommentBox.value = false
  } else if (delta < -10) {
    showCommentBox.value = true
  }
  lastScrollY.value = newY
})

const openDetailCommentInput = () => { 
  replyTo.value = ''
  replyEmail.value = ''
  showCommentBox.value = true
  nextTick(() => commentBoxRef.value?.focusInput())
}
const replyComment = (comment: CommentVO) => { 
  replyTo.value = comment.username
  replyEmail.value = comment.email || ''
  showCommentBox.value = true
  nextTick(() => commentBoxRef.value?.focusInput())
}
const isSelfComment = (comment: CommentVO) => {
  return global.value.userinfo.id && global.value.userinfo.id === Number(comment.author)
}
const handleCommentClick = (comment: CommentVO) => {
  if (!isSelfComment(comment)) {
    replyComment(comment)
  }
}

// 删除相关状态
const moreToolbar = ref(false)
const showDeleteModal = ref(false)
const deleting = ref(false)
const deleteType = ref<'memo' | 'comment'>('memo')
const pendingDeleteId = ref<number | null>(null)

// 删除弹框配置
const deleteConfig = computed(() => {
  if (deleteType.value === 'comment') {
    return {
      title: '删除评论',
      message: '确定要删除这条评论吗？'
    }
  }
  return {
    title: '确认删除',
    message: '确定要删除此内容吗？'
  }
})

const goBack = () => {
  // 如果没有来源页（直接访问）或历史记录只有1条，直接返回首页
  if (!document.referrer || window.history.length <= 1) {
    navigateTo('/')
  } else {
    // 尝试返回上一页，如果失败则返回首页
    router.back()
    setTimeout(() => {
      // 如果用户已经在同一页面没有移动，则跳转到首页
      if (window.history.length <= 1) {
        navigateTo('/')
      }
    }, 100)
  }
}
const go2Edit = (id: number) => navigateTo(`/edit/${id}`)

const setPinned = async (id: number) => {
  try { await useMyFetch(`/memo/setPinned?id=${id}`); toast.success('操作成功'); moreToolbar.value = false; memoReloadEvent.emit() }
  catch (error) { toast.error('操作失败') }
}

// 确认删除动态
const confirmDelete = () => {
  deleteType.value = 'memo'
  pendingDeleteId.value = item.value.id
  showDeleteModal.value = true
  moreToolbar.value = false
}

// 确认删除评论
const confirmDeleteComment = (commentId: number) => {
  deleteType.value = 'comment'
  pendingDeleteId.value = commentId
  showDeleteModal.value = true
}

// 评论删除入口
const removeComment = (commentId: number) => {
  confirmDeleteComment(commentId)
}

// 执行删除
const doDelete = async () => {
  if (!pendingDeleteId.value) return
  deleting.value = true
  try {
    if (deleteType.value === 'comment') {
      await useMyFetch(`/comment/remove?id=${pendingDeleteId.value}`)
      toast.success('评论已删除')
      memoChangedEvent.emit(item.value.id)
      if (global.value.userinfo.id !== item.value.userId) messageChangedEvent.emit(-1)
    } else {
      await useMyFetch(`/memo/remove?id=${pendingDeleteId.value}`)
      toast.success('删除成功')
      navigateTo('/')
    }
    showDeleteModal.value = false
  } catch (error) {
    console.error('删除失败:', error)
    toast.error('删除失败')
  } finally {
    deleting.value = false
    pendingDeleteId.value = null
  }
}

const renderedCommentContent = (content: string) => renderMarkdownInline(content)
const formatTime = (time: string) => sysConfig.value.timeFormat === 'timeAgo' ? useDayjs()(time).fromNow() : useDayjs()(time).format('YYYY-MM-DD HH:mm')

// 朋友圈风格评论区：评论在前，回复在后；精选置顶
const sortCommentsByFeatured = (comments: CommentVO[]) => {
  return [...comments].sort((a, b) => {
    if (a.featured === b.featured) {
      return new Date(b.createdAt).getTime() - new Date(a.createdAt).getTime()
    }
    return a.featured ? -1 : 1
  })
}
const rootComments = computed(() => sortCommentsByFeatured((item.value.comments || []).filter(c => !c.replyTo)))
const replyComments = computed(() => sortCommentsByFeatured((item.value.comments || []).filter(c => c.replyTo)))

/** 是否有权限删除该评论 */
const canDeleteComment = (comment: CommentVO) => {
  return global.value.userinfo.id === item.value.userId
    || global.value.userinfo.id === Number(comment.author)
    || global.value.userinfo.id === 1
}

/** 是否有权限精选该评论（动态作者或管理员） */
const canFeatureComment = (_comment: CommentVO) => {
  return global.value.userinfo.id === item.value.userId || global.value.userinfo.id === 1
}

/** 是否有权限编辑该评论（评论作者本人或管理员，访客不可编辑） */
const canEditComment = (comment: CommentVO) => {
  if (!global.value.userinfo.id || !comment.author) return false
  return global.value.userinfo.id === Number(comment.author) || global.value.userinfo.id === 1
}

/** 是否显示评论操作菜单 */
const hasCommentActions = (comment: CommentVO) => {
  return canFeatureComment(comment) || canEditComment(comment) || canDeleteComment(comment)
}

/** 切换评论精选状态 */
const toggleFeature = async (comment: CommentVO) => {
  try {
    await useMyFetch('/comment/feature', { id: comment.id, featured: !comment.featured })
    comment.featured = !comment.featured
    toast.success(comment.featured ? '已设为精选' : '已取消精选')
  } catch {
    toast.error('操作失败')
  }
}

/** 编辑评论相关状态（行内编辑） */
const editingCommentId = ref<number | null>(null)
const editingComment = ref<CommentVO | null>(null)
const editContent = ref('')
const editSaving = ref(false)

const startEdit = (comment: CommentVO) => {
  editingCommentId.value = comment.id
  editingComment.value = comment
  editContent.value = comment.content
}

const cancelEdit = () => {
  editingCommentId.value = null
  editingComment.value = null
  editContent.value = ''
}

const saveEdit = async () => {
  if (!editingComment.value) return
  const content = editContent.value.trim()
  if (!content) {
    toast.warning('评论内容不能为空')
    return
  }
  editSaving.value = true
  try {
    await useMyFetch('/comment/update', { id: editingComment.value.id, content })
    editingComment.value.content = content
    toast.success('评论已更新')
    editingCommentId.value = null
    editingComment.value = null
    editContent.value = ''
  } catch {
    toast.error('编辑失败')
  } finally {
    editSaving.value = false
  }
}

onMounted(async () => {
  await getLike()
})

memoChangedEvent.on(() => getLike())
</script>

<style scoped>
.markdown-content :deep(p) { margin-bottom: 0.5rem; }
.markdown-content :deep(p:last-child) { margin-bottom: 0; }

.comment-content :deep(p) { margin-bottom: 0; display: inline; }
</style>
