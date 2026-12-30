<template>
  <!-- 分路径规则由 Gately 直接输出内容时的设置（#237），字段含义与同名的站点类型一致 -->
  <div class="loc-content" data-test="loc-content">
    <template v-if="loc.action === 'panel'">
      <label class="loc-field">
        <span class="loc-label">{{ t('web.panel') }}</span>
        <el-select v-model="loc.panel" :placeholder="t('web.panelPlaceholder')" class="loc-input" data-test="loc-panel">
          <el-option v-for="p in panels" :key="p.key" :label="p.enable ? p.name : `${p.name} (${t('common.disabled')})`" :value="p.key ?? ''" />
        </el-select>
      </label>
      <div v-if="!panels.length" class="form-help warn">{{ t('web.panelNone') }}</div>
    </template>
    <template v-else-if="loc.action === 'redirect'">
      <label class="loc-field">
        <span class="loc-label">{{ t('web.redirectTo') }}</span>
        <el-input v-model="loc.redirectTo" class="mono loc-input" placeholder="https://example.com" data-test="loc-redirect" />
      </label>
      <div class="loc-field">
        <span class="loc-label">{{ t('web.statusCode') }}</span>
        <el-select v-model="loc.redirectCode" class="loc-code">
          <el-option v-for="c in [301, 302, 307, 308]" :key="c" :label="c" :value="c" />
        </el-select>
        <el-checkbox v-model="loc.keepPath">{{ t('web.keepPath') }}</el-checkbox>
        <!-- 保留路径时可先去掉本条规则的前缀：/blog/post 跳到 https://blog.example.com/post -->
        <el-checkbox v-if="loc.keepPath" v-model="loc.stripPrefix">{{ t('web.locationStripKeep') }}</el-checkbox>
      </div>
      <div class="form-help">{{ t('web.redirectHostHelp') }}</div>
    </template>
    <template v-else-if="loc.action === 'static'">
      <div class="loc-field">
        <span class="loc-label">{{ t('web.root') }}</span>
        <div class="loc-input">
          <el-input v-model="loc.root" class="mono" placeholder="/data/www" data-test="loc-root" />
          <ConfigDirHint :paths="[loc.root ?? '']" />
        </div>
      </div>
      <div class="loc-field">
        <el-checkbox v-model="loc.listDir">{{ t('web.listDir') }}</el-checkbox>
        <el-checkbox v-model="loc.cleanUrls">{{ t('web.cleanUrls') }}</el-checkbox>
        <el-checkbox v-model="loc.spaFallback">{{ t('web.spaFallback') }}</el-checkbox>
      </div>
      <label class="loc-field">
        <span class="loc-label">{{ t('web.notFoundPage') }}</span>
        <el-input v-model="loc.notFoundPage" class="loc-short" placeholder="404.html" />
      </label>
      <div class="form-help">{{ t('web.locationStaticHelp') }}</div>
    </template>
    <template v-else-if="loc.action === 'text'">
      <label class="loc-field">
        <span class="loc-label">{{ t('web.statusCode') }}</span>
        <el-input-number v-model="loc.statusCode" :min="100" :max="599" />
      </label>
      <div class="loc-field">
        <span class="loc-label">Content-Type</span>
        <ContentTypeInput v-model="loc.contentType" class="loc-input" />
      </div>
      <el-input v-model="loc.text" type="textarea" :rows="3" :placeholder="t('web.content')" :aria-label="t('web.content')" data-test="loc-text" />
      <div class="form-help">{{ t('web.textVarsHelp') }}</div>
    </template>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import type { Location } from '../webSite'
import ConfigDirHint from './ConfigDirHint.vue'
import ContentTypeInput from './ContentTypeInput.vue'

// loc 为正在编辑的分路径规则，直接改写其字段（与站点表单的其余部分一致）
const loc = defineModel<Location>('loc', { required: true })
defineProps<{
  // panels 为导航面板库
  panels: { key?: string; name: string; enable: boolean }[]
}>()

const { t } = useI18n()
</script>

<style scoped>
.loc-content {
  display: flex;
  flex-direction: column;
  gap: var(--g-space-3);
}
.loc-field {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--g-space-2) var(--g-space-4);
}
.loc-label {
  font-size: var(--g-fs-md);
  color: var(--el-text-color-regular);
}
.loc-input {
  flex: 1;
  min-width: 200px;
}
.loc-short {
  width: 200px;
}
.loc-code {
  width: 90px;
}
.loc-field .el-checkbox {
  margin-right: 0;
}
</style>
