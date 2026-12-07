/**
 * 截图驱动：等 Vue 挂载完成后，按场景模拟用户点击。
 *
 * 依赖 mock-backend.js 注入的 window.go.main.App。
 * 场景通过 URL 的 ?scene= 传入。
 */
;(function () {
  const scene = new URLSearchParams(location.search).get('scene') || 'direct'

  function byText(selector, text) {
    const nodes = Array.from(document.querySelectorAll(selector))
    return nodes.find((n) => (n.textContent || '').replace(/\s+/g, ' ').includes(text))
  }

  function click(text) {
    const btn = byText('button', text)
    if (!btn) {
      console.warn('[driver] 找不到按钮:', text)
      return false
    }
    btn.click()
    return true
  }

  // 各场景的点击序列（按顺序执行，前一步的异步结果会被下一步读到）
  const plans = {
    direct: [],
    enabled: ['开启系统代理'],
    compare: ['开启系统代理', '测试直连'],
    env: ['开启系统代理', '测试直连', '查看环境变量'],
    bypass: ['展开「不走代理」列表'],
    fail: ['开启系统代理'],
  }

  const plan = plans[scene] || []

  // 截图模式下让页面按内容自然展开（应用实际运行时是固定窗口 + 内部滚动）。
  // 这样能一次截到完整界面，不留底部空白。
  function expandForShot() {
    const css = `
      html, body, #app { height: auto !important; }
      .page { height: auto !important; overflow: visible !important; }
      .content { overflow: visible !important; }
    `
    const el = document.createElement('style')
    el.textContent = css
    document.head.appendChild(el)
  }

  async function run() {
    expandForShot()

    // 等待 Vue 挂载 + onMounted 的异步调用完成
    await new Promise((r) => setTimeout(r, 300))

    for (const text of plan) {
      click(text)
      // 给每次点击留出异步往返时间
      await new Promise((r) => setTimeout(r, 300))
    }

    // 量出内容实际高度，写到属性上，供截图脚本读取后精确设置窗口高度。
    //
    // 注意：不能用 documentElement.scrollHeight —— html 高度为 auto 时它返回的是
    // 视口高度（等于窗口高度），会得到一个与内容无关的常量。这里取 body 的
    // 实际盒模型高度，并同时记录视口高度，让脚本能算出无头 Chrome 的窗口差值。
    const bodyH = Math.ceil(
      Math.max(
        document.body.scrollHeight,
        document.body.offsetHeight,
        document.body.getBoundingClientRect().height
      )
    )
    document.documentElement.setAttribute('data-content-height', String(bodyH))
    document.documentElement.setAttribute('data-viewport-height', String(window.innerHeight))

    // 标记完成，供外部判断
    window.__SHOT_READY__ = true
    document.documentElement.setAttribute('data-shot-ready', '1')
  }

  if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', run)
  } else {
    run()
  }
})()
