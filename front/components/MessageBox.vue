<template>
  <div class="relative z-10 items-center" :class="focusMode || totalCount === 0 ? 'hidden' : 'hidden md:flex'">
    <UPopover v-model:open="showMessageBox" mode="click" :popper="{ placement: 'bottom-end', strategy: 'fixed', offsetDistance: 16 }">
      <div class="cursor-pointer relative flex items-center">
        <UIcon :name="stuck ? 'i-weui-bellring-on-outlined' : 'i-weui-bellring-on-filled'" class="w-5 h-5" />
        <span
          v-if="unreadCount > 0"
          class="absolute -top-0.5 -right-0.5 w-2 h-2 bg-red-500 rounded-full"
        />
      </div>

      <template #panel>
        <MessageBoxList />
      </template>
    </UPopover>

    <USlideover
      v-model="showDrawer"
      :ui="{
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
      }"
    >
      <div class="h-full overflow-hidden">
        <MessageBoxList drawer />
      </div>
    </USlideover>
  </div>
</template>

<script setup lang="ts">
import { useGlobalState } from "~/store";
import { messageChangedEvent } from "~/event";
import { useEventListener, useLocalStorage } from "@vueuse/core";

const global = useGlobalState();
const focusMode = inject<Ref<boolean>>("focusMode", ref(false));

defineProps<{ stuck?: boolean }>();

const showMessageBox = ref(false);
const showDrawer = useState<boolean>("messageDrawerOpen", () => false);
const unreadState = useState<number>("messageUnreadCount", () => 0);
const unreadAvatarState = useState<string>("messageUnreadAvatar", () => "");
const totalCount = useState<number>("messageTotalCount", () => 0);
const latestIdState = useState<number>("messageLatestId", () => 0);
const unreadCount = computed(() => unreadState.value);

// 抽屉一旦打开即视为“已查看”，按用户记住当时最新消息 ID。
// 之后只有更新的消息才会让首页胶囊再次出现，与消息是否已读无关。
const capsuleViewedMap = useLocalStorage<Record<string, number>>("moments-message-capsule-viewed", {});
watch(showDrawer, (open) => {
  if (!open) return;
  const userId = String(global.value.userinfo?.id || "");
  const viewedId = capsuleViewedMap.value[userId] || 0;
  if (userId && latestIdState.value > viewedId) {
    capsuleViewedMap.value = { ...capsuleViewedMap.value, [userId]: latestIdState.value };
  }
});

// 页面滚动时自动收起消息盒子（面板内部滚动不会触发 window scroll）
useEventListener(window, "scroll", () => {
  if (showMessageBox.value) {
    showMessageBox.value = false;
  }
}, { passive: true });

// 进入专注模式时收起下拉面板
watch(focusMode, (v) => {
  if (v) showMessageBox.value = false;
});

// 拉取消息列表（铃铛红点、消息总数与首页未读胶囊共用）
const fetchUnreadCount = async () => {
  if (!global.value.userinfo.token) return;
  try {
    const data = await useMyFetch<{ list: any[] }>("/message/all", null, "GET");
    const list = data?.list || [];
    const unreadList = list.filter((m: any) => !m.isRead);
    unreadState.value = unreadList.length;
    totalCount.value = list.length;
    unreadAvatarState.value = unreadList[0]?.fromUserAvatar || "";
    latestIdState.value = list.reduce(
      (max: number, m: any) => Math.max(max, Number(m.id) || 0), 0
    );
  } catch (error) {
    console.error("获取未读消息数失败:", error);
  }
};

onMounted(() => {
  if (global.value.userinfo.token) {
    fetchUnreadCount();
  }

  // 监听消息数量变化事件：新消息未读数 +1，其余情况重新拉取
  const unsubscribe = messageChangedEvent.on((change) => {
    if (change > 0) {
      unreadState.value += change;
      latestIdState.value += change;
    }
    fetchUnreadCount();
  });

  onUnmounted(() => {
    unsubscribe();
    showDrawer.value = false;
  });
});
</script>
