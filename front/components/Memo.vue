<template>
  <div class="relative flex gap-2 text-[15px] dark:bg-neutral-800 p-4" :class="[item.pinned ? 'bg-slate-100 dark:bg-neutral-700' : '']">
    <div class="avatar">
      <NuxtLink :to="`/memo/${item.id}`"><UAvatar :src="item.user.avatarUrl" alt="Avatar" /></NuxtLink>
    </div>
    <div class="flex flex-col gap-1 flex-1">
      <div class="username text-[#576b95] mb-1 dark:text-white flex justify-between">
        <NuxtLink class="cursor-pointer" :to="`/user/${item.user.id}`">{{ item.user.nickname }}</NuxtLink>
        <div>
          <UIcon v-if="item.pinned" name="i-carbon-pin" />
          <UIcon v-if="item.showType === 0" name="i-carbon-locked" class="text-red-500 ml-2 dark:text-white" />
        </div>
      </div>
      <div class="mb-2 relative">
        <div class="overflow-hidden">
          <div class="markdown-content" ref="contentRef" v-html="content"></div>
        </div>
        <div class="flex flex-col gap-2 mt-2">
          <ExternalUrlPreview v-if="item.externalFavicon && item.externalTitle && item.externalUrl" :favicon="item.externalFavicon" :title="item.externalTitle" :url="item.externalUrl" />
          <UploadImagePreview :imgs="item.imgs" :imgConfigs="item.imgConfigs" :memo-id="item.id" />
          <MusicPreview v-if="extJSON.music?.id" v-bind="extJSON.music" />
          <VideoPreviewIframe v-if="extJSON.video?.type === 'bilibili' && extJSON.video.value" :url="extJSON.video.value" />
          <VideoPreview v-if="extJSON.video?.type === 'online' && extJSON.video.value" :url="extJSON.video.value" />
        </div>
        <div v-if="tags.length > 0" class="flex flex-wrap gap-2 mt-3">
          <span v-for="(tag, index) in tags" :key="`tag-${index}`">
            <NuxtLink :to="`/tags/${item.user.username}/${tag}`">
              <UBadge size="sm" color="gray" variant="soft" :class="tagBadgeClass">
                <UIcon name="i-carbon-hashtag" /><span class="text-gray-700 dark:text-gray-200">{{ tag }}</span>
              </UBadge>
            </NuxtLink>
          </span>
        </div>
      </div>

      <div class="flex justify-between items-center relative">
        <div class="flex text-xs text-[#9DA4B0] items-center gap-2">
          <span>{{ formatTime(item.createdAt) }}{{ $dayjs(item.createdAt).isAfter($dayjs()) ? '，未到发布时间，仅自己可见' : '' }}</span>
          <div v-if="location" class="text-[#576b95] font-medium dark:text-white text-xs select-none flex items-center gap-0.5"><UIcon name="i-carbon-location" /><span>{{ location }}</span></div>
        </div>
        <div @click="showToolbar = !showToolbar" class="toolbar-icon px-2 py-1 bg-[#f7f7f7] dark:bg-slate-700 hover:bg-[#dedede] cursor-pointer rounded flex items-center justify-center">
          <img class="w-3 h-3" :src="moreIconSvg" />
        </div>

        <div v-if="showToolbar" ref="toolbarRef" class="absolute top-[-8px] right-[32px] bg-[#4c4c4c] rounded text-white p-2">
          <div class="flex flex-row gap-2">
            <div class="flex flex-row gap-1 cursor-pointer items-center px-4" @click="handleLike">
              <UIcon v-if="liked" name="i-weui-like-filled" class="w-5 h-5 text-red-400" />
              <UIcon v-else name="i-weui-like-outlined" class="w-5 h-5" />
              <div>{{ liked ? "取消" : "赞" }}</div>
            </div>
            <template v-if="sysConfig.enableComment">
              <span class="bg-[#6b7280] h-[20px] w-[1px]"></span>
              <div class="flex flex-row gap-1 cursor-pointer items-center px-4" @click="doComment"><UIcon name="i-weui-comment-outlined" class="w-5 h-5 relative" /><div>评论</div></div>
            </template>
          </div>
        </div>
      </div>

      <div class="rounded bottom-shadow bg-[#f7f7f7] dark:bg-[#202020] flex flex-col gap-1">
        <div v-if="likeInfo?.length > 0" class="flex flex-row py-2 px-3 gap-2 items-center text-sm" :class="[item.comments?.length > 0 ? 'border-b-[1px] border-neutral-[100] dark:border-neutral-800' : '']">
          <div class="text-[#576b95] gap-1">
            <UIcon name="i-carbon-favorite" class="mr-1 relative top-[1px]" />
            {{ visibleLikeInfo.map(info => info.name).join(', ') }}<span v-if="likeNum > visibleLikeInfo.length">{{ visibleLikeInfo.length > 0 ? ', ' : '' }}{{ guestLikeNum }} 人觉得很赞</span>
          </div>
        </div>
        <div class="flex flex-col gap-1" v-if="sysConfig.enableComment">
          <CommentBox :comment-id="0" :memo-id="item.id" :memo-user-id="item.user.id" />
          <div class="space-y-1" :class="[item.comments?.length > 0 ? 'py-2' : '']">
            <div v-if="item.comments?.length > 0" v-for="c in item.comments" :key="c.id" class="px-3 relative flex-col text-sm">
              <Comment :comment="c" :memo-id="item.id" :memo-user-id="item.user.id" :is-detail-page="false" />
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import type { ExtDTO, MemoVO, SysConfigVO } from "~/types"
import { memoChangedEvent } from "~/event"
import Comment from "~/components/Comment.vue"
import { formatLocation, parseTags, parseExtJSON, renderMarkdown, useLike } from "~/utils"

const props = defineProps<{ memo: MemoVO }>()

const item = computed(() => props.memo)
const sysConfig = useState<SysConfigVO>("sysConfig")

const contentRef = ref<HTMLDivElement | null>(null)
const showMore = ref(false)
const isExpanded = ref(false)

const doShowMore = () => { 
  isExpanded.value = !isExpanded.value
  applyContentLimit()
  
  // 如果是展开状态，在内容末尾添加"收起"按钮
  if (isExpanded.value && contentRef.value) {
    const existingButton = contentRef.value.querySelector('[data-show-more-button="true"]')
    if (!existingButton) {
      const buttonSpan = document.createElement('div')
      buttonSpan.textContent = '收起'
      buttonSpan.className = 'text-[#576b95] text-sm cursor-pointer mt-1'
      buttonSpan.dataset.showMoreButton = 'true'
      buttonSpan.onclick = doShowMore
      contentRef.value.appendChild(buttonSpan)
    } else {
      existingButton.textContent = '收起'
    }
  }
}

// 应用内容长度限制
const applyContentLimit = () => {
  if (!contentRef.value) return
  
  const maxLength = sysConfig.value.memoMaxLength || 200
  if (!maxLength || isExpanded.value) {
    contentRef.value.innerHTML = content.value
    return
  }
  
  const text = contentRef.value.textContent || ''
  if (text.length <= maxLength) return

  truncateElement(contentRef.value, maxLength)
}

// 递归截断元素内容到指定字符数，并在末尾添加省略号和全文按钮
const truncateElement = (element: HTMLElement, maxLength: number): number => {
  let count = 0
  const childNodes = Array.from(element.childNodes)
  let buttonAdded = false
  
  for (let i = 0; i < childNodes.length; i++) {
    const node = childNodes[i]
    
    if (node.nodeType === Node.TEXT_NODE) {
      const text = node.textContent || ''
      const remaining = maxLength - count
      
      if (text.length <= remaining) {
        count += text.length
      } else {
        // 截断文本并添加省略号和全文按钮
        node.textContent = text.substring(0, remaining) + ' ... '
        count = maxLength
        
        // 创建全文按钮元素
        const buttonSpan = document.createElement('span')
        buttonSpan.textContent = '全文'
        buttonSpan.className = 'text-[#576b95] text-sm cursor-pointer'
        buttonSpan.onclick = doShowMore
        buttonSpan.dataset.showMoreButton = 'true'
        element.insertBefore(buttonSpan, node.nextSibling)
        buttonAdded = true
        
        for (let j = i + 1; j < childNodes.length; j++) {
          element.removeChild(childNodes[j])
        }
        return count
      }
    } else if (node.nodeType === Node.ELEMENT_NODE) {
      // 检查子元素中是否已经添加了全文按钮
      const existingButton = (node as HTMLElement).querySelector('[data-show-more-button="true"]')
      if (existingButton) {
        // 如果子元素已经有按钮，移除后续所有节点
        for (let j = i + 1; j < childNodes.length; j++) {
          element.removeChild(childNodes[j])
        }
        return count
      }
      
      const childCount = truncateElement(node as HTMLElement, maxLength - count)
      count += childCount
      if (count >= maxLength) {
        // 检查子元素是否已经添加了按钮
        const hasButton = (node as HTMLElement).querySelector('[data-show-more-button="true"]')
        
        if (!hasButton) {
          const el = node as HTMLElement
          const lastChild = el.lastChild
          
          // 检查是否已经有省略号
          if (!el.textContent?.endsWith('...')) {
            if (lastChild && lastChild.nodeType === Node.TEXT_NODE) {
              lastChild.textContent = (lastChild.textContent || '') + ' ... '
              // 添加全文按钮
              const buttonSpan = document.createElement('span')
              buttonSpan.textContent = '全文'
              buttonSpan.className = 'text-[#576b95] text-sm cursor-pointer'
              buttonSpan.onclick = doShowMore
              buttonSpan.dataset.showMoreButton = 'true'
              el.insertBefore(buttonSpan, lastChild.nextSibling)
            } else {
              // 在元素末尾添加文本节点和按钮
              const textNode = document.createTextNode('... ')
              const buttonSpan = document.createElement('span')
              buttonSpan.textContent = '全文'
              buttonSpan.className = 'text-[#576b95] text-sm cursor-pointer'
              buttonSpan.onclick = doShowMore
              buttonSpan.dataset.showMoreButton = 'true'
              el.appendChild(textNode)
              el.appendChild(buttonSpan)
            }
          } else if (lastChild && lastChild.nodeType === Node.TEXT_NODE && !lastChild.textContent?.includes('全文')) {
            // 已有省略号，只添加按钮
            const buttonSpan = document.createElement('span')
            buttonSpan.textContent = '全文'
            buttonSpan.className = 'text-[#576b95] text-sm cursor-pointer'
            buttonSpan.onclick = doShowMore
            buttonSpan.dataset.showMoreButton = 'true'
            el.appendChild(buttonSpan)
          }
        }
        
        for (let j = i + 1; j < childNodes.length; j++) {
          element.removeChild(childNodes[j])
        }
        return count
      }
    }
  }
  
  return count
}

const extJSON = computed(() => parseExtJSON<ExtDTO>(props.memo.ext))
const tags = computed(() => parseTags(item.value.tags))
const content = computed(() => renderMarkdown(item.value.content))
const location = computed(() => formatLocation(item.value.location))

const moreIconSvg = "data:image/svg+xml,%3csvg%20t='1709204592505'%20class='icon'%20viewBox='0%200%201024%201024'%20version='1.1'%20xmlns='http://www.w3.org/2000/svg'%20p-id='16237'%20width='16'%20height='16'%3e%3cpath%20d='M229.2%20512m-140%200a140%20140%200%201%200%20280%200%20140%20140%200%201%200-280%200Z'%20p-id='16238'%20fill='%238a8a8a'%3e%3c/path%3e%3cpath%20d='M794.8%20512m-140%200a140%20140%200%201%200%20280%200%20140%20140%200%201%200-280%200Z'%20p-id='16239'%20fill='%238a8a8a'%3e%3c/path%3e%3c/svg%3e"
const tagBadgeClass = "px-3 py-1.5 text-xs transition-all duration-300 hover:scale-105 hover:shadow-lg cursor-pointer bg-gradient-to-r from-gray-50 to-gray-100 dark:from-gray-800/50 dark:to-gray-700/50 hover:from-gray-100 hover:to-gray-200 dark:hover:from-gray-700/70 dark:hover:to-gray-600/70 border border-gray-200/50 dark:border-gray-600/30"

const showToolbar = ref(false)
const toolbarRef = ref(null)
onClickOutside(toolbarRef, () => { setTimeout(() => { showToolbar.value = false }, 10) })

// 使用点赞 composable
const memoIdRef = computed(() => item.value.id)
const userIdRef = computed(() => item.value.userId)
const { liked, likeInfo, likeNum, visibleLikeInfo, guestLikeNum, handleLike, getLike } = useLike(memoIdRef, userIdRef)

const currentCommentBox = useState("currentCommentBox")
const doComment = () => {
  currentCommentBox.value = currentCommentBox.value === item.value.id + "#0" ? "" : item.value.id + "#0"
  showToolbar.value = false
}

const formatTime = (time: string) => sysConfig.value.timeFormat === 'timeAgo' ? useDayjs()(time).fromNow() : useDayjs()(time).format('YYYY-MM-DD HH:mm')

onMounted(async () => {
  await getLike()
  // 基于字符数判断是否显示"全文"按钮并应用截断
  nextTick(() => {
    const maxLength = sysConfig.value.memoMaxLength || 200
    if (maxLength > 0 && contentRef.value) {
      const text = contentRef.value.textContent || ''
      if (text.length > maxLength) {
        showMore.value = true
        applyContentLimit()
      }
    }
  })
})

memoChangedEvent.on(() => getLike())
</script>

<style scoped>
.markdown-content :deep(p) { margin-bottom: 0.5rem; }
.markdown-content :deep(p:last-child) { margin-bottom: 0; }
</style>
