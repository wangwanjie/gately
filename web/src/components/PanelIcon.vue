<template>
  <!-- 导航面板链接的图标预览，与访客页面的显示规则一致：内置图标（底色方块上的图形）、图片（铺满，设置了颜色时缩小画在底色上）、文字（emoji），或名称首字配底色 -->
  <span class="panel-icon" :class="{ img: isImage, plate: isImage && !!validColor }" :style="{ width: `${size}px`, height: `${size}px`, fontSize: `${Math.round(size * 0.42)}px`, background: isImage ? validColor || undefined : bg }">
    <img v-if="src" :src="src" alt="" referrerpolicy="no-referrer" :class="{ glyph: !!builtin }" />
    <template v-else>{{ text }}</template>
  </span>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { builtinId, iconKind, initial, lightColor, paletteColor, safeIconSrc } from '../panels'
import { usePanelIcons } from '../composables/usePanelIcons'

const props = withDefaults(defineProps<{ icon?: string; name?: string; color?: string; size?: number }>(), { icon: '', name: '', color: '', size: 32 })
const { byId } = usePanelIcons()

const validColor = computed(() => (/^#[0-9a-f]{6}$/i.test(props.color) ? props.color : ''))
const builtin = computed(() => byId.value.get(builtinId(props.icon)) ?? null)
// 底色：自定义颜色优先，内置图标用图标自带的颜色，其余按名称挑选
const bg = computed(() => validColor.value || builtin.value?.color || paletteColor(props.name))
const src = computed(() => {
  if (builtin.value) {
    return lightColor(bg.value) ? builtin.value.srcDark : builtin.value.src
  }
  // 只显示 http(s) 与 data:image 图片，其余写法按文字显示
  return iconKind(props.icon) === 'image' ? safeIconSrc(props.icon) : null
})
// 自定义图片：没有设置颜色时不画底色
const isImage = computed(() => !!src.value && !builtin.value)
const text = computed(() => (iconKind(props.icon) === 'text' ? props.icon.trim() : initial(props.name)))
</script>

<style scoped>
.panel-icon {
  display: inline-grid;
  place-items: center;
  flex: none;
  border-radius: 28%;
  color: #fff;
  font-weight: 650;
  line-height: 1;
  overflow: hidden;
}
.panel-icon img {
  width: 100%;
  height: 100%;
  object-fit: contain;
}
.panel-icon.img img {
  border-radius: inherit;
}
.panel-icon.plate img {
  width: 70%;
  height: 70%;
  border-radius: 0;
}
.panel-icon img.glyph {
  width: 56%;
  height: 56%;
}
</style>
