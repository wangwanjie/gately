// 离线页脚本（见 offline.html）：按界面语言显示文案，定时探测 Gately 是否恢复，恢复后自动刷新回原页面。
// 用外部脚本而非内联脚本，兼容管理界面严格的内容安全策略。
;(function () {
  'use strict'

  var texts = {
    'zh-CN': ['无法连接到 Gately', '请检查网络连接，或确认 Gately 正在运行。恢复连接后页面会自动刷新。', '重试', '正在连接…', '仍无法连接，稍后自动重试'],
    'zh-TW': ['無法連線到 Gately', '請檢查網路連線，或確認 Gately 正在執行。恢復連線後頁面會自動重新整理。', '重試', '正在連線…', '仍無法連線，稍後自動重試'],
    en: ["Can't reach Gately", 'Check your network connection, or whether Gately is running. This page reloads automatically once the connection is back.', 'Retry', 'Connecting…', 'Still unreachable, retrying automatically'],
    ja: ['Gately に接続できません', 'ネットワーク接続、または Gately が実行中かを確認してください。接続が回復するとページは自動的に再読み込みされます。', '再試行', '接続中…', 'まだ接続できません。自動的に再試行します'],
    ko: ['Gately에 연결할 수 없습니다', '네트워크 연결 또는 Gately 실행 여부를 확인하세요. 연결이 복구되면 페이지가 자동으로 새로 고쳐집니다.', '다시 시도', '연결 중…', '아직 연결할 수 없습니다. 자동으로 다시 시도합니다'],
    es: ['No se puede conectar con Gately', 'Comprueba la conexión de red o que Gately esté en ejecución. La página se recargará automáticamente cuando vuelva la conexión.', 'Reintentar', 'Conectando…', 'Sigue sin conexión; se reintentará automáticamente'],
    fr: ['Impossible de joindre Gately', 'Vérifiez la connexion réseau ou que Gately est en cours d’exécution. La page se rechargera automatiquement une fois la connexion rétablie.', 'Réessayer', 'Connexion…', 'Toujours injoignable, nouvelle tentative automatique'],
    de: ['Gately ist nicht erreichbar', 'Prüfe die Netzwerkverbindung oder ob Gately läuft. Die Seite wird automatisch neu geladen, sobald die Verbindung wieder besteht.', 'Erneut versuchen', 'Verbinde…', 'Weiterhin nicht erreichbar, neuer Versuch folgt automatisch'],
    ru: ['Не удаётся подключиться к Gately', 'Проверьте сетевое подключение или запущен ли Gately. Страница перезагрузится автоматически, когда соединение восстановится.', 'Повторить', 'Подключение…', 'Всё ещё недоступно, повторная попытка будет выполнена автоматически'],
    'pt-BR': ['Não foi possível acessar o Gately', 'Verifique a conexão de rede ou se o Gately está em execução. A página será recarregada automaticamente quando a conexão voltar.', 'Tentar novamente', 'Conectando…', 'Ainda inacessível, nova tentativa automática'],
  }

  // 语言：优先管理界面保存的语言（与 src/i18n/localeMeta.ts 的 LOCALE_STORAGE_KEY 一致），否则按浏览器语言
  function pickLang() {
    var saved = ''
    try {
      saved = localStorage.getItem('gately.locale') || ''
    } catch (e) {
      saved = ''
    }
    var cands = [saved].concat(navigator.languages || [navigator.language || ''])
    for (var i = 0; i < cands.length; i++) {
      var c = cands[i]
      if (!c) {
        continue
      }
      if (texts[c]) {
        return c
      }
      var lower = c.toLowerCase()
      if (lower.indexOf('zh') === 0) {
        return /hant|tw|hk|mo/.test(lower) ? 'zh-TW' : 'zh-CN'
      }
      if (lower.indexOf('pt') === 0) {
        return 'pt-BR'
      }
      var base = lower.split('-')[0]
      if (texts[base]) {
        return base
      }
    }
    return 'en'
  }

  var lang = pickLang()
  var t = texts[lang]
  document.documentElement.lang = lang
  document.getElementById('title').textContent = t[0]
  document.getElementById('desc').textContent = t[1]
  var btn = document.getElementById('retry')
  var status = document.getElementById('status')
  btn.textContent = t[2]

  var checking = false
  // probe 直接请求当前地址：普通 fetch 不是页面导航，不会再被 Service Worker 换成离线页；拿到任何 HTTP 响应即说明已连通
  function probe(manual) {
    if (checking) {
      return
    }
    checking = true
    if (manual) {
      btn.disabled = true
      status.textContent = t[3]
    }
    fetch(location.href, { cache: 'no-store', credentials: 'same-origin', redirect: 'manual' })
      .then(function () {
        location.reload()
      })
      .catch(function () {
        checking = false
        btn.disabled = false
        if (manual) {
          status.textContent = t[4]
        }
      })
  }

  btn.addEventListener('click', function () {
    probe(true)
  })
  window.addEventListener('online', function () {
    probe(false)
  })
  // 页面可见时每 5 秒探测一次，Gately 重启完成后自动回到原页面
  setInterval(function () {
    if (document.visibilityState === 'visible') {
      probe(false)
    }
  }, 5000)
})()
