export type ResultVO<T> = {
    code: number
    message?: string
    data: T
}

export type LoginResp = {
    id: number
    token: string
    username: string
}

export type LoginLogVO = {
	id: number
	userId?: number
	username: string
	ip?: string
	userAgent?: string
	status: string
	action?: string
	module?: string
	description?: string
	createdAt: string
	avatarUrl?: string
}

export type CommentVO = {
    id: number
    content: string
    username: string
    website?: string
    replyTo: string
    createdAt: string
    updatedAt: string
    memoId: number
    pageId: number
    author: number
    email?: string
    avatarUrl?: string
    featured?: boolean
}


export type  MemoVO = {
    id: number
    title: string
    content: string
    location: string
    imgs: string
    imgConfigs?: any;
    userId: number
    createdAt: string
    updatedAt: string
    externalFavicon: string
    pinned: string
    ext: string
    externalTitle: string
    externalUrl: string
    showType: number
    user: UserVO,
    comments: Array<CommentVO>
    tags: string
    displayYear?: string | null
    displayDate?: string | null
    viewCount?: number
}

export type UserVO = {
    id: number
    username: string
    nickname: string
    avatarUrl: string
    slogan: string
    location?: string
    coverUrl: string
    email: string
    createdAt: string
}
export type SysConfigVO = {
    version: string,
    commitId: string,
    adminUserName: string,
    title: string,
    favicon: string,
    beiAnNo: string,
    css: string,
    js: string,
    feedMaxItems: number,
    enableAutoLoadNextPage: boolean
    enableNewMemo: boolean
    enableS3: boolean
    enableRegister: boolean
    enableGoogleRecaptcha: boolean,
    googleSiteKey: string,
    enableComment: boolean,
    enableMusicPlayer?: boolean,
    maxCommentLength: number,
    memoMaxLength: number,
    commentOrder: 'desc' | 'asc',
    timeFormat: 'timeAgo' | 'time',
    avatarSource?: string,
    useCircleAvatar?: boolean,
    s3:{
        thumbnailSuffix:string
    }
    enableEmail: boolean
    smtpHost: string
    smtpPort: string
    smtpUsername: string
    smtpPassword: string
}


export type MetingJSDTO = {
    id: string | undefined
    api: string | undefined
    server: "netease" | "tencent" | "kugou" | "xiami" | "baidu" | undefined,
    type: "song" | "playlist" | "album" | "search" | "artist" | undefined
}

export type MetingMusicServer = Exclude<MetingJSDTO['server'], undefined> | 'local'
export type MetingMusicType = Exclude<MetingJSDTO['type'], undefined>


export type ExtDTO = {
    music: MusicDTO,
    video: Video,
}

export type MusicDTO = {
    id?: string,
    server?: MetingMusicServer,
    type?: MetingMusicType,
    api?: string,
    title?: string,
    artist?: string,
    lyrics?: string,
    cover?: string
}

// 音乐模板独立页列表项（GET /api/memo/musicList）
export type MusicItemDTO = {
    memoId: number,
    id: string,
    title?: string,
    artist?: string,
    lyrics?: string,
    cover?: string,
    username?: string,
    nickname?: string,
    createdAt?: string,
    duration?: number   //歌曲时长（秒），前端从音频元数据预取填充
}

export type Video = {
    type: 'bilibili' | 'online'
    value: string
}

export type VideoType = Video["type"]

export type Friend = {
    id: number;
    name: string;
    icon: string;
    url: string;
    desc: string;
}

export type FileItem = {
    url: string
    name: string
    originalName?: string
    isUsed: boolean
    isS3: boolean
    uploader?: string
    refType?: 'memo' | 'page' | 'project' | 'friend'
    refId?: number
    refTitle?: string
    refContent?: string
    refSlug?: string
    refUrl?: string
    createdAt?: string
}

export type CommitVO = {
    hash: string
    shortHash: string
    author: string
    email: string
    date: string
    message: string
}

export type CommitListVO = {
    commits: CommitVO[]
    latestHash: string
    behindCount: number
}

export type PageVO = {
    id: number
    slug: string
    title: string
    content: string
    coverUrl: string
    description: string
    status: number
    sortOrder: number
    enableComment: boolean
    template?: string
    ext?: string
    createdAt: string
    updatedAt: string
}

export type ProjectItem = {
    id: number
    name: string
    url?: string
    coverUrl?: string
    description?: string
    sortOrder?: number
    createdAt?: string
    updatedAt?: string
}
