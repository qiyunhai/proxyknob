/**
 * 截图用的模拟后端。
 *
 * 作用：在无头 Chrome 里加载真实的前端构建产物时，Wails 的 window.go.main.App 并不存在。
 * 这里注入一份与真实 Go 结构体字段一致的数据，让界面按真实逻辑渲染出来。
 *
 * 数据来源：均为本机实测（代理节点 192.168.1.33:7897）。
 * 通过 URL 的 ?scene= 参数切换场景。
 */
;(function () {
  const params = new URLSearchParams(location.search)
  const scene = params.get('scene') || 'direct'

  const BYPASS = [
    'localhost', '127.0.0.1', '::1',
    '*.local',
    '192.168.*', '10.*',
    '172.16.*', '172.17.*', '172.18.*', '172.19.*', '172.20.*', '172.21.*',
    '172.22.*', '172.23.*', '172.24.*', '172.25.*', '172.26.*', '172.27.*',
    '172.28.*', '172.29.*', '172.30.*', '172.31.*',
    '169.254.*',
  ]

  const ENV_SCRIPT = [
    '# ProxyKnob 生成的终端环境变量',
    '# 用法：source 这个文件，或把内容追加到 ~/.bashrc / ~/.zshrc',
    '# 恢复直连：unset http_proxy https_proxy all_proxy no_proxy HTTP_PROXY HTTPS_PROXY ALL_PROXY NO_PROXY',
    'export http_proxy="http://192.168.1.33:7897"',
    'export https_proxy="http://192.168.1.33:7897"',
    'export HTTP_PROXY="http://192.168.1.33:7897"',
    'export HTTPS_PROXY="http://192.168.1.33:7897"',
    'export all_proxy="socks5://192.168.1.33:7897"',
    'export ALL_PROXY="socks5://192.168.1.33:7897"',
    'export no_proxy="localhost,127.0.0.1,::1,*.local,192.168.*,10.*,172.16.*,…,169.254.*"',
    'export NO_PROXY="localhost,127.0.0.1,::1,*.local,192.168.*,10.*,172.16.*,…,169.254.*"',
  ].join('\n')

  const INFO = {
    os: 'linux',
    arch: 'amd64',
    backend: 'Linux gsettings（GNOME / 兼容 gsettings 的桌面）',
    envScript: '/home/user/.config/proxyknob/proxy-env.sh',
    configPath: '/home/user/.config/proxyknob/settings.json',
  }

  const SETTINGS = {
    host: '192.168.1.33',
    port: 7897,
    protocol: 'mixed',
    bypass: BYPASS,
    autoTest: true,
  }

  const stateDirect = {
    backend: INFO.backend,
    enabled: false,
    host: '', port: 0, protocol: '',
    server: '',
    bypass: [],
    pac: '',
    managed: false,
    raw: 'mode=none',
  }

  const stateProxy = {
    backend: INFO.backend,
    enabled: true,
    host: '192.168.1.33', port: 7897, protocol: 'mixed',
    server: '192.168.1.33:7897',
    bypass: BYPASS,
    pac: '',
    managed: true,
    raw: 'mode=manual',
  }

  const testDirect = {
    target: '直连',
    reachable: true,
    latencyMs: 206,
    exitIP: '183.241.246.125',
    location: 'CN Beijing Beijing',
    stage: 'ok',
    error: '',
  }

  const testProxy = {
    target: '代理 192.168.1.33:7897',
    reachable: true,
    latencyMs: 862,
    exitIP: '45.196.237.36',
    location: 'HK Hong Kong Hong Kong',
    stage: 'ok',
    error: '',
  }

  const testProxyFail = {
    target: '代理 192.168.1.33:7897',
    reachable: false,
    latencyMs: 0,
    exitIP: '',
    location: '',
    stage: 'tcp',
    error: 'dial tcp 192.168.1.33:7897: connect: connection refused',
  }

  // 各场景下 GetStatus / 初始动作的返回
  const scenes = {
    // 直连状态（应用刚打开）
    direct: { state: stateDirect },
    // 开启代理 + 自动测试
    enabled: { state: stateProxy, banner: 'success', test: testProxy },
    // 开启代理 + 手动对比直连
    compare: { state: stateProxy, banner: 'success', test: testProxy, direct: testDirect },
    // 展开终端环境变量
    env: { state: stateProxy, banner: 'success', test: testProxy, direct: testDirect, env: true },
    // 代理不可达
    fail: { state: stateDirect, banner: 'error', test: testProxyFail },
  }

  const sc = scenes[scene] || scenes.direct

  // 记录已发生的调用，用于按场景回放「点击」结果
  let enabled = sc.state.enabled

  const App = {
    GetInfo: () => Promise.resolve(INFO),
    GetSettings: () => Promise.resolve(SETTINGS),
    SaveSettings: () => Promise.resolve(null),
    GetStatus: () => Promise.resolve(sc.state),

    EnableProxy: () =>
      Promise.resolve({
        ok: sc.banner !== 'error',
        message:
          sc.banner === 'error'
            ? '已写入系统代理，但连通性测试未通过：代理端口不可达'
            : '系统代理已开启，指向 192.168.1.33:7897',
        state: sc.state,
        test: sc.test,
      }),

    DisableProxy: () =>
      Promise.resolve({
        ok: true,
        message: '已切换回直连，系统代理已关闭',
        state: stateDirect,
      }),

    TestProxy: () => Promise.resolve(sc.test || testProxy),
    TestDirect: () => Promise.resolve(sc.direct || testDirect),
    GetEnvScript: () => Promise.resolve(ENV_SCRIPT),
  }

  window.go = { main: { App } }
  window.__SCENE__ = { scene, sc, stateProxy, stateDirect, testProxy, testDirect, testProxyFail }
})()
