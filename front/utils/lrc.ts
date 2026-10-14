// LRC 歌词解析（全站共用：动态卡片 MusicPreview / 音乐模板播放器 page/Music）
export interface LyricLine {
  time: number
  text: string
}

export function parseLRC(lrc: string): LyricLine[] {
  const lines = lrc.split(/\r?\n/)
  const result: LyricLine[] = []

  for (const line of lines) {
    const trimmed = line.trim()
    if (!trimmed) continue

    // 跳过元信息标签行
    if (/^\[(ti|ar|al|by|offset|la|re|ve|tool):/i.test(trimmed)) {
      continue
    }

    const timeTags = trimmed.match(/\[(\d{2}):(\d{2})\.(\d{2,3})\]/g)
    if (!timeTags) continue

    const text = trimmed.replace(/\[\d{2}:\d{2}\.\d{2,3}\]/g, '').trim()

    for (const tag of timeTags) {
      const match = tag.match(/\[(\d{2}):(\d{2})\.(\d{2,3})\]/)
      if (!match) continue

      const minutes = parseInt(match[1], 10)
      const seconds = parseInt(match[2], 10)
      let millis = parseInt(match[3], 10)
      if (match[3].length === 2) {
        millis *= 10
      }

      const time = minutes * 60 + seconds + millis / 1000
      result.push({ time, text })
    }
  }

  return result.sort((a, b) => a.time - b.time)
}
