<template>
  <!-- 导航面板的桌面图标（iOS 主屏幕 / 安卓桌面）：上传任意图片，转成不透明的方形 PNG 保存；可选择完整显示或铺满裁切与底色 -->
  <div class="home-input" data-test="home-icon">
    <div class="home-tile" :class="{ custom: !!model }" data-test="home-preview">
      <img :src="shown" alt="" />
    </div>
    <div class="home-main">
      <div class="home-btns">
        <el-button :icon="Upload" data-test="home-upload" @click="file?.click()">{{ t('panels.iconUpload') }}</el-button>
        <el-button v-if="model" :icon="RotateCcw" data-test="home-reset" @click="reset">{{ t('panels.homeIconReset') }}</el-button>
      </div>
      <!-- 选过图片后可以调整排版：选项变化时用保存在内存中的原图重新生成 -->
      <div v-if="source" class="home-opts" data-test="home-opts">
        <el-radio-group v-model="fit" size="small" @change="regenerate">
          <el-radio-button value="contain">{{ t('panels.homeIconContain') }}</el-radio-button>
          <el-radio-button value="cover">{{ t('panels.homeIconCover') }}</el-radio-button>
        </el-radio-group>
        <span class="home-bg">
          {{ t('panels.homeIconBg') }}
          <el-color-picker v-model="bg" size="small" :predefine="PRESETS" @change="regenerate" />
        </span>
      </div>
    </div>
    <input ref="file" type="file" accept="image/png,image/jpeg,image/gif,image/webp,image/svg+xml,image/x-icon,.ico" hidden @change="onFile" />
  </div>
  <div v-if="model" class="form-help">{{ t('panels.homeIconCustom', { size: formatBytes(model.length) }) }}</div>
  <div v-else-if="rasterFallback" class="form-help">{{ t('panels.homeIconFromPage') }}</div>
  <div v-else class="form-help">{{ t('panels.homeIconHelp') }}</div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { useI18n } from 'vue-i18n'
import { RotateCcw, Upload } from 'lucide-vue-next'
import defaultIcon from '../assets/panel-home-default.png'
import { formatBytes } from '../api'
import { MAX_HOME_ICON_LEN } from '../panels'

// fallbacks 为面板的页面图标与标签页图标（与后端的取用顺序一致）：其中第一个内联位图会在没有桌面图标时被使用
const props = defineProps<{ fallbacks?: string[] }>()
const model = defineModel<string>({ default: '' })
const { t } = useI18n()
const file = ref<HTMLInputElement>()

// 底色用于“完整显示”时的四周留白；透明区域在 iOS 桌面上会变黑，所以始终铺底色
const PRESETS = ['#ffffff', '#000000', '#0e7c66', '#2563eb', '#f59e0b', '#ef4444']
const bg = ref('#ffffff')
const fit = ref<'contain' | 'cover'>('contain')
// source 为本次选择的原图（只在内存中，用于调整选项后重新生成）
const source = ref('')

const rasterFallback = computed(() => (props.fallbacks ?? []).find((v) => /^data:image\/(png|jpeg|gif);base64,/.test(v)) ?? '')
const shown = computed(() => model.value || rasterFallback.value || defaultIcon)

function readAsDataURL(f: Blob): Promise<string> {
  return new Promise((resolve, reject) => {
    const r = new FileReader()
    r.onload = () => resolve(String(r.result))
    r.onerror = () => reject(r.error)
    r.readAsDataURL(f)
  })
}

function loadImage(src: string): Promise<HTMLImageElement> {
  return new Promise((resolve, reject) => {
    const el = new Image()
    el.onload = () => resolve(el)
    el.onerror = () => reject(new Error('decode'))
    el.src = src
  })
}

// render 把原图画成 size×size 的不透明 PNG：contain 保留全部内容并留 8% 边距，cover 铺满并居中裁切
async function render(src: string, size: number): Promise<string> {
  const img = await loadImage(src)
  // 没有固有尺寸的 SVG 按画布大小绘制
  const iw = img.naturalWidth || size
  const ih = img.naturalHeight || size
  const canvas = document.createElement('canvas')
  canvas.width = size
  canvas.height = size
  const ctx = canvas.getContext('2d')
  if (!ctx) {
    throw new Error('canvas')
  }
  ctx.fillStyle = bg.value || '#ffffff'
  ctx.fillRect(0, 0, size, size)
  ctx.imageSmoothingQuality = 'high'
  const box = fit.value === 'contain' ? size * 0.84 : size
  const scale = fit.value === 'contain' ? Math.min(box / iw, box / ih) : Math.max(box / iw, box / ih)
  const w = iw * scale
  const h = ih * scale
  ctx.drawImage(img, (size - w) / 2, (size - h) / 2, w, h)
  return canvas.toDataURL('image/png')
}

// generate 生成 512 像素的图标，超过上限时降到 256 像素（iOS 与安卓桌面图标最大约 192 像素，仍然清晰）
async function generate(src: string): Promise<string> {
  for (const size of [512, 256]) {
    const out = await render(src, size)
    if (out.length <= MAX_HOME_ICON_LEN) {
      return out
    }
  }
  return ''
}

async function apply(src: string) {
  try {
    const out = await generate(src)
    if (!out) {
      ElMessage.error(t('panels.homeIconTooLarge'))
      return
    }
    model.value = out
  } catch {
    ElMessage.error(t('panels.homeIconDecodeFailed'))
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
    source.value = await readAsDataURL(f)
  } catch {
    ElMessage.error(t('panels.homeIconDecodeFailed'))
    return
  }
  await apply(source.value)
}

async function regenerate() {
  if (source.value) {
    await apply(source.value)
  }
}

function reset() {
  model.value = ''
  source.value = ''
}
</script>

<style scoped>
.home-input {
  display: flex;
  align-items: center;
  gap: var(--g-space-5);
  flex-wrap: wrap;
}
.home-tile {
  width: 64px;
  height: 64px;
  border-radius: var(--g-radius);
  overflow: hidden;
  flex: none;
  border: 1px solid var(--el-border-color);
  background: var(--el-fill-color-light);
}
.home-tile img {
  display: block;
  width: 100%;
  height: 100%;
  object-fit: cover;
}
.home-main {
  display: flex;
  flex-direction: column;
  gap: var(--g-space-3);
}
.home-btns,
.home-opts {
  display: flex;
  align-items: center;
  gap: var(--g-space-4);
  flex-wrap: wrap;
}
.home-bg {
  display: inline-flex;
  align-items: center;
  gap: var(--g-space-2);
  font-size: var(--g-fs-sm);
  color: var(--el-text-color-secondary);
}
</style>
