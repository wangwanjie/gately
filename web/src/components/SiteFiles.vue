<template>
  <div class="site-files">
    <!-- robots.txt：由 Gately 直接响应，不经过后端；断开连接的站点不显示 -->
    <el-form-item :label="t('siteFiles.robots')" data-test="site-robots">
      <el-radio-group v-model="site.robots" class="robots-mode">
        <el-radio-button value="">{{ t('siteFiles.robotsOff') }}</el-radio-button>
        <el-radio-button value="disallow">{{ t('siteFiles.robotsDisallow') }}</el-radio-button>
        <el-radio-button value="custom">{{ t('siteFiles.robotsCustom') }}</el-radio-button>
      </el-radio-group>
      <template v-if="site.robots === 'custom'">
        <el-input
          v-model="site.robotsText"
          type="textarea"
          :rows="6"
          class="mono robots-text"
          :placeholder="t('siteFiles.robotsPlaceholder')"
          data-test="site-robots-text"
        />
        <!-- 后端按 UTF-8 字节限制 16 KB（中文每字 3 字节），按字符计数的 maxlength 会放行超限内容，这里显示字节用量 -->
        <div class="robots-bytes" :class="{ over: robotsBytes > MAX_ROBOTS_BYTES }" data-test="site-robots-bytes">
          {{ formatBytes(robotsBytes) }} / {{ formatBytes(MAX_ROBOTS_BYTES) }}
        </div>
      </template>
      <div v-if="site.robots === 'disallow'" class="mono robots-preview" data-test="site-robots-preview">User-agent: *<br />Disallow: /</div>
      <div class="form-help">{{ t('siteFiles.robotsHelp') }}</div>
    </el-form-item>

    <!-- favicon.ico：用于站点自身不能修改图标的场景 -->
    <el-form-item :label="t('siteFiles.favicon')" data-test="site-favicon">
      <div class="favicon-row">
        <div class="favicon-thumb" :class="{ empty: !site.favicon }">
          <img v-if="site.favicon" :src="site.favicon" alt="" referrerpolicy="no-referrer" data-test="site-favicon-img" />
          <span v-else>—</span>
        </div>
        <el-button :icon="Upload" data-test="site-favicon-upload" @click="fileInput?.click()">{{ t('siteFiles.upload') }}</el-button>
        <el-button v-if="site.favicon" text type="danger" data-test="site-favicon-clear" @click="site.favicon = ''">{{ t('siteFiles.clear') }}</el-button>
        <input ref="fileInput" type="file" accept="image/png,image/jpeg,image/gif,image/webp,image/svg+xml,image/x-icon,image/vnd.microsoft.icon,.ico" hidden data-test="site-favicon-file" @change="onFile" />
      </div>
      <div class="form-help">{{ t('siteFiles.faviconHelp') }}</div>
    </el-form-item>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { Upload } from 'lucide-vue-next'
import { useI18n } from 'vue-i18n'
import { formatBytes } from '../api'

const { t } = useI18n()
const site = defineModel<{ robots: string; robotsText: string; favicon: string }>('site', { required: true })
const fileInput = ref<HTMLInputElement>()

// robots.txt 自定义内容的上限（UTF-8 字节，与后端一致）
const MAX_ROBOTS_BYTES = 16 * 1024
const robotsBytes = computed(() => new TextEncoder().encode(site.value.robotsText || '').length)

// 后端对解码后的图标限制为 64 KB；位图缩小到最长边 128 像素以内再保存，ICO 与 SVG 原样保存
const MAX_BYTES = 64 * 1024
const MAX_EDGE = 128

function readAsDataURL(f: Blob): Promise<string> {
  return new Promise((resolve, reject) => {
    const r = new FileReader()
    r.onload = () => resolve(String(r.result))
    r.onerror = () => reject(r.error)
    r.readAsDataURL(f)
  })
}

// decodedSize 为 data: 地址解码后的字节数
function decodedSize(uri: string): number {
  const payload = uri.slice(uri.indexOf(',') + 1)
  const pad = payload.endsWith('==') ? 2 : payload.endsWith('=') ? 1 : 0
  return Math.floor((payload.length * 3) / 4) - pad
}

async function shrink(f: File): Promise<string> {
  const url = URL.createObjectURL(f)
  try {
    const img = await new Promise<HTMLImageElement>((resolve, reject) => {
      const el = new Image()
      el.onload = () => resolve(el)
      el.onerror = () => reject(new Error('decode'))
      el.src = url
    })
    const scale = Math.min(1, MAX_EDGE / Math.max(img.naturalWidth, img.naturalHeight, 1))
    const canvas = document.createElement('canvas')
    canvas.width = Math.max(1, Math.round(img.naturalWidth * scale))
    canvas.height = Math.max(1, Math.round(img.naturalHeight * scale))
    const ctx = canvas.getContext('2d')
    if (!ctx) {
      return ''
    }
    ctx.drawImage(img, 0, 0, canvas.width, canvas.height)
    return canvas.toDataURL('image/png')
  } finally {
    URL.revokeObjectURL(url)
  }
}

async function onFile(e: Event) {
  const input = e.target as HTMLInputElement
  const f = input.files?.[0]
  input.value = ''
  if (!f) {
    return
  }
  try {
    const raw = f.type === 'image/svg+xml' || /\.(ico|svg)$/i.test(f.name) || f.type.includes('icon')
    const data = raw ? await readAsDataURL(f) : await shrink(f)
    if (!data || decodedSize(data) > MAX_BYTES) {
      ElMessage.error(t('siteFiles.tooLarge', { size: formatBytes(MAX_BYTES) }))
      return
    }
    site.value.favicon = data
  } catch {
    ElMessage.error(t('siteFiles.decodeFailed'))
  }
}
</script>

<style scoped>
.robots-bytes {
  width: 100%;
  text-align: right;
  font-size: var(--g-fs-sm);
  color: var(--el-text-color-secondary);
  margin-top: var(--g-space-0);
}
.robots-bytes.over {
  color: var(--el-color-danger);
}
.robots-mode {
  margin-bottom: var(--g-space-3);
}
.robots-text {
  width: 100%;
  font-size: var(--g-fs-md);
}
.robots-preview {
  width: 100%;
  padding: var(--g-space-2) var(--g-space-4);
  border-radius: var(--g-radius-sm);
  background: var(--el-fill-color-light);
  font-size: var(--g-fs-md);
  line-height: 1.6;
}
.favicon-row {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: var(--g-space-3);
  width: 100%;
}
.favicon-thumb {
  width: 36px;
  height: 36px;
  flex: none;
  border-radius: var(--g-radius-sm);
  border: 1px solid var(--el-border-color);
  display: grid;
  place-items: center;
  overflow: hidden;
  color: var(--el-text-color-placeholder);
  background: repeating-conic-gradient(var(--el-fill-color) 0 25%, transparent 0 50%) 0 0 / 10px 10px;
}
.favicon-thumb img {
  width: 100%;
  height: 100%;
  object-fit: contain;
}
.favicon-thumb.empty {
  background: none;
}
</style>
