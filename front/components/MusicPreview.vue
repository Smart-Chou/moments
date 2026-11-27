<template>
  <meting-js
    v-if="id && server && type && api && server !== 'local'"
    :server="server"
    :type="type"
    :id="id"
    :api="api"
  />

  <div v-else-if="server === 'local' && id" class="w-full mb-4">
    <div class="flex bg-white dark:bg-[#1E1E1E] ring-1 ring-black/[0.06] dark:ring-white/10 rounded-xl overflow-hidden h-[88px]">
      <!-- 封面：黑胶唱片造型，中心圆标展示上传的歌曲封面 -->
      <div class="w-[88px] h-[88px] flex-shrink-0 flex items-center justify-center bg-[#F2F2F2] dark:bg-[#181818]">
        <div class="relative w-[76px] h-[76px] rounded-full bg-[#0c0d0e] shadow-md shadow-black/25 ring-1 ring-black/40 flex items-center justify-center">
          <div class="absolute inset-[3px] rounded-full vinyl-grooves" :class="isPlaying ? 'vinyl-spinning' : ''"></div>
          <div class="absolute inset-[3px] rounded-full vinyl-sheen pointer-events-none"></div>
          <div class="relative w-11 h-11 rounded-full overflow-hidden ring-1 ring-black/60" :class="isPlaying ? 'vinyl-spinning' : ''">
            <img :src="cover || '/cover.webp'" class="w-full h-full object-cover" alt="歌曲封面" />
          </div>
          <button
            class="absolute w-8 h-8 rounded-full flex items-center justify-center text-white drop-shadow-[0_1px_3px_rgba(0,0,0,0.8)] hover:opacity-80 active:scale-95 transition-all"
            :title="isPlaying ? '暂停' : '播放'"
            @click="togglePlay"
          >
            <UIcon
              name="i-weui-play-filled"
              class="absolute w-5 h-5 transition-all duration-300"
              :class="isPlaying ? 'opacity-0 scale-50 rotate-12' : 'opacity-100 scale-100 rotate-0'"
            />
            <UIcon
              name="i-weui-pause-filled"
              class="absolute w-5 h-5 transition-all duration-300"
              :class="isPlaying ? 'opacity-100 scale-100 rotate-0' : 'opacity-0 scale-50 -rotate-12'"
            />
          </button>
        </div>
      </div>

      <!-- 中间信息 -->
      <div class="flex-1 min-w-0 px-3 py-2 flex flex-col justify-between gap-1">
        <h3 class="text-sm font-medium leading-tight text-gray-900 dark:text-white truncate" :title="displayTitle">
          {{ displayTitle }}
        </h3>
        <p
          class="text-xs leading-tight text-gray-500 dark:text-gray-400 truncate select-none"
          :title="hasLyrics && isPlaying ? currentLyricText : displayArtist"
        >
          {{ hasLyrics && isPlaying ? currentLyricText : displayArtist }}
        </p>

        <!-- 进度条与时间 -->
        <div class="flex items-center gap-2">
          <URange
            v-model="seekValue"
            :min="0"
            :max="duration || 100"
            :step="0.1"
            size="sm"
            class="flex-1 min-w-0 music-range"
            :ui="{
              track: {
                background: '[&::-webkit-slider-runnable-track]:bg-black/[0.06] [&::-moz-range-track]:bg-black/[0.06] [&::-webkit-slider-runnable-track]:dark:bg-white/10 [&::-moz-range-track]:dark:bg-white/10',
                size: {
                  sm: '[&::-webkit-slider-runnable-track]:h-[3px] [&::-moz-range-track]:h-[3px]'
                }
              },
              progress: {
                background: 'bg-[#07C160]',
                size: {
                  sm: 'h-[3px]'
                }
              },
              thumb: {
                background: '[&::-webkit-slider-thumb]:bg-[#07C160] [&::-moz-range-thumb]:bg-[#07C160]',
                ring: '[&::-webkit-slider-thumb]:ring-0 [&::-moz-range-thumb]:ring-0',
                size: {
                  sm: '[&::-webkit-slider-thumb]:h-2.5 [&::-webkit-slider-thumb]:w-2.5 [&::-webkit-slider-thumb]:-mt-[4px] [&::-moz-range-thumb]:h-2.5 [&::-moz-range-thumb]:w-2.5'
                }
              }
            }"
            @mousedown="onSeekStart"
            @mouseup="onSeekEnd"
            @touchstart="onSeekStart"
            @touchend="onSeekEnd"
            @change="seek"
          />
          <span class="text-[10px] text-gray-400 dark:text-gray-500 tabular-nums flex-shrink-0">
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
import type { MusicDTO, SysConfigVO } from "@/types";
import type { LyricLine } from "~/utils/lrc";
import { toast } from "vue-sonner";
import { usePlayer } from "~/composables/usePlayer";

const props = defineProps<MusicDTO>();

const player = usePlayer();
const sysConfig = useState<SysConfigVO>('sysConfig');
const globalEnabled = computed(() => sysConfig.value?.enableMusicPlayer !== false);

const audioRef = ref<HTMLAudioElement>();
const localPlaying = ref(false);
const localTime = ref(0);
const localDuration = ref(0);
const volume = ref(0.8);
const localSeek = ref(0);
const isDragging = ref(false);
const activeLyricIndex = ref(-1);
// 兜底匹配（标题+歌手）时记录全局歌单里实际歌曲地址，保证卡片能正确认领播放状态
const boundGlobalId = ref<string | null>(null);

// 全局播放器选中这张卡片对应的歌曲时，卡片状态改由全局播放器接管
const boundToGlobal = computed(() =>
  globalEnabled.value && !!props.id &&
  player.currentSong.value?.id === (boundGlobalId.value ?? props.id)
);
const isPlaying = computed(() => boundToGlobal.value ? player.isPlaying.value : localPlaying.value);
const currentTime = computed(() => boundToGlobal.value ? player.currentTime.value : localTime.value);
const duration = computed(() => boundToGlobal.value ? player.duration.value : localDuration.value);
const seekValue = computed({
  get: () => boundToGlobal.value ? player.seekValue.value : localSeek.value,
  set: (v: number) => {
    if (boundToGlobal.value) player.seekValue.value = v;
    else localSeek.value = v;
  }
});

const hasLyrics = computed(() => props.server === 'local' && !!props.lyrics?.trim());

const parsedLyrics = computed<LyricLine[]>(() => {
  if (!props.lyrics) return [];
  return parseLRC(props.lyrics);
});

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

  activeLyricIndex.value = index;
};

// 本地与全局两种时间源统一驱动歌词高亮
watch(currentTime, updateActiveLyric);

const currentLyricText = computed(() => {
  if (parsedLyrics.value.length === 0) return '...';
  if (activeLyricIndex.value < 0) {
    return parsedLyrics.value[0].text || '...';
  }
  return parsedLyrics.value[activeLyricIndex.value]?.text || '...';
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

// 在全局歌单里定位同一首歌：音频地址优先，标题+歌手兜底
const findGlobalIndex = () => {
  const list = player.songs.value;
  let index = list.findIndex(song => song.id === props.id);
  if (index < 0 && props.title?.trim()) {
    index = list.findIndex(song =>
      song.title === props.title && (!props.artist || song.artist === props.artist)
    );
  }
  return index;
};

const toggleLocalPlay = () => {
  if (!audioRef.value) return;

  if (localPlaying.value) {
    audioRef.value.pause();
  } else {
    audioRef.value.play().catch((error) => {
      console.error("播放失败:", error);
      toast.error("音频播放失败");
    });
  }
};

const togglePlay = async () => {
  // 全局播放器关闭、非本地歌曲或歌单里找不到时，退化为卡片独立播放
  if (!globalEnabled.value || props.server !== 'local' || !props.id) {
    toggleLocalPlay();
    return;
  }

  await player.loadSongs();
  const index = findGlobalIndex();
  if (index < 0) {
    // 歌单里没有这首歌，避免与全局播放器同时发声
    if (player.isPlaying.value) player.togglePlay();
    toggleLocalPlay();
    return;
  }

  // 交给全局播放器：暂停卡片自带 audio 避免双重发声，并自动展开迷你播放器
  audioRef.value?.pause();
  player.collapsed.value = false;
  boundGlobalId.value = player.songs.value[index]?.id ?? null;
  if (player.currentSong.value?.id === boundGlobalId.value) {
    player.togglePlay();
  } else {
    await player.playSong(index, true);
  }
};

const seek = () => {
  if (boundToGlobal.value) {
    player.seek();
    return;
  }
  if (!audioRef.value) return;
  audioRef.value.currentTime = seekValue.value;
  updateActiveLyric();
};

const onSeekStart = () => {
  isDragging.value = true;
  player.isDragging.value = true;
};
const onSeekEnd = () => {
  isDragging.value = false;
  player.isDragging.value = false;
};

const formatTime = (time: number): string => {
  if (!time || isNaN(time)) return "0:00";
  const minutes = Math.floor(time / 60);
  const seconds = Math.floor(time % 60);
  return `${minutes}:${seconds.toString().padStart(2, "0")}`;
};

const onLoadedMetadata = () => {
  if (!audioRef.value) return;
  localDuration.value = audioRef.value.duration;
  audioRef.value.volume = volume.value;
};

const onTimeUpdate = () => {
  if (!audioRef.value || isDragging.value || boundToGlobal.value) return;
  localTime.value = audioRef.value.currentTime;
  localSeek.value = localTime.value;
  updateActiveLyric();
};

const onEnded = () => {
  localPlaying.value = false;
  localTime.value = 0;
  localSeek.value = 0;
  activeLyricIndex.value = -1;
};

const onPlay = () => {
  localPlaying.value = true;
  if (hasLyrics.value) {
    updateActiveLyric();
  }
};

const onPause = () => {
  localPlaying.value = false;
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
});
</script>

<style scoped>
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
