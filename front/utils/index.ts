import type { ResultVO, SysConfigVO, CommentVO } from "~/types"
import { toast } from "vue-sonner"
import { useGlobalState } from "~/store"
import markdownit from "markdown-it"
import { fromHighlighter } from "@shikijs/markdown-it/core"
import { createHighlighterCore } from "shiki/core"
import { parseEmojis } from "./emoji"

const global = useGlobalState()

export const useMyFetch = async <T>(
  url: string,
  data?: any,
  methodOrSignal?: "GET" | "POST" | "PUT" | "DELETE" | "PATCH" | AbortSignal,
  signal?: AbortSignal,
) => {
  let method = "POST"
  let actualSignal: AbortSignal | undefined = signal
  let body = data

  if (methodOrSignal) {
    if (typeof methodOrSignal === "string") {
      method = methodOrSignal
    } else {
      actualSignal = methodOrSignal
    }
  }

  if (method === "GET" || method === "DELETE") {
    body = undefined
  }

  const headers: Record<string, string> = {}

  const userinfo = global.value.userinfo
  if (userinfo.token) {
    headers["x-api-token"] = userinfo.token
  }

  // 规范化URL，避免/api重复
  let fullUrl = url
  if (!url.startsWith('/api') && !url.startsWith('http')) {
    fullUrl = `/api${url.startsWith('/') ? '' : '/'}${url}`
  }

  const res = await $fetch<ResultVO<T>>(fullUrl, {
    method: method.toLowerCase() as any,
    body,
    headers,
    signal: actualSignal,
    cache: "no-store",
  })

  if (!res || res.code !== 0) {
    if (!res) {
      throw new Error("请求失败")
    }

    if (res.code === 3 || res.code === 4) {
      global.value.userinfo = {}
      window.location.href = "/"
      throw new Error(res.message || "请求失败")
    }

    throw new Error(res.message)
  }

  return res.data
}

type OnProgressCallback = (progress: number) => void

type OnTotalProgressCallback = (
  totalCount: number,
  currentCount: number,
  name: string,
  progress: number,
) => void

const upload2S3WithProgress = async (
  preSignedUrl: string,
  file: File,
  onProgress: OnProgressCallback,
): Promise<void> =>
  new Promise<void>((resolve, reject) => {
    const xhr = new XMLHttpRequest()

    xhr.addEventListener("load", () => {
      if (xhr.status >= 200 && xhr.status < 300) {
        resolve()
      } else {
        reject(new Error(`HTTP ${xhr.status}`))
      }
    })
    xhr.addEventListener("error", () => reject(new Error("File upload failed")))
    xhr.addEventListener("abort", () =>
      reject(new Error("File upload aborted")),
    )
    xhr.upload.addEventListener("progress", e => onProgress(e.loaded / e.total))

    xhr.open("PUT", preSignedUrl, true)
    xhr.setRequestHeader("Content-Type", file.type || "application/octet-stream")
    xhr.send(file)
  })

const upload2S3 = async (
  files: FileList,
  onProgress?: OnTotalProgressCallback,
): Promise<string[]> => {
  const result: string[] = []

  for (let i = 0; i < files.length; i++) {
    try {
      const res = await useMyFetch<{
        preSignedUrl: string
        imageUrl: string
      }>("/file/s3PreSigned", {
        contentType: files[i].type,
        filename: files[i].name,
      })

      if (!res || !res.preSignedUrl) {
        toast.error("获取 S3 上传地址失败")
        continue
      }

      const file = files[i]
      await upload2S3WithProgress(res.preSignedUrl, file, progress => {
        if (onProgress) {
          onProgress(files.length, i + 1, file.name, progress)
        }
      })
      result.push(res.imageUrl)
    } catch (err) {
      toast.error(`上传文件到 S3 失败, ${err}`)
    }
  }

  return result
}

const uploadFile2ServerWithProgress = (
  url: string,
  file: File,
  onProgress: OnProgressCallback,
): Promise<string[]> =>
  new Promise<string[]>((resolve, reject) => {
    const xhr = new XMLHttpRequest()

    xhr.addEventListener("load", () => {
      try {
        const res = JSON.parse(xhr.responseText)
        if (!res || res.code !== 0) {
          return reject(new Error(`${res?.message || "请求失败"}`))
        }

        resolve(res.data || [])
      } catch {
        reject(new Error(`上传失败 (HTTP ${xhr.status})`))
      }
    })
    xhr.addEventListener("error", () => reject(new Error("File upload failed")))
    xhr.addEventListener("abort", () =>
      reject(new Error("File upload aborted")),
    )
    xhr.upload.addEventListener("progress", e => onProgress(e.loaded / e.total))

    xhr.open("POST", url, true)

    const userinfo = global.value.userinfo
    if (userinfo.token) {
      xhr.setRequestHeader("x-api-token", userinfo.token)
    }

    const formData = new FormData()
    formData.append("files", file)

    xhr.send(formData)
  })

const uploadFile2Server = async (
  files: FileList,
  onProgress?: OnTotalProgressCallback,
): Promise<string[]> => {
  const result: string[] = []

  for (let i = 0; i < files.length; i++) {
    try {
      const file = files[i]
      if (onProgress) {
        onProgress(files.length, i + 1, file.name, 0)
      }

      const urlList = await uploadFile2ServerWithProgress(
        "/api/file/upload",
        file,
        progress => {
          if (onProgress) {
            onProgress(files.length, i + 1, file.name, progress)
          }
        },
      )

      if (!urlList.length) {
        toast.error(`上传文件到服务器失败`)
        continue
      }

      result.push(...urlList)
    } catch (e) {
      toast.error(`上传文件到服务器失败, ${e}`)
    }
  }

  return result
}

export const useUpload = async (
  files: FileList,
  onProgress?: OnTotalProgressCallback,
): Promise<string[]> => {
  if (files.length === 0) {
    toast.error("没有选择文件")
    return []
  }

  const sysConfig = useState<SysConfigVO>("sysConfig")
  if (sysConfig.value.enableS3) {
    return upload2S3(files, onProgress)
  }

  return uploadFile2Server(files, onProgress)
}

// 创建 markdown 渲染器并添加表情包支持
const mdRenderer = markdownit({
  html: true,
  linkify: true,
  typographer: true,
  breaks: true,
})

// 添加表情包渲染规则
mdRenderer.renderer.rules.text = (tokens, idx, options, env, self) => {
  const content = tokens[idx].content;
  // 解析表情包语法
  return parseEmojis(content);
};

export const md = mdRenderer

createHighlighterCore({
  themes: [import("shiki/themes/github-dark.mjs")],
  langs: [
    import("shiki/langs/c.mjs"),
    import("shiki/langs/css.mjs"),
    import("shiki/langs/html.mjs"),
    import("shiki/langs/javascript.mjs"),
    import("shiki/langs/json.mjs"),
    import("shiki/langs/python.mjs"),
    import("shiki/langs/shellscript.mjs"),
    import("shiki/langs/sql.mjs"),
    import("shiki/langs/tsx.mjs"),
    import("shiki/langs/xml.mjs"),
    import("shiki/langs/yaml.mjs"),
    import("shiki/langs/go.mjs"),
  ],
  loadWasm: import("shiki/wasm"),
}).then(highlighter => {
  md.use(
    //@ts-ignore
    fromHighlighter(highlighter, {
      themes: {
        light: "github-dark",
        dark: "github-dark",
      },
    }),
  )
})
export const getGuestId = async () => {
  const cachedGuestId = localStorage.getItem('guestId');
  if (cachedGuestId) {
    return cachedGuestId;
  }

  try {
    const response = await useMyFetch<string>("/like/setGuestId");
    localStorage.setItem('guestId', response);
    return response;
  } catch (error) {
    toast.error("获取访客 ID 失败，请稍后重试！");
    return null;
  }
};

// 视频URL解析相关
export const bilibiliUrlTemplateList = [
  {
    reg: /src=['"](?:https?:)?(?:\/)*([^'"]+)['"]/,
    template: 'https://@{placeholder}',
  },
  {
    reg: /av(\d+)/i,
    template: 'https://player.bilibili.com/player.html?aid=@{placeholder}',
  },
  {
    reg: /(bv[\w]+)/i,
    template: 'https://player.bilibili.com/player.html?bvid=@{placeholder}',
  },
]

export type VideoParseResult = { type: 'bilibili'; value: string } | null

export const parseVideoUrl = (bilibiliUrl: string): VideoParseResult => {
  if (bilibiliUrl.trim()) {
    if (bilibiliUrl.startsWith('https://player.bilibili.com/player.html')) {
      return { type: 'bilibili', value: bilibiliUrl }
    }

    for (const bilibiliUrlTemplate of bilibiliUrlTemplateList) {
      const { reg, template } = bilibiliUrlTemplate
      const [_, matchedValue] = bilibiliUrl.match(reg) || []
      if (matchedValue) {
        const url = template.replace('@{placeholder}', matchedValue)
        return { type: 'bilibili', value: url }
      }
    }

    return null
  }

  return null
}

// 外部链接favicon获取
export interface FaviconResult {
  success: boolean
  title?: string
  favicon?: string
  error?: string
}

export const getFaviconAndTitle = async (url: string): Promise<FaviconResult> => {
  if (!url) {
    return { success: false, error: '请先填写地址' }
  }

  try {
    const res = await useMyFetch<{
      favicon: string
      title: string
    }>('/memo/getFaviconAndTitle?url=' + encodeURIComponent(url))
    return { success: true, title: res.title, favicon: res.favicon }
  } catch (error: any) {
    return { success: false, error: error.message || '获取失败' }
  }
}

export const formatViewCount = (count: number) => {
  if (count >= 10000) {
    return (count / 10000).toFixed(1).replace(/\.0$/, '') + 'w'
  }
  if (count >= 1000) {
    return (count / 1000).toFixed(1).replace(/\.0$/, '') + 'k'
  }
  return count.toString()
}

// 朋友圈风格评论区：精选置顶，其余按时间正序；回复以「回复 XXX:」前缀内联展示
export const sortCommentsByFeatured = (comments: CommentVO[]) => {
  return [...comments].sort((a, b) => {
    if (a.featured === b.featured) {
      return new Date(a.createdAt).getTime() - new Date(b.createdAt).getTime()
    }
    return a.featured ? -1 : 1
  })
}

export const getAvatarColor = (username: string) => {
  const colors = ['#EF4444', '#F97316', '#F59E0B', '#84CC16', '#10B981', '#06B6D4', '#3B82F6', '#6366F1', '#8B5CF6', '#EC4899']
  let hash = 0
  for (let i = 0; i < username.length; i++) {
    hash = username.charCodeAt(i) + ((hash << 5) - hash)
  }
  return colors[Math.abs(hash) % colors.length]
}

export const formatLocation = (location: string | undefined) => {
  return (location || '').replaceAll(' ', ' · ')
}

export const parseTags = (tagsStr: string | undefined) => {
  if (!tagsStr) return []
  const len = tagsStr.length
  if (tagsStr[len - 1] === ',') {
    return tagsStr.substring(0, len - 1).split(',')
  }
  return tagsStr.split(',')
}

export const parseExtJSON = <T = Record<string, any>>(ext: string | undefined): T => {
  try {
    return JSON.parse(ext || '{}') as T
  } catch {
    return {} as T
  }
}

export const renderMarkdown = (content: string | undefined) => {
  if (content && content.length > 0) {
    try {
      return md.render(content)
    } catch (e) {
      console.log('内容渲染错误,请重新编辑', e)
      return '内容渲染错误,请重新编辑'
    }
  }
  return ''
}

export const renderMarkdownInline = (content: string | undefined) => {
  if (content) {
    try {
      return md.renderInline(content)
    } catch {
      return content
    }
  }
  return ''
}

export const formatWebsite = (website: string) => {
  if (/^https?:\/\//i.test(website)) return website
  return `http://${website}`
}

export const goBack = (router: ReturnType<typeof useRouter>) => {
  if (window.history.length > 1) {
    router.back()
  } else {
    navigateTo('/')
  }
}

// 导出 composable
export * from './useLike'
