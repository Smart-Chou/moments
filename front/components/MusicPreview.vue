<template>
  <meting-js
    v-if="id && server && type && api && server !== 'local'"
    :server="server"
    :type="type"
    :id="id"
    :api="api"
  />

  <div
    v-else-if="server === 'local' && id"
    class="music-player-container w-full mb-4"
  >
    <div class="relative rounded-lg sm:rounded-xl overflow-hidden shadow-lg shadow-gray-300/30 dark:shadow-black/30 border border-gray-200/60 dark:border-gray-700/60">
      <div
        class="absolute inset-[-30%] bg-gradient-to-br from-emerald-400 via-[#07C160] to-teal-500 blur-3xl scale-125 transition-opacity duration-700"
        :class="isPlaying ? 'opacity-25 dark:opacity-30' : 'opacity-15 dark:opacity-20'"
      ></div>

      <div class="relative bg-gradient-to-br from-white via-white to-emerald-50/60 dark:from-neutral-800/90 dark:via-neutral-800/90 dark:to-emerald-900/15 backdrop-blur-xl p-2 sm:p-4">
        <div class="flex items-center gap-4">
          <div class="w-12 h-12 sm:w-14 sm:h-14 flex-shrink-0 rounded shadow-md shadow-gray-300/40 dark:shadow-black/30 overflow-hidden relative bg-gray-200 dark:bg-neutral-700">
            <img src="/cover.webp" class="w-full h-full object-cover" alt="cover" />
            <div class="absolute inset-0 bg-white/20 dark:bg-black/30 backdrop-blur-md flex items-center justify-center">
              <UIcon
                name="i-carbon-music"
                class="w-6 h-6 text-white drop-shadow-md"
                :class="isPlaying ? 'animate-[spin_3s_linear_infinite]' : ''"
              />
            </div>
          </div>

          <div class="flex-1 min-w-0">
            <h3 class="text-base font-bold text-gray-900 dark:text-white truncate leading-tight" :title="displayTitle">
              {{ displayTitle }}
            </h3>
            <p class="text-sm text-gray-500 dark:text-gray-400 truncate mt-0.5" :title="displayArtist">
              {{ displayArtist }}
            </p>
          </div>

          <button
            class="w-10 h-10 sm:w-12 sm:h-12 rounded-full bg-gradient-to-br from-[#07C160] to-emerald-500 hover:from-[#06ad56] hover:to-emerald-600 text-white flex items-center justify-center shadow-lg shadow-emerald-500/40 hover:shadow-xl hover:shadow-emerald-500/50 active:scale-95 transition-all duration-200"
            @click="togglePlay"
          >
            <UIcon :name="isPlaying ? 'i-carbon-pause' : 'i-carbon-play'" class="w-5 h-5 drop-shadow-sm" />
          </button>
        </div>

        <div
          class="overflow-hidden transition-all duration-500 ease-out"
          :class="isPlaying ? 'max-h-[220px] opacity-100 mt-4' : 'max-h-0 opacity-0'"
        >
          <div class="space-y-5">
            <div class="flex items-center gap-3">
              <span class="text-xs text-gray-500 dark:text-gray-400 w-9 text-right tabular-nums">
                {{ formatTime(currentTime) }}
              </span>
              <URange
                v-model="seekValue"
                :min="0"
                :max="duration || 100"
                :step="0.1"
                color="primary"
                size="sm"
                class="flex-1"
                @mousedown="isDragging = true"
                @mouseup="isDragging = false"
                @touchstart="isDragging = true"
                @touchend="isDragging = false"
                @change="seek"
              />
              <span class="text-xs text-gray-500 dark:text-gray-400 w-9 tabular-nums">
                {{ formatTime(duration) }}
              </span>
            </div>

            <div
              v-if="hasLyrics"
              ref="lyricsContainerRef"
              class="lyrics-container lyrics-mask h-48 overflow-y-auto text-center select-none"
              @scroll="onLyricsScroll"
            >
              <div class="space-y-4 py-16">
                <div
                  v-for="(line, index) in parsedLyrics"
                  :key="index"
                  :ref="el => setLyricLineRef(el, index)"
                  class="transition-all duration-300 ease-out text-sm"
                  :class="{
                    'text-gray-900 dark:text-white font-bold': index === activeLyricIndex,
                    'text-gray-400 dark:text-gray-500': index !== activeLyricIndex
                  }"
                >
                  {{ line.text || '...' }}
                </div>
              </div>
              <div v-if="parsedLyrics.length === 0" class="text-sm text-gray-400 dark:text-gray-500 py-8">
                暂无歌词
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>

  <audio
    v-if="server === 'local' && id"
    ref="audioRef"
    :src="id"
    @loadedmetadata="onLoadedMetadata"
    @timeupdate="onTimeUpdate"
    @ended="onEnded"
    @play="onPlay"
    @pause="onPause"
    @error="onError"
    class="hidden"
    preload="metadata"
  />
</template>

<script setup lang="ts">
import type { MusicDTO } from "@/types";
import { toast } from "vue-sonner";

interface LyricLine {
  time: number;
  text: string;
}

const props = defineProps<MusicDTO>();

const audioRef = ref<HTMLAudioElement>();
const isPlaying = ref(false);
const currentTime = ref(0);
const duration = ref(0);
const volume = ref(0.8);
const seekValue = ref(0);
const isDragging = ref(false);
const lyricsContainerRef = ref<HTMLElement>();
const lyricLineRefs = ref<HTMLElement[]>([]);
const activeLyricIndex = ref(-1);
const scrollRafId = ref<number | null>(null);
const isUserScrollingLyrics = ref(false);
const lyricsScrollTimer = ref<number | null>(null);

const hasLyrics = computed(() => props.server === 'local' && !!props.lyrics?.trim());

const parsedLyrics = computed<LyricLine[]>(() => {
  if (!props.lyrics) return [];
  return parseLRC(props.lyrics);
});

const parseLRC = (lrc: string): LyricLine[] => {
  const lines = lrc.split(/\r?\n/);
  const result: LyricLine[] = [];

  for (const line of lines) {
    const trimmed = line.trim();
    if (!trimmed) continue;

    if (/^\[(ti|ar|al|by|offset|la|re|ve|tool):/i.test(trimmed)) {
      continue;
    }

    const timeTags = trimmed.match(/\[(\d{2}):(\d{2})\.(\d{2,3})\]/g);
    if (!timeTags) continue;

    const text = trimmed.replace(/\[\d{2}:\d{2}\.\d{2,3}\]/g, '').trim();

    for (const tag of timeTags) {
      const match = tag.match(/\[(\d{2}):(\d{2})\.(\d{2,3})\]/);
      if (!match) continue;

      const minutes = parseInt(match[1], 10);
      const seconds = parseInt(match[2], 10);
      let millis = parseInt(match[3], 10);
      if (match[3].length === 2) {
        millis *= 10;
      }

      const time = minutes * 60 + seconds + millis / 1000;
      result.push({ time, text });
    }
  }

  return result.sort((a, b) => a.time - b.time);
};

const setLyricLineRef = (el: Element | ComponentPublicInstance | null, index: number) => {
  if (el instanceof HTMLElement) {
    lyricLineRefs.value[index] = el;
  }
};

const updateActiveLyric = () => {
  if (parsedLyrics.value.length === 0) {
    activeLyricIndex.value = -1;
    return;
  }

  const time = currentTime.value;
  let index = -1;

  for (let i = 0; i < parsedLyrics.value.length; i++) {
    if (parsedLyrics.value[i].time <= time) {
      index = i;
    } else {
      break;
    }
  }

  if (index !== activeLyricIndex.value) {
    activeLyricIndex.value = index;
    if (!isUserScrollingLyrics.value) {
      scrollToActiveLyric();
    }
  }
};

const onLyricsScroll = () => {
  isUserScrollingLyrics.value = true;
  if (lyricsScrollTimer.value !== null) {
    clearTimeout(lyricsScrollTimer.value);
  }
  lyricsScrollTimer.value = window.setTimeout(() => {
    isUserScrollingLyrics.value = false;
    scrollToActiveLyric();
  }, 1000);
};

const scrollToActiveLyric = () => {
  if (isUserScrollingLyrics.value) return;

  nextTick(() => {
    const container = lyricsContainerRef.value;
    const activeLine = lyricLineRefs.value[activeLyricIndex.value];
    if (!container || !activeLine || activeLyricIndex.value < 0) return;

    const containerRect = container.getBoundingClientRect();
    const lineRect = activeLine.getBoundingClientRect();
    const lineOffset = lineRect.top - containerRect.top + container.scrollTop;

    const containerHeight = container.clientHeight;
    const targetTop = lineOffset + activeLine.clientHeight / 2 - containerHeight / 2;
    const maxScrollTop = container.scrollHeight - containerHeight;
    const targetScrollTop = Math.max(0, Math.min(targetTop, maxScrollTop));
    const startScrollTop = container.scrollTop;
    const distance = targetScrollTop - startScrollTop;

    if (Math.abs(distance) < 1) return;

    if (scrollRafId.value !== null) {
      cancelAnimationFrame(scrollRafId.value);
    }

    const duration = 250;
    const startTime = performance.now();

    const easeOutQuad = (t: number) => t * (2 - t);

    const step = (currentTime: number) => {
      const elapsed = currentTime - startTime;
      const progress = Math.min(elapsed / duration, 1);
      const eased = easeOutQuad(progress);
      const nextScrollTop = startScrollTop + distance * eased;

      container.scrollTo({ top: nextScrollTop });

      if (progress < 1) {
        scrollRafId.value = requestAnimationFrame(step);
      } else {
        scrollRafId.value = null;
      }
    };

    scrollRafId.value = requestAnimationFrame(step);
  });
};

watch(() => props.lyrics, () => {
  activeLyricIndex.value = -1;
  lyricLineRefs.value = [];
  nextTick(() => {
    if (lyricsContainerRef.value) {
      lyricsContainerRef.value.scrollTo({ top: 0 });
    }
  });
});

const displayTitle = computed(() => {
  if (props.server === 'local' && props.title && props.title.trim()) {
    return props.title.length > 20 ? props.title.substring(0, 20) + '...' : props.title;
  }

  if (!props.id) return "未知名歌曲";
  const fileName = props.id.split("/").pop() || props.id;
  const nameWithoutExt = fileName.replace(/\.[^/.]+$/, "");

  if (nameWithoutExt.length > 20) {
    return nameWithoutExt.substring(0, 20) + "...";
  }

  return nameWithoutExt;
});

const displayArtist = computed(() => {
  if (props.server === 'local' && props.artist && props.artist.trim()) {
    return props.artist.length > 30 ? props.artist.substring(0, 30) + '...' : props.artist;
  }

  return props.server === 'local' ? "未知名歌手" : "本地音频文件";
});

const togglePlay = () => {
  if (!audioRef.value) return;

  if (isPlaying.value) {
    audioRef.value.pause();
  } else {
    audioRef.value.play().catch((error) => {
      console.error("播放失败:", error);
      toast.error("音频播放失败");
    });
  }
};

const seek = () => {
  if (!audioRef.value) return;
  audioRef.value.currentTime = seekValue.value;
  updateActiveLyric();
};

const formatTime = (time: number): string => {
  if (!time || isNaN(time)) return "0:00";
  const minutes = Math.floor(time / 60);
  const seconds = Math.floor(time % 60);
  return `${minutes}:${seconds.toString().padStart(2, "0")}`;
};

const onLoadedMetadata = () => {
  if (!audioRef.value) return;
  duration.value = audioRef.value.duration;
  audioRef.value.volume = volume.value;
};

const onTimeUpdate = () => {
  if (!audioRef.value || isDragging.value) return;
  currentTime.value = audioRef.value.currentTime;
  seekValue.value = currentTime.value;
  updateActiveLyric();
};

const onEnded = () => {
  isPlaying.value = false;
  currentTime.value = 0;
  seekValue.value = 0;
  activeLyricIndex.value = -1;
};

const onPlay = () => {
  isPlaying.value = true;
  if (hasLyrics.value) {
    updateActiveLyric();
    scrollToActiveLyric();
  }
};

const onPause = () => {
  isPlaying.value = false;
  if (lyricsScrollTimer.value !== null) {
    clearTimeout(lyricsScrollTimer.value);
    lyricsScrollTimer.value = null;
  }
  isUserScrollingLyrics.value = false;
};

const onError = (error: Event) => {
  if (!props.id || props.id.trim() === '') {
    return;
  }
  console.error("音频加载错误:", error);
  toast.error("音频文件加载失败");
};

onMounted(() => {
  if (audioRef.value) {
    audioRef.value.volume = volume.value;
  }
});

onUnmounted(() => {
  if (audioRef.value) {
    audioRef.value.pause();
  }
  if (scrollRafId.value !== null) {
    cancelAnimationFrame(scrollRafId.value);
    scrollRafId.value = null;
  }
  if (lyricsScrollTimer.value !== null) {
    clearTimeout(lyricsScrollTimer.value);
    lyricsScrollTimer.value = null;
  }
});
</script>

<style scoped>
.lyrics-container::-webkit-scrollbar {
  display: none;
}
.lyrics-container {
  -ms-overflow-style: none;
  scrollbar-width: none;
}
.lyrics-mask {
  -webkit-mask-image: linear-gradient(to bottom, transparent 0%, rgba(0, 0, 0, 1) 15%, rgba(0, 0, 0, 1) 85%, transparent 100%);
  mask-image: linear-gradient(to bottom, transparent 0%, rgba(0, 0, 0, 1) 15%, rgba(0, 0, 0, 1) 85%, transparent 100%);
}
</style>
