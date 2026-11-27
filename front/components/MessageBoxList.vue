<template>
  <!-- 抽屉模式：填满 USlideover 面板（移动端全屏/PC 右侧滑出）；面板模式：PC 下拉卡片 -->
  <div
    :class="drawer
      ? 'h-full flex flex-col bg-white dark:bg-[#1E1E1E] overflow-hidden'
      : 'w-[360px] max-w-[90vw] rounded-lg bg-white dark:bg-[#242424] shadow-lg pb-2 relative border border-gray-100 dark:border-white/10 z-[160]'"
  >
    <!-- 头部 -->
    <div
      :class="drawer
        ? 'relative h-12 flex items-center px-2 shrink-0 border-b border-gray-100 dark:border-white/[0.06]'
        : 'flex justify-between items-center p-3 pb-0 relative border-b border-gray-100 dark:border-white/10'"
    >
      <button
        v-if="drawer"
        class="w-8 h-8 flex items-center justify-center rounded-full hover:bg-black/5 dark:hover:bg-white/10 shrink-0"
        @click="closeDrawer"
      >
        <UIcon name="i-carbon-chevron-left" class="w-5 h-5 text-gray-700 dark:text-gray-300" />
      </button>
      <h3
        :class="drawer
          ? 'absolute inset-0 flex items-center justify-center pointer-events-none font-medium text-gray-900 dark:text-white'
          : 'flex flex-1 font-medium pb-3 text-gray-900 dark:text-white'"
      >
        {{ drawer ? '全部互动消息' : '互动消息' }}
      </h3>
      <!-- 更多操作：详情页同款「···」图标，弹出标记已读/清空菜单 -->
      <div
        v-if="messages.length > 0"
        ref="msgMenuRef"
        class="relative shrink-0"
        :class="drawer ? 'ml-auto' : 'absolute -top-2 right-0'"
      >
        <button
          class="w-8 h-8 flex items-center justify-center rounded-full hover:bg-black/5 dark:hover:bg-white/10 transition-colors"
          title="更多"
          @click="showMenu = !showMenu"
        >
          <UIcon name="i-weui-more-filled" class="w-5 h-5 text-gray-500 dark:text-gray-400" />
        </button>
        <div
          v-if="showMenu"
          class="absolute top-full right-0 w-36 bg-white dark:bg-[#2E2E2E] rounded-xl shadow-xl p-2 space-y-1 border border-black/5 dark:border-white/10 z-20"
        >
          <button
            v-if="hasUnread"
            class="w-full flex items-center gap-2.5 px-3 py-2.5 rounded-lg text-left text-[15px] text-gray-800 dark:text-gray-100 hover:bg-[#F0F0F0] dark:hover:bg-white/5 transition-colors"
            @click="handleMarkAllRead"
          >
            <UIcon name="i-carbon-checkmark" class="w-4 h-4" />
            <span>标记已读</span>
          </button>
          <button
            class="w-full flex items-center gap-2.5 px-3 py-2.5 rounded-lg text-left text-[15px] text-red-500 hover:bg-red-50 dark:hover:bg-red-500/10 transition-colors"
            @click="handleDeleteAllMessages(); showMenu = false"
          >
            <UIcon name="i-carbon-trash-can" class="w-4 h-4" />
            <span>清空</span>
          </button>
        </div>
      </div>
    </div>

    <!-- 消息列表（min-h-0 允许 flex 收缩，内容不溢出时不出滚动条） -->
    <div :class="drawer ? 'flex-1 min-h-0 overflow-y-auto scrollbar' : 'max-h-96 min-h-64 overflow-y-auto scrollbar'">
      <div
        v-if="!messages || messages.length === 0"
        class="py-10 text-center text-gray-500 dark:text-gray-400"
      >
        大家都很懒，暂无消息~
      </div>

      <template v-else>
        <!-- 未读消息 -->
        <div v-for="message in messages" :key="message.id">
          <div v-if="!message.isRead">
            <div
              :class="[(drawer ? 'px-4 pt-3' : 'px-3 pt-3'), 'hover:bg-gray-100 dark:hover:bg-[#242424] cursor-pointer transition-colors duration-200']"
              @click="handleMessageClick(message)"
            >
              <div class="flex items-start">
                <div :class="drawer ? 'flex-shrink-0 w-11 h-11 rounded bg-gray-200 dark:bg-[#2E2E2E] flex items-center justify-center mr-3 relative' : 'flex-shrink-0 w-10 h-10 rounded bg-gray-200 dark:bg-[#2E2E2E] flex items-center justify-center mr-3 relative'">
                  <img
                    v-if="message.fromUserAvatar"
                    :src="message.fromUserAvatar"
                    alt="User avatar"
                    :class="drawer ? 'w-full h-full rounded object-cover' : 'w-full h-full rounded-lg object-cover'"
                  />
                  <span v-else class="text-lg font-medium text-gray-600 dark:text-gray-300">
                    {{ message.fromName.charAt(0) }}
                  </span>
                  <div v-if="!message.isRead" class="absolute -top-1 -right-1 w-2 h-2 rounded-full bg-blue-500"></div>
                </div>

                <div class="flex-grow min-w-0 mr-3">
                  <div :class="drawer ? '' : 'flex items-center justify-between'">
                    <span :class="drawer ? 'text-sm text-gray-600 dark:text-gray-300 leading-snug' : 'text-sm font-medium text-[#576b95] dark:text-[#7d90a9]'">{{ message.fromName }}</span>
                    <span v-if="!drawer" class="text-xs text-gray-500 dark:text-gray-400">{{ formatMessageTime(message) }}</span>
                  </div>
                  <p :class="drawer ? 'text-sm text-gray-600 dark:text-gray-300 mt-0.5 leading-snug line-clamp-3' : 'text-sm text-gray-600 dark:text-gray-300 mt-1 line-clamp-1'">
                    <template v-if="message.replyTo">
                      <span class="mr-1">回复</span>
                      <span class="text-[#576b95] text-nowrap">{{ message.replyTo }}</span>
                      <span class="mr-1">:</span>
                      <span v-html="renderMarkdown(message.content)"></span>
                    </template>
                    <template v-else-if="message.type === 'like'">
                      <UIcon name="i-carbon-favorite" class="w-4 h-4 inline-block" :class="drawer ? 'text-gray-400 dark:text-gray-500' : 'text-[#576b95] dark:text-[#7d90a9]'" />
                    </template>
                    <template v-else>
                      <span v-html="renderMarkdown(message.content)"></span>
                    </template>
                  </p>
                  <p v-if="drawer" class="text-xs text-gray-400 dark:text-gray-500 mt-1.5">{{ formatMessageTime(message) }}</p>
                </div>
                <div
                  v-if="!drawer || (memoImages[message.memoId] && memoImages[message.memoId].length > 0) || hasMediaContent(message.memoId)"
                  class="flex-shrink-0 overflow-hidden flex items-center justify-center relative group/preview"
                  :class="[
                    drawer ? 'w-14 h-14 rounded' : 'w-10 h-10',
                    (memoImages[message.memoId] && memoImages[message.memoId].length > 0) || hasMediaContent(message.memoId) ? 'bg-gray-100 dark:bg-[#242424]' : ''
                  ]"
                >
                  <img
                    v-if="memoImages[message.memoId] && memoImages[message.memoId].length > 0"
                    :src="memoImages[message.memoId][0]"
                    alt="Message image"
                    class="w-full h-full object-cover"
                  />
                  <template v-else-if="getOnlineVideoUrl(message.memoId)">
                    <video
                      :src="getOnlineVideoUrl(message.memoId) + '#t=0.1'"
                      preload="metadata"
                      muted
                      class="w-full h-full object-cover"
                    />
                    <div class="absolute inset-0 flex items-center justify-center pointer-events-none">
                      <div class="w-5 h-5 rounded-full bg-black/50 flex items-center justify-center">
                        <UIcon name="i-carbon-play" class="w-3 h-3 text-white ml-0.5" />
                      </div>
                    </div>
                  </template>
                  <div v-else-if="hasMediaContent(message.memoId)" class="w-full h-full bg-gradient-to-br from-blue-100 to-purple-100 dark:from-blue-900/30 dark:to-purple-900/30 rounded flex items-center justify-center border border-gray-100 dark:border-white/10 relative overflow-hidden">
                    <div class="absolute inset-0 bg-gradient-to-br from-white/20 to-transparent"></div>
                    <div class="relative z-1">
                      <div class="w-6 h-6 bg-white/90 dark:bg-[#2E2E2E]/90 rounded-full flex items-center justify-center shadow-lg backdrop-blur-sm">
                        <UIcon :name="getMediaIcon(message.memoId)" class="w-3 h-3 text-blue-600 dark:text-blue-400" />
                      </div>
                    </div>
                    <div class="absolute top-1 right-1 w-1 h-1 bg-blue-400/60 rounded-full"></div>
                    <div class="absolute bottom-1 left-1 w-1 h-1 bg-purple-400/60 rounded-full"></div>
                  </div>
                  <button
                    v-if="(memoImages[message.memoId] && memoImages[message.memoId].length > 0) || hasMediaContent(message.memoId)"
                    @click.stop="deleteMessage(message.id)"
                    class="absolute inset-0 flex items-center justify-center bg-black/50 opacity-0 group-hover/preview:opacity-100 transition-opacity duration-200"
                  >
                    <UIcon name="i-carbon-trash-can" class="w-5 h-5 text-white" />
                  </button>
                </div>
              </div>
              <div class="border-b border-gray-100 dark:border-white/10 mt-3" :class="drawer ? 'ml-[72px]' : 'ml-[50px]'"></div>
            </div>
          </div>
        </div>

        <!-- 已读消息分割线 -->
        <div
          v-if="messages.some(msg => msg.isRead)"
          class="px-4 py-6 text-center text-xs text-gray-400 dark:text-gray-500"
        >
          <span class="inline-block w-16 border-t border-gray-100 dark:border-white/10 align-middle mx-2"></span>
          以下为已读消息
          <span class="inline-block w-16 border-t border-gray-100 dark:border-white/10 align-middle mx-2"></span>
        </div>

        <!-- 已读消息 -->
        <div v-for="message in messages" :key="message.id">
          <div v-if="message.isRead">
            <div
              :class="[(drawer ? 'px-4 pt-3' : 'px-3 pt-3'), 'hover:bg-gray-100 dark:hover:bg-[#242424] cursor-pointer transition-colors duration-200']"
              @click="handleMessageClick(message)"
            >
              <div class="flex items-start">
                <div :class="drawer ? 'flex-shrink-0 w-11 h-11 rounded bg-gray-200 dark:bg-[#2E2E2E] flex items-center justify-center mr-3 relative' : 'flex-shrink-0 w-10 h-10 rounded bg-gray-200 dark:bg-[#2E2E2E] flex items-center justify-center mr-3 relative'">
                  <img
                    v-if="message.fromUserAvatar"
                    :src="message.fromUserAvatar"
                    alt="User avatar"
                    :class="drawer ? 'w-full h-full rounded object-cover' : 'w-full h-full rounded-lg object-cover'"
                  />
                  <span v-else class="text-lg font-medium text-gray-600 dark:text-gray-300">
                    {{ message.fromName.charAt(0) }}
                  </span>
                </div>
                <div class="flex-grow min-w-0 mr-3">
                  <div :class="drawer ? '' : 'flex items-center justify-between'">
                    <span :class="drawer ? 'text-sm text-gray-600 dark:text-gray-300 leading-snug' : 'text-sm font-medium text-[#576b95] dark:text-[#7d90a9]'">{{ message.fromName }}</span>
                    <span v-if="!drawer" class="text-xs text-gray-500 dark:text-gray-400">{{ formatMessageTime(message) }}</span>
                  </div>
                  <p :class="drawer ? 'text-sm text-gray-600 dark:text-gray-300 mt-0.5 leading-snug line-clamp-3' : 'text-sm text-gray-600 dark:text-gray-300 mt-1 line-clamp-1'">
                    <template v-if="message.replyTo">
                      <span class="mr-1">回复</span>
                      <span class="text-[#576b95] text-nowrap">{{ message.replyTo }}</span>
                      <span class="mr-1">:</span>
                      <span v-html="renderMarkdown(message.content)"></span>
                    </template>
                    <template v-else-if="message.type === 'like'">
                      <UIcon name="i-carbon-favorite" class="w-4 h-4 inline-block" :class="drawer ? 'text-gray-400 dark:text-gray-500' : 'text-[#576b95] dark:text-[#7d90a9]'" />
                    </template>
                    <template v-else>
                      <span v-html="renderMarkdown(message.content)"></span>
                    </template>
                  </p>
                  <p v-if="drawer" class="text-xs text-gray-400 dark:text-gray-500 mt-1.5">{{ formatMessageTime(message) }}</p>
                </div>
                <div
                  v-if="!drawer || (memoImages[message.memoId] && memoImages[message.memoId].length > 0) || hasMediaContent(message.memoId)"
                  class="flex-shrink-0 overflow-hidden flex items-center justify-center relative group/preview"
                  :class="[
                    drawer ? 'w-14 h-14 rounded' : 'w-10 h-10',
                    (memoImages[message.memoId] && memoImages[message.memoId].length > 0) || hasMediaContent(message.memoId) ? 'bg-gray-100 dark:bg-[#242424]' : ''
                  ]"
                >
                  <img
                    v-if="memoImages[message.memoId] && memoImages[message.memoId].length > 0"
                    :src="memoImages[message.memoId][0]"
                    alt="Message image"
                    class="w-full h-full object-cover"
                  />
                  <template v-else-if="getOnlineVideoUrl(message.memoId)">
                    <video
                      :src="getOnlineVideoUrl(message.memoId) + '#t=0.1'"
                      preload="metadata"
                      muted
                      class="w-full h-full object-cover"
                    />
                    <div class="absolute inset-0 flex items-center justify-center pointer-events-none">
                      <div class="w-5 h-5 rounded-full bg-black/50 flex items-center justify-center">
                        <UIcon name="i-carbon-play" class="w-3 h-3 text-white ml-0.5" />
                      </div>
                    </div>
                  </template>
                  <div v-else-if="hasMediaContent(message.memoId)" class="w-full h-full bg-gradient-to-br from-blue-100 to-purple-100 dark:from-blue-900/30 dark:to-purple-900/30 rounded flex items-center justify-center border border-gray-100 dark:border-white/10 relative overflow-hidden">
                    <div class="absolute inset-0 bg-gradient-to-br from-white/20 to-transparent"></div>
                    <div class="relative z-1">
                      <div class="w-6 h-6 bg-white/90 dark:bg-[#2E2E2E]/90 rounded-full flex items-center justify-center shadow-lg backdrop-blur-sm">
                        <UIcon :name="getMediaIcon(message.memoId)" class="w-3 h-3 text-blue-600 dark:text-blue-400" />
                      </div>
                    </div>
                    <div class="absolute top-1 right-1 w-1 h-1 bg-blue-400/60 rounded-full"></div>
                    <div class="absolute bottom-1 left-1 w-1 h-1 bg-purple-400/60 rounded-full"></div>
                  </div>
                  <button
                    v-if="(memoImages[message.memoId] && memoImages[message.memoId].length > 0) || hasMediaContent(message.memoId)"
                    @click.stop="deleteMessage(message.id)"
                    class="absolute inset-0 flex items-center justify-center bg-black/50 opacity-0 group-hover/preview:opacity-100 transition-opacity duration-200"
                  >
                    <UIcon name="i-carbon-trash-can" class="w-5 h-5 text-white" />
                  </button>
                </div>
              </div>
              <div class="border-b border-gray-100 dark:border-white/10 mt-3" :class="drawer ? 'ml-[72px]' : 'ml-[50px]'"></div>
            </div>
          </div>
        </div>
      </template>
    </div>

    <!-- 清空消息弹框 -->
    <Confirm
      v-model="showDeleteConfirm"
      title="清空所有消息"
      message="确定要清空所有消息吗？该操作不可恢复。"
      confirm-text="清空"
      @confirm="confirmDeleteAllMessages"
    />
  </div>
</template>

<script setup lang="ts">
import { useGlobalState } from "~/store";
import type { SysConfigVO, ExtDTO } from "~/types";
import { md } from "~/utils";
import { messageChangedEvent } from "~/event";
import { onClickOutside } from "@vueuse/core";
import { toast } from "vue-sonner";

defineProps<{ drawer?: boolean }>();

const global = useGlobalState();
const sysConfig = useState<SysConfigVO>("sysConfig");
const unreadState = useState<number>("messageUnreadCount", () => 0);
const drawerOpenState = useState<boolean>("messageDrawerOpen", () => false);

const closeDrawer = () => {
  drawerOpenState.value = false;
};

// 同步未读数到全局状态（铃铛红点 / 未读胶囊共用），并记录第一条未读消息头像（胶囊展示用）
const unreadAvatarState = useState<string>("messageUnreadAvatar", () => "");
const latestIdState = useState<number>("messageLatestId", () => 0);
const syncUnread = () => {
  const firstUnread = messages.value.find((msg: any) => !msg.isRead);
  unreadAvatarState.value = firstUnread?.fromUserAvatar || "";
  unreadState.value = messages.value.filter((msg: any) => !msg.isRead).length;
  latestIdState.value = messages.value.reduce(
    (max: number, msg: any) => Math.max(max, Number(msg.id) || 0), 0
  );
};

const messages = ref<any[]>([]);
const fetching = ref(false);
const memoImages = ref<Record<number, string[]>>({});
const memoExts = ref<Record<number, string>>({});
const fetchingMemoImages = ref<Record<number, boolean>>({});

// 渲染markdown内容
const renderMarkdown = (content: string) => md.renderInline(content || "");

// 消息时间：微信式智能格式（今天只显时分，今年显月日时分，往年显年月日）
const formatMessageTime = (message: any) => {
  const t = useDayjs()(message.createdAt);
  if (sysConfig.value.timeFormat === "timeAgo") return t.fromNow();
  const now = useDayjs()();
  if (t.isSame(now, "day")) return t.format("HH:mm");
  if (t.isSame(now, "year")) return t.format("M月D日 HH:mm");
  return t.format("YYYY-MM-DD");
};

// 获取动态图片和扩展信息
const fetchMemoImages = () => {
  if (!messages.value || messages.value.length === 0) return;

  messages.value.forEach(async (message) => {
    if (message.memoId && !fetchingMemoImages.value[message.memoId] && !memoImages.value[message.memoId]) {
      fetchingMemoImages.value[message.memoId] = true;
      try {
        // 获取单个动态数据，将id作为查询参数传递
        const memo = await useMyFetch<any>(`/memo/get?id=${message.memoId}`);

        if (memo) {
          // 存储memo扩展信息
          memoExts.value[message.memoId] = memo.ext || '{}';

          // 解析图片字符串为数组
          if (memo.imgs) {
            const imgs = memo.imgs.split(',').filter((img: string) => img.trim() !== '');
            memoImages.value[message.memoId] = imgs;
          }
        }
      } catch (error) {
        console.error(`获取动态 ${message.memoId} 图片失败:`, error);
        // 该 memo 可能已被删除，移除对应消息避免残留
        messages.value = messages.value.filter((m: any) => m.id !== message.id);
        syncUnread();
        messageChangedEvent.emit(-1);
      } finally {
        fetchingMemoImages.value[message.memoId] = false;
      }
    }
  });
};

// 获取memo的扩展JSON对象
const getMemoExtJSON = (memoId: number): ExtDTO => {
  try {
    return JSON.parse(memoExts.value[memoId] || "{}") as ExtDTO;
  } catch (error) {
    console.error("解析 ext 字段时出错:", error);
    return {} as ExtDTO;
  }
};

// 检查是否有媒体内容
const hasMediaContent = (memoId: number): boolean => {
  const extJSON = getMemoExtJSON(memoId);
  const memo = messages.value.find(m => m.memoId === memoId);

  return (
    (memo && memo.externalFavicon && memo.externalTitle && memo.externalUrl) ||
    (extJSON.music && extJSON.music.id) ||
    (extJSON.video &&
      (extJSON.video.type === 'bilibili' || extJSON.video.type === 'online') &&
      extJSON.video.value)
  );
};

// 获取媒体类型图标
const getMediaIcon = (memoId: number): string => {
  const extJSON = getMemoExtJSON(memoId);
  const memo = messages.value.find(m => m.memoId === memoId);

  if (memo && memo.externalFavicon && memo.externalTitle && memo.externalUrl) {
    return 'i-carbon-link';
  }
  if (extJSON.music && extJSON.music.id) {
    return 'i-carbon-play-filled';
  }
  if (extJSON.video && extJSON.video.value) {
    return 'i-carbon-play';
  }
  return 'i-carbon-media-library';
};

// 获取本地上传视频地址（用于缩略图显示视频帧）
const getOnlineVideoUrl = (memoId: number): string => {
  const extJSON = getMemoExtJSON(memoId);
  const video = extJSON.video;
  return video && video.type === 'online' && video.value ? video.value : '';
};

// 标记消息为已读
const markAsRead = async (messageId: number) => {
  if (!global.value.userinfo.token) return;

  try {
    await useMyFetch(`/message/read?id=${messageId}`, null, "POST")
    if (messages.value && messages.value.length > 0) {
      const index = messages.value.findIndex((msg) => msg.id === messageId);
      if (index !== -1) {
        messages.value[index].isRead = true;
        syncUnread();
        messageChangedEvent.emit(-1);
      }
    }
  } catch (error) {
    console.error("标记消息为已读失败:", error);
  }
};

// 处理消息点击
const handleMessageClick = async (message: any) => {
  if (!message.isRead) {
    await markAsRead(message.id);
  }
  closeDrawer();

  // 根据消息类型跳转到相应页面
  if (message.type === "comment" || message.type === "like") {
    navigateTo(`/memo/${message.memoId}`);
  }
};

const fetchAllMessages = async () => {
  if (fetching.value || !global.value.userinfo.token) return;

  fetching.value = true;
  try {
    const data = await useMyFetch<{ list: any[] }>("/message/all", null, "GET");
    messages.value = data?.list || [];
    // 过滤掉无效的 memo 关联消息（comment/like 但没有有效 memoId）
    messages.value = (messages.value || []).filter((m: any) => {
      return !(['comment', 'like'].includes(m.type)) || (m.memoId && Number(m.memoId) > 0);
    });
    syncUnread();
    fetchMemoImages();
  } catch (error) {
    console.error("获取所有消息失败:", error);
    messages.value = [];
  } finally {
    fetching.value = false;
  }
};

const deleteMessage = async (messageId: number) => {
  if (!global.value.userinfo.token) return;

  try {
    await useMyFetch(`/message/delete?id=${messageId}`, null, "DELETE");
    messages.value = messages.value.filter(msg => msg.id !== messageId);
    syncUnread();
    messageChangedEvent.emit(-1);
  } catch (error) {
    console.error("删除消息失败:", error);
  }
};

const showDeleteConfirm = ref(false);

// 头部「···」菜单：点击外部自动收起
const showMenu = ref(false);
const msgMenuRef = ref<HTMLElement>();
onClickOutside(msgMenuRef, () => {
  showMenu.value = false;
});

const hasUnread = computed(() => messages.value.some((msg: any) => !msg.isRead));

// 全部标记已读
const handleMarkAllRead = async () => {
  showMenu.value = false;
  if (!global.value.userinfo.token || !hasUnread.value) return;

  try {
    await useMyFetch("/message/read-all", null, "POST");
    messages.value.forEach((msg: any) => {
      msg.isRead = true;
    });
    syncUnread();
    messageChangedEvent.emit(-1);
    toast.success("已全部标记为已读");
  } catch (error) {
    console.error("标记已读失败:", error);
  }
};

const handleDeleteAllMessages = () => {
  if (messages.value.length === 0) return;
  showDeleteConfirm.value = true;
};

// 确认删除所有消息
const confirmDeleteAllMessages = async () => {
  showDeleteConfirm.value = false;
  if (!global.value.userinfo.token || messages.value.length === 0) return;

  try {
    await useMyFetch("/message/delete-all", null, "DELETE");
    messages.value = [];
    syncUnread();
    messageChangedEvent.emit(-1);
  } catch (error) {
    console.error("删除所有消息失败:", error);
  }
};

onMounted(() => {
  if (global.value.userinfo.token) {
    fetchAllMessages();
  }

  // 监听消息数量变化事件，刷新消息列表
  const unsubscribe = messageChangedEvent.on(() => {
    fetchAllMessages();
  });

  // 存储取消订阅函数，以便在组件卸载时调用
  onUnmounted(() => {
    unsubscribe();
  });
});
</script>

<style scoped>
/* 自定义滚动条样式 */
.scrollbar::-webkit-scrollbar {
  width: 6px;
}

.scrollbar::-webkit-scrollbar-track {
  background: transparent;
}

.scrollbar::-webkit-scrollbar-thumb {
  background-color: rgba(156, 163, 175, 0.5);
  border-radius: 3px;
}

.scrollbar::-webkit-scrollbar-thumb:hover {
  background-color: rgba(156, 163, 175, 0.8);
}

/* 暗色模式下的滚动条样式 */
.dark .scrollbar::-webkit-scrollbar-thumb {
  background-color: rgba(75, 85, 99, 0.5);
}

.dark .scrollbar::-webkit-scrollbar-thumb:hover {
  background-color: rgba(75, 85, 99, 0.8);
}
</style>
