// 独立页面模板注册表（单一数据源）
// 新增模板：在此数组加一项，并在 components/PageView.vue 按 key 增加对应渲染分支
export interface PageTemplate {
  key: string
  label: string
  description: string
  icon: string
}

export const pageTemplates: PageTemplate[] = [
  {
    key: 'default',
    label: '默认页面',
    description: '支持 Markdown 与评论区',
    icon: 'i-carbon-document',
  },
  {
    key: 'guestbook',
    label: '留言板',
    description: '个性化留言墙，适合互动交流',
    icon: 'i-carbon-chat',
  },
  {
    key: 'music',
    label: '音乐播放器',
    description: '聚合动态中的本地音乐，像播放器一样聆听',
    icon: 'i-carbon-music',
  },
]

export const getPageTemplate = (key?: string): PageTemplate => {
  return pageTemplates.find(t => t.key === key) || pageTemplates[0]
}
