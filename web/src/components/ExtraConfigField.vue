<template>
  <!-- 托管程序的附加配置 / 附加参数：表单只提供常用项，其余参数按程序自己的格式粘贴。
       空白时收起，有内容（打开已有条目或刚粘贴）时自动展开，避免以为没有设置 -->
  <div class="extra-config">
    <AdvancedToggle v-model="open" :label="toggleLabel" />
    <!-- 标题已说明是附加配置，标签只标出格式 -->
    <el-form-item v-show="open" :label="format === 'args' ? t('components.extraConfig.labelArgs') : format.toUpperCase()">
      <el-input
        v-model="value"
        type="textarea"
        :autosize="{ minRows: format === 'args' ? 2 : 4, maxRows: 16 }"
        :placeholder="placeholder"
        class="mono extra-input"
        :class="{ 'no-wrap': format !== 'args' }"
        spellcheck="false"
        autocapitalize="off"
        autocomplete="off"
        :aria-label="toggleLabel"
      />
      <div class="form-help">
        {{ helpText }}
        <a v-if="docsLink" :href="docsLink" target="_blank" rel="noopener noreferrer" class="docs-link">{{ t('components.extraConfig.docs') }}<ExternalLink :size="12" aria-hidden="true" /></a>
      </div>
    </el-form-item>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { ExternalLink } from 'lucide-vue-next'
import AdvancedToggle from './AdvancedToggle.vue'

const props = defineProps<{
  // toml / yaml 为配置文件片段，args 为命令行参数
  format: 'toml' | 'yaml' | 'args'
  // 程序名，用于标题与说明，例如 frpc、ntfy
  program: string
  placeholder?: string
  // 官方参数文档；docsZh 为中文界面优先使用的中文文档
  docs?: string
  docsZh?: string
}>()
const value = defineModel<string>({ required: true })
const { t, locale } = useI18n()

const open = ref(!!value.value?.trim())
// 切换到另一个条目或粘贴了内容时，有内容就展开；清空时保持当前状态，免得输入框突然消失
watch(value, (v) => {
  if (v?.trim()) {
    open.value = true
  }
})

const toggleLabel = computed(() =>
  props.format === 'args'
    ? t('components.extraConfig.toggleArgs', { program: props.program })
    : t('components.extraConfig.toggleConfig', { program: props.program }),
)
const helpText = computed(() => {
  if (props.format === 'toml') {
    return t('components.extraConfig.helpToml', { program: props.program })
  }
  if (props.format === 'yaml') {
    return t('components.extraConfig.helpYaml', { program: props.program })
  }
  return t('components.extraConfig.helpArgs', { program: props.program })
})
const docsLink = computed(() => (String(locale.value).startsWith('zh') && props.docsZh) || props.docs || '')
</script>

<style scoped>
.extra-input :deep(textarea) {
  font-size: 12.5px;
  line-height: 1.55;
}
/* 配置文件按行生效，折行会让一行看起来像两行，改为横向滚动 */
.extra-input.no-wrap :deep(textarea) {
  white-space: pre;
  overflow-x: auto;
}
.docs-link {
  display: inline-flex;
  align-items: center;
  gap: 2px;
  margin-left: 4px;
  color: var(--el-color-primary);
  text-decoration: none;
  white-space: nowrap;
}
.docs-link:hover {
  text-decoration: underline;
}
</style>
