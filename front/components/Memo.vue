<template>
  <div v-if="isDetailPage && item" class="min-h-screen bg-gray-100 dark:bg-neutral-900">
    <div
      v-if="moreToolbar"
      class="fixed inset-0 bg-gray-900/60 backdrop-blur-sm z-[100]"
      @click="moreToolbar = false"
    ></div>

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

    <div
      v-if="moreToolbar"
      class="fixed top-14 right-4 md:right-[calc(50%-283px+16px)] w-64 bg-white dark:bg-neutral-800 rounded-xl shadow-xl z-[101] overflow-hidden border border-gray-100 dark:border-neutral-700"
    >
      <div class="px-4 py-3 border-b border-gray-100 dark:border-neutral-700">
        <h3 class="text-base font-medium text-center text-gray-800 dark:text-gray-200">
          操作选项
        </h3>
      </div>
      <div class="p-2 space-y-1">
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

    <div class="w-full md:w-[567px] mx-auto min-h-screen bg-white dark:bg-neutral-800">
      <div
        :class="{
          'backdrop-blur-md text-[#202020] dark:text-[#F5F5F5]': y > 100,
          'text-gray-800 dark:text-gray-100': y <= 100
        }"
        class="bg-[#F5F5F5] dark:bg-[#202020] sticky top-0 z-50 flex items-center justify-between p-4 transition-all duration-300"
      >
        <div class="flex items-center gap-3">
          <UIcon @click="goBack" name="i-carbon-chevron-left" class="w-5 h-5 cursor-pointer" />
          <span class="text-base font-medium">详情</span>
        </div>
      </div>

      <div class="p-4 pb-24 text-[15px]">
        <div class="flex gap-2">
          <div class="flex-shrink-0">
            <NuxtLink :to="`/user/${item.user.id}`">
              <UAvatar :src="item.user.avatarUrl" alt="Avatar" />
            </NuxtLink>
          </div>

          <div class="flex flex-col gap-1 flex-1">
            <NuxtLink :to="`/user/${item.user.id}`" class="text-[#576b95] font-medium text-base cursor-pointer">
              {{ item.user.nickname }}
            </NuxtLink>

            <div class="markdown-content" v-html="content"></div>

            <div v-if="imgConfigs.length > 0" class="mt-2">
              <UploadImagePreview :imgConfigs="imgConfigs" />
            </div>

            <ExternalUrlPreview
              v-if="item.externalFavicon && item.externalTitle"
              :favicon="item.externalFavicon"
              :title="item.externalTitle"
              :url="item.externalUrl"
            />

            <MusicPreview v-if="extJSON.music && extJSON.music.id" v-bind="extJSON.music" />
            
            <template v-if="extJSON.video && extJSON.video.value">
              <VideoPreviewIframe v-if="extJSON.video.type === 'bilibili'" :url="extJSON.video.value" />
              <VideoPreview v-else-if="extJSON.video.type === 'online'" :url="extJSON.video.value" />
            </template>

            <div v-if="tags.length > 0" class="flex flex-wrap gap-2 mt-3">
              <NuxtLink v-for="(tag, index) in tags" :key="index" :to="`/tags/${item.user.username}/${tag}`">
                <UBadge size="sm" color="gray" variant="soft"
                  class="px-3 py-1.5 text-xs transition-all duration-300 hover:scale-105 hover:shadow-lg cursor-pointer bg-gradient-to-r from-gray-50 to-gray-100 dark:from-gray-800/50 dark:to-gray-700/50 hover:from-gray-100 hover:to-gray-200 dark:hover:from-gray-700/70 dark:hover:to-gray-600/70 border border-gray-200/50 dark:border-gray-600/30">
                  <UIcon name="i-carbon-hashtag" />
                  <span class="text-gray-700 dark:text-gray-200">{{ tag }}</span>
                </UBadge>
              </NuxtLink>
            </div>

            <div class="flex justify-between items-center mt-3 relative">
              <div class="flex text-xs text-[#9DA4B0] items-center gap-2">
                <span>{{ formatTime(item.createdAt) }}</span>
                <div v-if="item.location" class="flex items-center gap-0.5">
                  <UIcon name="i-carbon-location" />
                  <span>{{ formatLocation(item.location) }}</span>
                </div>
                <UIcon v-if="item.pinned" name="i-carbon-pin" class="text-yellow-500" />
                <UIcon v-if="item.showType === 0" name="i-carbon-locked" />
              </div>

              <div @click="showToolbar = !showToolbar"
                class="px-2 py-1 bg-[#f7f7f7] dark:bg-slate-700 hover:bg-[#dedede] cursor-pointer rounded flex items-center justify-center">
                <img class="w-3 h-3" src="data:image/svg+xml,%3csvg%20t='1709204592505'%20class='icon'%20viewBox='0%200%201024%201024'%20version='1.1'%20xmlns='http://www.w3.org/2000/svg'%20p-id='16237'%20width='16'%20height='16'%3e%3cpath%20d='M229.2%20512m-140%200a140%20140%200%201%200%20280%200%20140%20140%200%201%200-280%200Z'%20p-id='16238'%20fill='%238a8a8a'%3e%3c/path%3e%3cpath%20d='M794.8%20512m-140%200a140%20140%200%201%200%20280%200%20140%20140%200%201%200-280%200Z'%20p-id='16239'%20fill='%238a8a8a'%3e%3c/path%3e%3c/svg%3e" />
              </div>

              <div v-if="showToolbar" ref="toolbarRef"
                class="absolute top-[-8px] right-[32px] bg-[#4c4c4c] rounded text-white p-2 z-20 whitespace-nowrap">
                <div class="flex flex-row gap-2">
                  <div class="flex flex-row gap-1 cursor-pointer items-center px-4" @click="toggleLike">
                    <UIcon v-if="liked" name="i-weui-like-filled" class="w-5 h-5 text-red-400" />
                    <UIcon v-else name="i-weui-like-outlined" class="w-5 h-5" />
                    <div>{{ liked ? '取消' : '赞' }}</div>
                  </div>
                  <template v-if="sysConfig.enableComment">
                    <span class="bg-[#6b7280] h-[20px] w-[1px]"></span>
                    <div class="flex flex-row gap-1 cursor-pointer items-center px-4" @click="openDetailCommentInput">
                      <UIcon name="i-weui-comment-outlined" class="w-5 h-5 relative" />
                      <div>评论</div>
                    </div>
                  </template>
                </div>
              </div>
            </div>
          </div>
        </div>

        <div v-if="(likeInfo && likeInfo.length > 0) || (sysConfig.enableComment && item.comments && item.comments.length > 0) || item.viewCount"
          class="mt-3 p-3 bg-gray-50 dark:bg-neutral-700/50 rounded-lg">
          <div v-if="item.viewCount || (likeInfo && likeInfo.length > 0)" class="flex items-center justify-between mb-2">
            <div class="flex items-center gap-2">
              <UIcon name="i-carbon-favorite" class="w-4 h-4 text-red-500" />
              <span v-if="guestLikeNum > 0" class="text-xs text-gray-500 dark:text-gray-400">{{ guestLikeNum }} 人觉得很赞</span>
              <span v-else class="text-xs text-gray-500 dark:text-gray-400">来，赞一个吧👉</span>
            </div>
            <div v-if="item.viewCount" class="flex items-center gap-2" :class="{ 'ml-auto': likeInfo && likeInfo.length > 0 }">
              <span class="text-xs text-gray-500 dark:text-gray-400">{{ formatViewCount(item.viewCount) }} 阅读</span>
            </div>
          </div>

          <div v-if="likeInfo && likeInfo.length > 0">
            <div class="flex flex-wrap gap-1.5">
              <template v-for="like in visibleLikeInfo.slice(0, 30)" :key="like.id">
                <img v-if="like.avatarUrl" :src="like.avatarUrl" class="w-7 h-7 rounded-sm object-cover" :title="like.name || '访客'" />
                <div v-else-if="like.name && like.name !== String(like.id)"
                  class="w-7 h-7 rounded-sm flex items-center justify-center text-xs font-medium text-white"
                  :style="{ backgroundColor: getAvatarColor(like.name) }" :title="like.name">
                  {{ like.name.charAt(0).toUpperCase() }}
                </div>
                <div v-else class="w-7 h-7 rounded-sm bg-gray-200 dark:bg-neutral-600 flex items-center justify-center" :title="like.name || '访客'">
                  <UIcon name="i-weui-me-outlined" class="w-4 h-4 text-gray-400 dark:text-gray-500" />
                </div>
              </template>
              <div v-if="likeInfo.length > 30" class="w-7 h-7 rounded-sm bg-gray-200 dark:bg-neutral-600 flex items-center justify-center text-xs text-gray-500 dark:text-gray-400">
                +{{ likeInfo.length - 30 }}
              </div>
            </div>
          </div>

          <div v-if="sysConfig.enableComment && item.comments && item.comments.length > 0" :class="{ 'mt-4': likeInfo && likeInfo.length > 0 }">
            <div class="text-sm text-gray-500 dark:text-gray-400 mb-2">评论 ({{ item.comments.length }})</div>
            <div class="space-y-3">
              <div v-for="comment in item.comments" :key="comment.id" class="flex gap-2">
                <img v-if="comment.avatarUrl" :src="comment.avatarUrl" class="w-8 h-8 rounded-md object-cover flex-shrink-0 self-start" />
                <div v-else-if="comment.username && comment.username !== '游客'"
                  class="w-8 h-8 rounded-md flex-shrink-0 flex items-center justify-center text-sm font-medium text-white self-start"
                  :style="{ backgroundColor: getAvatarColor(comment.username) }">
                  {{ comment.username.charAt(0).toUpperCase() }}
                </div>
                <div v-else class="w-8 h-8 rounded-md bg-gray-200 dark:bg-neutral-600 flex-shrink-0 flex items-center justify-center self-start">
                  <UIcon name="i-weui-me-outlined" class="w-5 h-5 text-gray-400 dark:text-gray-500" />
                </div>

                <div class="flex-1 min-w-0 pt-0.5">
                  <div class="flex items-center gap-2">
                    <NuxtLink v-if="comment.author" :to="`/user/${comment.author}`"
                      class="text-[#576b95] text-sm font-medium cursor-pointer hover:underline leading-none">
                      {{ comment.username }}
                    </NuxtLink>
                    <a v-else-if="comment.website" :href="formatWebsite(comment.website)" target="_blank"
                      class="text-[#576b95] text-sm font-medium cursor-pointer hover:underline leading-none">
                      {{ comment.username }}
                    </a>
                    <span v-else class="text-[#576b95] text-sm font-medium leading-none">{{ comment.username }}</span>
                    <UIcon v-if="global.userinfo.id === item.userId || global.userinfo.id === Number(comment.author) || global.userinfo.id === 1"
                      @click="removeComment(comment.id)" name="i-weui-delete-outlined"
                      class="w-3.5 h-3.5 text-gray-400 hover:text-red-400 cursor-pointer transition-colors" />
                    <span class="text-xs text-gray-400 ml-auto">{{ $dayjs(comment.createdAt).fromNow() }}</span>
                  </div>
                  <div class="text-gray-700 dark:text-gray-300 text-sm mt-1 leading-relaxed cursor-pointer" @click="replyComment(comment)">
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

    <div v-if="sysConfig.enableComment"
      class="fixed bottom-0 left-0 right-0 md:left-1/2 md:-translate-x-1/2 md:w-[567px] bg-white dark:bg-neutral-800 px-4 py-3 z-40">
      <div class="flex items-end gap-2">
        <div class="flex-1">
          <UTextarea ref="commentInputRef" v-model="commentContent" :rows="1" :maxrows="4" autoresize
            :placeholder="replyTo ? `回复 ${replyTo}` : '评论'" class="w-full text-sm"
            :ui="{ base: 'px-4 py-2 bg-gray-100 dark:bg-neutral-700 text-gray-800 dark:text-gray-200 placeholder:text-gray-400 dark:placeholder:text-gray-500', rounded: 'rounded-full' }"
            @keydown.enter.prevent="submitComment" />
        </div>
        <div class="flex items-center gap-2">
          <UIcon v-if="!global.userinfo.token" class="text-gray-500 dark:text-gray-400 w-6 h-6 cursor-pointer"
            :name="showUserInfo ? 'weui-keyboard-outlined' : 'i-ep-user'" @click="toggleUserInfo" />
          <UIcon class="text-gray-500 dark:text-gray-400 w-6 h-6 cursor-pointer"
            :name="showEmoji ? 'weui-keyboard-outlined' : 'i-weui-sticker-outlined'" @click="toggleEmoji" />
          <UButton :disabled="!commentContent.trim()" :color="commentContent.trim() ? 'primary' : 'gray'" size="sm"
            class="rounded-full px-4" @click="submitComment">发送</UButton>
        </div>
      </div>
      <div v-if="showEmoji" class="mt-2 pt-2 border-t border-gray-100 dark:border-neutral-700">
        <Emoji @selected="addEmoji" />
      </div>
      <div v-if="showUserInfo && !global.userinfo.token" class="mt-3 grid grid-cols-1 gap-2 md:grid-cols-3">
        <UInput placeholder="姓名" v-model="localCommentUserinfo.username" size="sm" />
        <UInput placeholder="网站" v-model="localCommentUserinfo.website" size="sm" />
        <UInput placeholder="邮箱" v-model="localCommentUserinfo.email" size="sm" />
      </div>
    </div>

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

  <div v-else class="relative flex gap-4 text-[15px] dark:bg-neutral-800 p-4" :class="[item.pinned ? 'bg-slate-100 dark:bg-neutral-700' : '']">
    <div class="avatar">
      <NuxtLink :to="`/memo/${item.id}`">
        <UAvatar :src="item.user.avatarUrl" alt="Avatar" />
      </NuxtLink>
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
        <div :style="getMemoMaxHeightStyle()" class="overflow-hidden">
          <div class="markdown-content" ref="contentRef" v-html="content"></div>
        </div>
        <div v-if="showMore" class="text-[#576b95] text-sm my-1 cursor-pointer" @click="doShowMore">
          {{ getMemoMaxHeightStyle() === "" ? "收起" : "全文" }}
        </div>
        <div class="flex flex-col gap-2 mt-2">
          <ExternalUrlPreview v-if="item.externalFavicon && item.externalTitle && item.externalUrl"
            :favicon="item.externalFavicon" :title="item.externalTitle" :url="item.externalUrl" />
          <UploadImagePreview :imgs="item.imgs" :imgConfigs="item.imgConfigs" :memo-id="item.id" />
          <MusicPreview v-if="extJSON.music && extJSON.music.id" v-bind="extJSON.music" />
          <VideoPreviewIframe v-if="extJSON.video && extJSON.video.type === 'bilibili' && extJSON.video.value" :url="extJSON.video.value" />
          <VideoPreview v-if="extJSON.video && extJSON.video.type === 'online' && extJSON.video.value" :url="extJSON.video.value" />
        </div>
        <div v-if="tags.length > 0" class="flex flex-wrap gap-2 mt-3">
          <span v-for="(tag, index) in tags" :key="`tag-${index}`">
            <NuxtLink :to="`/tags/${item.user.username}/${tag}`">
              <UBadge size="sm" color="gray" variant="soft"
                class="px-3 py-1.5 text-xs transition-all duration-300 hover:scale-105 hover:shadow-lg cursor-pointer bg-gradient-to-r from-gray-50 to-gray-100 dark:from-gray-800/50 dark:to-gray-700/50 hover:from-gray-100 hover:to-gray-200 dark:hover:from-gray-700/70 dark:hover:to-gray-600/70 border border-gray-200/50 dark:border-gray-600/30">
                <UIcon name="i-carbon-hashtag" />
                <span class="text-gray-700 dark:text-gray-200">{{ tag }}</span>
              </UBadge>
            </NuxtLink>
          </span>
        </div>
      </div>

      <div class="flex justify-between items-center relative">
        <div class="flex text-xs text-[#9DA4B0] items-center gap-2">
          <span>
            {{ sysConfig.timeFormat === "timeAgo" ? $dayjs(item.createdAt).fromNow() : $dayjs(item.createdAt).format("YYYY-MM-DD HH:mm") }}
            {{ $dayjs(item.createdAt).isAfter($dayjs()) ? '，未到发布时间，仅自己可见' : '' }}
          </span>
          <div v-if="location" class="text-[#576b95] font-medium dark:text-white text-xs select-none flex items-center gap-0.5">
            <UIcon name="i-carbon-location" />
            <span>{{ location }}</span>
          </div>
        </div>
        <div @click="showToolbar = !showToolbar"
          class="toolbar-icon px-2 py-1 bg-[#f7f7f7] dark:bg-slate-700 hover:bg-[#dedede] cursor-pointer rounded flex items-center justify-center">
          <img class="w-3 h-3" src="data:image/svg+xml,%3csvg%20t='1709204592505'%20class='icon'%20viewBox='0%200%201024%201024'%20version='1.1'%20xmlns='http://www.w3.org/2000/svg'%20p-id='16237'%20width='16'%20height='16'%3e%3cpath%20d='M229.2%20512m-140%200a140%20140%200%201%200%20280%200%20140%20140%200%201%200-280%200Z'%20p-id='16238'%20fill='%238a8a8a'%3e%3c/path%3e%3cpath%20d='M794.8%20512m-140%200a140%20140%200%201%200%20280%200%20140%20140%200%201%200-280%200Z'%20p-id='16239'%20fill='%238a8a8a'%3e%3c/path%3e%3c/svg%3e" />
        </div>

        <div v-if="showToolbar" ref="toolbarRef" class="absolute top-[-8px] right-[32px] bg-[#4c4c4c] rounded text-white p-2">
          <div class="flex flex-row gap-2">
            <div class="flex flex-row gap-1 cursor-pointer items-center px-4" @click="liked ? unlikeMemo(item.id) : likeMemo(item.id)">
              <UIcon v-if="liked" name="i-weui-like-filled" class="w-5 h-5 text-red-400" />
              <UIcon v-else name="i-weui-like-outlined" class="w-5 h-5" />
              <div>{{ liked ? "取消" : "赞" }}</div>
            </div>
            <template v-if="sysConfig.enableComment">
              <span class="bg-[#6b7280] h-[20px] w-[1px]"></span>
              <div class="flex flex-row gap-1 cursor-pointer items-center px-4" @click="doComment">
                <UIcon name="i-weui-comment-outlined" class="w-5 h-5 relative" />
                <div>评论</div>
              </div>
            </template>
          </div>
        </div>
      </div>

      <div class="rounded bottom-shadow bg-[#f7f7f7] dark:bg-[#202020] flex flex-col gap-1">
        <div v-if="likeInfo && likeInfo.length > 0"
          class="flex flex-row py-2 px-3 gap-2 items-center text-sm"
          :class="[item.comments && item.comments.length > 0 ? 'border-b-[1px] border-neutral-[100] dark:border-neutral-800' : '']">
          <div class="text-[#576b95] gap-1">
            <UIcon name="i-carbon-favorite" class="mr-1 relative top-[1px]" />
            {{ visibleLikeInfo.map(info => info.name).join(', ') }}
            <span v-if="likeNum > visibleLikeInfo.length">
              {{ visibleLikeInfo.length > 0 ? ', ' : '' }}{{ guestLikeNum }}位访客
            </span>
          </div>
        </div>
        <div class="flex flex-col gap-1" v-if="sysConfig.enableComment">
          <CommentBox :comment-id="0" :memo-id="item.id" :memo-user-id="item.user.id" />
          <div class="space-y-1" :class="[item.comments && item.comments.length > 0 ? 'py-2' : '']">
            <div v-if="item.comments && item.comments.length > 0" v-for="c in item.comments" :key="c.id"
              class="px-3 relative flex-col text-sm">
              <Comment :comment="c" :memo-id="item.id" :memo-user-id="item.user.id" :is-detail-page="isDetailPage" />
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import type { ExtDTO, MemoVO, SysConfigVO, CommentVO } from "~/types"
import { toast } from "vue-sonner"
import { memoChangedEvent, memoReloadEvent, messageChangedEvent } from "~/event"
import Comment from "~/components/Comment.vue"
import { useGlobalState } from "~/store"
import { getGuestId, formatViewCount, getAvatarColor, formatLocation, parseTags, parseExtJSON, renderMarkdown, renderMarkdownInline, formatWebsite, goBack as goBackUtil } from "~/utils"
import { useStorage } from '@vueuse/core'

const props = defineProps<{ memo: MemoVO }>()

const item = computed(() => props.memo)
const sysConfig = useState<SysConfigVO>("sysConfig")
const route = useRoute()
const router = useRouter()
const global = useGlobalState()
const { y } = useWindowScroll()

const isDetailPage = computed(() => route.path.startsWith("/memo/"))
const contentRef = ref<HTMLDivElement | null>(null)
const showMore = ref(false)
const showMoreClicked = ref(false)

const getMemoMaxHeightStyle = () => {
  if (isDetailPage.value || showMoreClicked.value) return ""
  if (sysConfig.value.memoMaxHeight) return `max-height:${sysConfig.value.memoMaxHeight}px`
  return ""
}

const doShowMore = () => { showMoreClicked.value = !showMoreClicked.value }

const extJSON = computed(() => parseExtJSON<ExtDTO>(props.memo.ext))
const imgConfigs = computed(() => item.value.imgConfigs || [])
const tags = computed(() => parseTags(item.value.tags))
const content = computed(() => renderMarkdown(item.value.content))
const location = computed(() => formatLocation(item.value.location))

const showToolbar = ref(false)
const toolbarRef = ref(null)

onClickOutside(toolbarRef, () => { setTimeout(() => { showToolbar.value = false }, 10) })

const liked = ref(false)
const likeInfo = ref<{ id: number | string; name: string; avatarUrl?: string }[]>([])
const likeNum = ref(0)
const isLoading = ref(false)

const visibleLikeInfo = computed(() => {
  if (!likeInfo.value) return []
  return likeInfo.value.filter(info => info.name && info.name !== info.id)
})

const guestLikeNum = computed(() => {
  if (!likeInfo.value) return 0
  return likeInfo.value.filter(info => typeof info.id === 'string').length
})

const localCommentUserinfo = useStorage('localCommentUserinfo', { username: "", website: "", email: "" })

const doLike = async (params: string) => {
  showToolbar.value = false
  try {
    await useMyFetch(`/like/add?${params}`)
    toast.success("点赞成功!")
    liked.value = true
  } catch (error) {
    console.error("点赞失败:", error)
    toast.warning("点赞失败，请稍后重试！")
  }
}

const likeMemo = async (id: number) => {
  if (isLoading.value) return
  isLoading.value = true
  try {
    const guestId = await getGuestId()
    if (!guestId) return
    let params = `id=${id}&guestId=${guestId}`
    if (localCommentUserinfo.value.username) params += `&guestName=${localCommentUserinfo.value.username}`
    if (sysConfig.value.enableGoogleRecaptcha) {
      await new Promise<void>((resolve) => {
        grecaptcha.ready(() => {
          grecaptcha.execute(sysConfig.value.googleSiteKey, { action: "newComment" }).then(async (token) => {
            params += `&token=${token}`
            await doLike(params)
            await getLike(id)
            memoChangedEvent.emit(id)
            if (global.value.userinfo.id !== item.value.userId) messageChangedEvent.emit(1)
            resolve()
          })
        })
      })
    } else {
      await doLike(params)
      await getLike(id)
      memoChangedEvent.emit(id)
      if (global.value.userinfo.id !== item.value.userId) messageChangedEvent.emit(1)
    }
  } finally { isLoading.value = false }
}

const doUnlike = async (params: string) => {
  showToolbar.value = false
  if (!global.value.userinfo.token) {
    toast.warning("访客不允许取消点赞！")
    return false
  }
  try {
    await useMyFetch(`/like/remove?${params}`)
    toast.success("取消点赞成功!")
    liked.value = false
    return true
  } catch (error) {
    console.error("取消点赞失败:", error)
    toast.warning("取消点赞失败，请稍后重试！")
    return false
  }
}

const unlikeMemo = async (id: number) => {
  if (isLoading.value) return
  isLoading.value = true
  try {
    const guestId = await getGuestId()
    if (!guestId) return
    let params = `id=${id}&guestId=${guestId}`
    if (localCommentUserinfo.value.username) params += `&guestName=${localCommentUserinfo.value.username}`
    if (sysConfig.value.enableGoogleRecaptcha) {
      await new Promise<void>((resolve) => {
        grecaptcha.ready(() => {
          grecaptcha.execute(sysConfig.value.googleSiteKey, { action: "newComment" }).then(async (token) => {
            params += `&token=${token}`
            const success = await doUnlike(params)
            if (success) {
              await getLike(id)
              memoChangedEvent.emit(id)
              if (global.value.userinfo.id !== item.value.userId) messageChangedEvent.emit(-1)
            }
            resolve()
          })
        })
      })
    } else {
      const success = await doUnlike(params)
      if (success) {
        await getLike(id)
        memoChangedEvent.emit(id)
        if (global.value.userinfo.id !== item.value.userId) messageChangedEvent.emit(-1)
      }
    }
  } finally { isLoading.value = false }
}

const toggleLike = async () => {
  if (isLoading.value) return
  isLoading.value = true
  try {
    const guestId = await getGuestId()
    if (!guestId) return
    let params = `id=${item.value.id}&guestId=${guestId}`
    if (localCommentUserinfo.value.username) params += `&guestName=${encodeURIComponent(localCommentUserinfo.value.username)}`
    if (liked.value) {
      if (!global.value.userinfo.token) { toast.warning('访客不允许取消点赞！'); return }
      await useMyFetch(`/like/remove?${params}`)
      liked.value = false
      likeInfo.value = likeInfo.value.filter(l => l.id !== (global.value.userinfo.token ? global.value.userinfo.id : guestId))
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
      toast.success('点赞成功')
    }
    await getLike(item.value.id)
    memoChangedEvent.emit(item.value.id)
    if (global.value.userinfo.id !== item.value.userId) messageChangedEvent.emit(liked.value ? 1 : -1)
  } catch (error) {
    console.error('点赞操作失败:', error)
    toast.error('操作失败，请稍后重试')
  } finally { isLoading.value = false }
}

const getLike = async (id?: number) => {
  const targetId = id || item.value.id
  const guestId = await getGuestId()
  if (!guestId) return
  try {
    const response = await useMyFetch<{ likes: { id: number | string; name: string; avatarUrl?: string }[]; total: number }>(`/like/get?id=${targetId}&guestId=${guestId}`)
    likeInfo.value = (response.likes || []).sort((a, b) => Number(typeof b.id === 'number') - Number(typeof a.id === 'number'))
    likeNum.value = response.total
    if (global.value.userinfo.token) {
      liked.value = likeInfo.value?.some(info => info.id === global.value.userinfo.id) || false
    } else {
      liked.value = likeInfo.value?.some(info => info.id === guestId) || false
    }
  } catch (error) { console.error("获取点赞信息失败:", error) }
}

const currentCommentBox = useState("currentCommentBox")

const doComment = () => {
  const value = item.value.id + "#0"
  currentCommentBox.value = currentCommentBox.value === value ? "" : value
  showToolbar.value = false
}

const commentContent = ref('')
const replyTo = ref('')
const replyEmail = ref('')
const showEmoji = ref(false)
const showUserInfo = ref(false)
const commentInputRef = ref()

const openDetailCommentInput = () => {
  replyTo.value = ''
  replyEmail.value = ''
  commentInputRef.value?.$el?.querySelector('textarea')?.focus()
}

const replyComment = (comment: CommentVO) => {
  replyTo.value = comment.username
  replyEmail.value = comment.email || ''
  commentInputRef.value?.$el?.querySelector('textarea')?.focus()
}

const toggleEmoji = () => { showEmoji.value = !showEmoji.value }
const toggleUserInfo = () => { showUserInfo.value = !showUserInfo.value }
const addEmoji = (emoji: string) => { commentContent.value += emoji }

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
      memoId: item.value.id, content: commentContent.value, replyTo: replyTo.value, replyEmail: replyEmail.value,
      username: localCommentUserinfo.value.username, website: localCommentUserinfo.value.website,
      email: localCommentUserinfo.value.email, guestId: guestId,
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
    if (global.value.userinfo.id !== item.value.userId) messageChangedEvent.emit(1)
  } catch (error) { console.error('评论失败:', error); toast.error('评论失败，请稍后重试') }
}

const removeComment = async (commentId: number) => {
  try {
    await useMyFetch(`/comment/remove?id=${commentId}`)
    toast.success('删除成功')
    memoChangedEvent.emit(item.value.id)
    if (global.value.userinfo.id !== item.value.userId) messageChangedEvent.emit(-1)
  } catch (error) { console.error('删除评论失败:', error); toast.error('删除失败') }
}

const renderedCommentContent = (content: string) => renderMarkdownInline(content)

const formatTime = (time: string) => {
  if (sysConfig.value.timeFormat === 'timeAgo') return useDayjs()(time).fromNow()
  return useDayjs()(time).format('YYYY-MM-DD HH:mm')
}

const moreToolbar = ref(false)
const showDeleteModal = ref(false)
const deleting = ref(false)

const goBack = () => goBackUtil(router)
const go2Edit = (id: number) => navigateTo(`/edit/${id}`)

const setPinned = async (id: number) => {
  try {
    await useMyFetch(`/memo/setPinned?id=${id}`)
    toast.success('操作成功')
    moreToolbar.value = false
    memoReloadEvent.emit()
  } catch (error) { toast.error('操作失败') }
}

const confirmDelete = () => { showDeleteModal.value = true; moreToolbar.value = false }

const doDelete = async () => {
  if (!item.value) return
  deleting.value = true
  try {
    await useMyFetch(`/memo/remove?id=${item.value.id}`)
    toast.success('删除成功')
    showDeleteModal.value = false
    navigateTo('/')
  } catch (error) { toast.error('删除失败') }
  finally { deleting.value = false }
}

onMounted(async () => {
  await getLike()
  if (!isDetailPage.value) {
    setTimeout(() => {
      const { height } = useElementSize(contentRef.value)
      if (height.value > sysConfig.value.memoMaxHeight) showMore.value = true
    }, 20)
  }
})

memoChangedEvent.on(() => getLike())
</script>

<style scoped>
.markdown-content :deep(p) { margin-bottom: 0.5rem; }
.markdown-content :deep(p:last-child) { margin-bottom: 0; }
</style>
