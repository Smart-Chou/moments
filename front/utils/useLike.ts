import { toast } from "vue-sonner"
import { memoChangedEvent, messageChangedEvent } from "~/event"
import { useGlobalState } from "~/store"
import { getGuestId, useMyFetch } from "./index"
import { useStorage } from '@vueuse/core'
import type { SysConfigVO } from "~/types"

/**
 * 点赞功能 Composable
 * 封装点赞相关的状态和逻辑
 */
export const useLike = (memoId: Ref<number>, userId: Ref<number>) => {
  const sysConfig = useState<SysConfigVO>("sysConfig")
  const global = useGlobalState()
  
  // 状态
  const liked = ref(false)
  const likeInfo = ref<{ id: number | string; name: string; avatarUrl?: string }[]>([])
  const likeNum = ref(0)
  const isLoading = ref(false)
  
  // 本地评论用户信息
  const localCommentUserinfo = useStorage('localCommentUserinfo', { username: "", website: "", email: "" })
  
  // Computed
  const visibleLikeInfo = computed(() => 
    likeInfo.value?.filter(info => info.name && info.name !== info.id) || []
  )
  
  const guestLikeNum = computed(() => 
    likeInfo.value?.filter(info => typeof info.id === 'string').length || 0
  )
  
  /**
   * 执行 Google reCAPTCHA 验证
   */
  const executeWithRecaptcha = async (action: string, callback: (token?: string) => Promise<void>) => {
    if (sysConfig.value.enableGoogleRecaptcha) {
      await new Promise<void>((resolve) => {
        grecaptcha.ready(() => {
          grecaptcha.execute(sysConfig.value.googleSiteKey, { action }).then(async (token) => {
            await callback(token)
            resolve()
          })
        })
      })
    } else {
      await callback()
    }
  }
  
  /**
   * 处理点赞/取消点赞
   */
  const handleLike = async () => {
    if (isLoading.value) return
    isLoading.value = true
    
    try {
      const guestId = await getGuestId()
      if (!guestId) return
      
      let params = `id=${memoId.value}&guestId=${guestId}`
      if (localCommentUserinfo.value.username) {
        params += `&guestName=${encodeURIComponent(localCommentUserinfo.value.username)}`
      }
  
      if (liked.value) {
        // 取消点赞
        if (!global.value.userinfo.token) {
          toast.warning('访客不允许取消点赞！')
          return
        }
        await useMyFetch(`/like/remove?${params}`)
        liked.value = false
        likeInfo.value = likeInfo.value.filter(
          l => l.id !== (global.value.userinfo.token ? global.value.userinfo.id : guestId)
        )
        toast.success('取消点赞成功')
      } else {
        // 点赞
        await executeWithRecaptcha('newComment', async (token) => {
          const url = token ? `/like/add?${params}&token=${token}` : `/like/add?${params}`
          await useMyFetch(url)
          liked.value = true
          toast.success('点赞成功')
        })
      }
      
      await getLike()
      memoChangedEvent.emit(memoId.value)
      
      if (global.value.userinfo.id !== userId.value) {
        messageChangedEvent.emit(liked.value ? 1 : -1)
      }
    } catch (error) {
      console.error('点赞操作失败:', error)
      toast.error('操作失败，请稍后重试')
    } finally {
      isLoading.value = false
    }
  }
  
  /**
   * 获取点赞信息
   */
  const getLike = async () => {
    const guestId = await getGuestId()
    if (!guestId) return
    
    try {
      const response = await useMyFetch<{
        likes: { id: number | string; name: string; avatarUrl?: string }[]
        total: number
      }>(`/like/get?id=${memoId.value}&guestId=${guestId}`)
      
      likeInfo.value = (response.likes || []).sort(
        (a, b) => Number(typeof b.id === 'number') - Number(typeof a.id === 'number')
      )
      likeNum.value = response.total
      liked.value = likeInfo.value?.some(
        info => info.id === (global.value.userinfo.token ? global.value.userinfo.id : guestId)
      ) || false
    } catch (error) {
      console.error("获取点赞信息失败:", error)
    }
  }
  
  return {
    // 状态
    liked,
    likeInfo,
    likeNum,
    isLoading,
    // Computed
    visibleLikeInfo,
    guestLikeNum,
    // 方法
    handleLike,
    getLike
  }
}
