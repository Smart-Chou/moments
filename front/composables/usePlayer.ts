import { createGlobalState } from '@vueuse/core'
import type { MusicItemDTO } from '~/types'
import { toast } from 'vue-sonner'

/**
 * 全局音乐播放器状态（应用级单例）：
 * - Audio 实例与应用同生命周期，路由切换不销毁，实现跨页面连续播放
 * - 歌单经 loadSongs 拉取一次后全局缓存（loaded 标记防重复请求）
 * - 音乐模板页与全局迷你播放条共用此状态
 */
export const usePlayer = createGlobalState(() => {
  const songs = ref<MusicItemDTO[]>([])
  const loaded = ref(false)
  const loading = ref(false)
  const currentIndex = ref(0)
  const isPlaying = ref(false)
  const currentTime = ref(0)
  const duration = ref(0)
  const seekValue = ref(0)
  const isDragging = ref(false)
  const playMode = ref<'order' | 'random'>('order')
  // 迷你播放器收起态提升到全局：动态卡片播放时可主动展开
  const collapsed = ref(true)

  let audio: HTMLAudioElement | null = null

  const currentSong = computed(() => songs.value[currentIndex.value])

  const displayTitle = computed(() => {
    const song = currentSong.value
    if (!song) return '暂无播放'
    if (song.title?.trim()) return song.title
    const fileName = song.id.split('/').pop() || '未知名歌曲'
    return fileName.replace(/\.[^/.]+$/, '')
  })

  const displayArtist = computed(() => currentSong.value?.artist?.trim() || '未知歌手')

  const songTitle = (song: MusicItemDTO) => {
    if (song.title?.trim()) return song.title
    const fileName = song.id.split('/').pop() || '未知名歌曲'
    return fileName.replace(/\.[^/.]+$/, '')
  }

  const songArtist = (song: MusicItemDTO) => song.artist?.trim() || '未知歌手'

  const formatTime = (time: number): string => {
    if (!time || isNaN(time)) return '0:00'
    const minutes = Math.floor(time / 60)
    const seconds = Math.floor(time % 60)
    return `${minutes}:${seconds.toString().padStart(2, '0')}`
  }

  /** 惰性创建全局 Audio 单例（仅浏览器），事件监听只挂一次 */
  const ensureAudio = (): HTMLAudioElement | null => {
    if (!import.meta.client) return null
    if (audio) return audio
    audio = new Audio()
    audio.preload = 'metadata'
    audio.volume = 0.8
    audio.addEventListener('loadedmetadata', () => {
      if (audio) duration.value = audio.duration
    })
    audio.addEventListener('timeupdate', () => {
      if (!audio || isDragging.value) return
      currentTime.value = audio.currentTime
      seekValue.value = audio.currentTime
    })
    audio.addEventListener('play', () => { isPlaying.value = true })
    audio.addEventListener('pause', () => { isPlaying.value = false })
    audio.addEventListener('ended', () => {
      isPlaying.value = false
      // 无论顺序还是随机都自动续播（列表循环）
      playNext()
    })
    audio.addEventListener('error', () => {
      if (currentSong.value?.id) toast.error('音频文件加载失败')
    })
    return audio
  }

  /** 预取各歌曲时长：new Audio 仅拉音频头部元数据（preload=metadata），loadedmetadata 后写回列表 */
  const prefetchDurations = () => {
    for (const song of songs.value) {
      if (song.duration) continue
      const probe = new Audio()
      probe.preload = 'metadata'
      probe.src = song.id
      probe.onloadedmetadata = () => {
        song.duration = probe.duration
      }
    }
  }

  /** 拉取歌单（全局缓存，loaded 后跳过；force 强制刷新） */
  const loadSongs = async (force = false) => {
    if ((loaded.value && !force) || loading.value) return
    loading.value = true
    try {
      const res = await useMyFetch<MusicItemDTO[]>('/memo/musicList', undefined, 'GET')
      songs.value = res || []
      loaded.value = true
      prefetchDurations()
    } catch {
      toast.error('音乐列表加载失败')
    } finally {
      loading.value = false
    }
  }

  const playSong = async (index: number, autoplay = true) => {
    if (!songs.value.length) return
    currentIndex.value = index
    currentTime.value = 0
    duration.value = 0
    seekValue.value = 0
    if (!autoplay) return
    const a = ensureAudio()
    if (!a) return
    a.src = currentSong.value.id
    try {
      await a.play()
    } catch {
      toast.error('音频播放失败')
    }
  }

  const togglePlay = () => {
    const a = ensureAudio()
    if (!a || !currentSong.value) return
    if (isPlaying.value) {
      a.pause()
    } else {
      if (!a.src) a.src = currentSong.value.id
      a.play().catch(() => toast.error('音频播放失败'))
    }
  }

  const togglePlayMode = () => {
    playMode.value = playMode.value === 'order' ? 'random' : 'order'
    toast.info(playMode.value === 'order' ? '顺序播放' : '随机播放')
  }

  const randomIndex = () => {
    if (songs.value.length <= 1) return currentIndex.value
    let r = currentIndex.value
    while (r === currentIndex.value) {
      r = Math.floor(Math.random() * songs.value.length)
    }
    return r
  }

  const playPrev = () => {
    if (playMode.value === 'random') {
      playSong(randomIndex(), true)
    } else {
      playSong((currentIndex.value - 1 + songs.value.length) % songs.value.length, true)
    }
  }

  const playNext = () => {
    if (playMode.value === 'random') {
      playSong(randomIndex(), true)
    } else {
      playSong((currentIndex.value + 1) % songs.value.length, true)
    }
  }

  const seek = () => {
    const a = ensureAudio()
    if (!a) return
    a.currentTime = seekValue.value
    currentTime.value = seekValue.value
  }

  return {
    songs,
    loaded,
    loading,
    currentIndex,
    isPlaying,
    currentTime,
    duration,
    seekValue,
    isDragging,
    playMode,
    collapsed,
    currentSong,
    displayTitle,
    displayArtist,
    songTitle,
    songArtist,
    formatTime,
    loadSongs,
    playSong,
    togglePlay,
    togglePlayMode,
    playPrev,
    playNext,
    seek
  }
})
