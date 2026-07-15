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
    <div class="flex bg-white dark:bg-[#2b2b2b] shadow-md rounded overflow-hidden h-24">
      <!-- 封面 -->
      <div class="relative w-24 h-24 flex-shrink-0 bg-gray-200 dark:bg-neutral-700 group">
        <img src="/cover.webp" class="absolute inset-0 w-full h-full object-cover" alt="cover" />
        <div class="absolute inset-0 bg-gradient-to-br from-sky-50/80 to-indigo-100/80 dark:from-sky-900/60 dark:to-indigo-950/60 backdrop-blur-[3px]"></div>
        <div class="absolute inset-0 bg-white/10 dark:bg-black/20 backdrop-blur-[2px] transition-all duration-200 group-hover:bg-white/5 dark:group-hover:bg-black/20"></div>
        <button
          class="absolute rounded-full bg-black/20 backdrop-blur-[2px] border-2 border-white text-white flex items-center justify-center shadow-md hover:scale-105 active:scale-95 transition-all duration-300 ease-out"
          :class="isPlaying
            ? 'bottom-1.5 right-1.5 w-5 h-5 sm:bottom-2 sm:right-2'
            : 'top-1/2 left-1/2 -translate-x-1/2 -translate-y-1/2 w-8 h-8'"
          @click="togglePlay"
        >
          <UIcon
            name="i-weui-play-filled"
            class="absolute w-4 h-4 transition-all duration-300"
            :class="isPlaying ? 'opacity-0 scale-50 rotate-12' : 'opacity-100 scale-100 rotate-0'"
          />
          <UIcon
            name="i-weui-pause-filled"
            class="absolute w-4 h-4 transition-all duration-300"
            :class="isPlaying ? 'opacity-100 scale-100 rotate-0' : 'opacity-0 scale-50 -rotate-12'"
          />
        </button>
      </div>

      <!-- 右侧信息 -->
      <div class="flex-1 min-w-0 px-2 sm:px-3 py-1.5 sm:py-2 flex flex-col justify-between">
        <!-- 标题与歌手 -->
        <div class="min-w-0">
          <h3 class="text-xs sm:text-[13px] font-medium text-gray-900 dark:text-white truncate" :title="displayTitle + ' - ' + displayArtist">
            {{ displayTitle }} - {{ displayArtist }}
          </h3>
        </div>

        <!-- 歌词 -->
        <div
          v-if="hasLyrics"
          ref="lyricsContainerRef"
          class="lyrics-container flex-1 min-h-0 my-0.5 overflow-y-auto text-center select-none"
          @scroll="onLyricsScroll"
        >
          <div class="space-y-0.5 py-1">
            <div
              v-for="(line, index) in parsedLyrics"
              :key="index"
              :ref="el => setLyricLineRef(el, index)"
              class="transition-all duration-300 ease-out text-[11px] sm:text-xs leading-relaxed"
              :class="{
                'text-gray-900 dark:text-white font-medium': index === activeLyricIndex,
                'text-gray-400 dark:text-gray-500': index !== activeLyricIndex
              }"
            >
              {{ line.text || '...' }}
            </div>
          </div>
        </div>
        <div
          v-else
          class="flex-1 min-h-0 my-0.5 flex items-center justify-center text-[11px] sm:text-xs text-gray-400 dark:text-gray-500"
        >
          暂无歌词
        </div>

        <!-- 进度条与时间 -->
        <div class="flex items-center gap-2 sm:gap-3">
          <URange
            v-model="seekValue"
            :min="0"
            :max="duration || 100"
            :step="0.1"
            color="sky"
            size="sm"
            class="flex-1 music-range"
            :ui="{
              track: {
                background: '[&::-webkit-slider-runnable-track]:bg-gray-300 [&::-moz-range-track]:bg-gray-300 [&::-webkit-slider-runnable-track]:dark:bg-gray-600 [&::-moz-range-track]:dark:bg-gray-600',
                size: {
                  sm: '[&::-webkit-slider-runnable-track]:h-0.5 [&::-moz-range-track]:h-0.5'
                }
              },
              progress: {
                background: 'bg-sky-300 dark:bg-sky-400',
                size: {
                  sm: 'h-0.5'
                }
              },
              thumb: {
                background: '[&::-webkit-slider-thumb]:bg-sky-300 [&::-webkit-slider-thumb]:dark:bg-sky-400 [&::-moz-range-thumb]:bg-sky-300 [&::-moz-range-thumb]:dark:bg-sky-400',
                ring: '[&::-webkit-slider-thumb]:ring-0',
                size: {
                  sm: '[&::-webkit-slider-thumb]:h-3 [&::-moz-range-thumb]:h-3 [&::-webkit-slider-thumb]:w-3 [&::-moz-range-thumb]:w-3 [&::-webkit-slider-thumb]:-mt-[5px] [&::-moz-range-thumb]:-mt-[5px]'
                }
              }
            }"
            @mousedown="isDragging = true"
            @mouseup="isDragging = false"
            @touchstart="isDragging = true"
            @touchend="isDragging = false"
            @change="seek"
          />
          <span class="text-[10px] sm:text-[11px] text-gray-500 dark:text-gray-400 tabular-nums flex-shrink-0">
            {{ formatTime(currentTime) }} / {{ formatTime(duration) }}
          </span>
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

.music-range input[type="range"]::-webkit-slider-thumb {
  opacity: 0;
  transition: opacity 0.2s ease;
}
.music-range input[type="range"]::-moz-range-thumb {
  opacity: 0;
  transition: opacity 0.2s ease;
}
.music-range:hover input[type="range"]::-webkit-slider-thumb {
  opacity: 1;
}
.music-range:hover input[type="range"]::-moz-range-thumb {
  opacity: 1;
}
</style>
