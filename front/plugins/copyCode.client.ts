export default defineNuxtPlugin(() => {
  const copyToClipboard = (text: string) => {
    if (navigator.clipboard && navigator.clipboard.writeText) {
      navigator.clipboard.writeText(text)
    } else {
      const textArea = document.createElement('textarea')
      textArea.value = text
      document.body.appendChild(textArea)
      textArea.select()
      try {
        document.execCommand('copy')
      } catch (err) {
        console.error('复制失败:', err)
      }
      document.body.removeChild(textArea)
    }
  }

  const addCopyButtons = () => {
    const list = document.querySelectorAll<HTMLPreElement>('.markdown-content > pre.shiki:not([data-copy-init])')
    list.forEach((pre) => {
      pre.setAttribute('data-copy-init', 'true')
      const code = pre.querySelector('code')
      if (!code) return

      const copyBtn = document.createElement('div')
      copyBtn.innerText = '复制'
      copyBtn.classList.add('copyBtn')
      copyBtn.addEventListener('click', () => {
        copyToClipboard(code.innerText)
        copyBtn.innerText = '已复制!'
        copyBtn.style.color = '#ccc'
        setTimeout(() => {
          copyBtn.innerText = '复制'
          copyBtn.style.color = '#000'
        }, 3000)
      })
      pre.appendChild(copyBtn)
    })
  }

  // 使用 MutationObserver 监听动态添加的代码块
  const observer = new MutationObserver((mutations) => {
    let shouldAdd = false
    for (const mutation of mutations) {
      if (mutation.type === 'childList' && mutation.addedNodes.length > 0) {
        shouldAdd = true
        break
      }
    }
    if (shouldAdd) {
      addCopyButtons()
    }
  })

  addCopyButtons()
  observer.observe(document.body, { childList: true, subtree: true })
})
