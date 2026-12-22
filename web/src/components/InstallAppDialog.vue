<template>
  <!-- 「安装为应用」的引导：浏览器不能直接弹出安装确认时，按平台说明从哪里安装 -->
  <el-dialog :model-value="modelValue" :title="t('pwa.title')" width="min(440px, calc(100vw - 32px))" append-to-body data-test="install-app-dialog" @update:model-value="emit('update:modelValue', $event)">
    <div class="head">
      <AppLogo :size="44" />
      <p class="intro">{{ t('pwa.intro') }}</p>
    </div>
    <div class="guide" :data-guide="guide">
      <template v-if="guide === 'ios'">
        <ol class="steps">
          <li>
            <i18n-t keypath="pwa.ios.step1" tag="span" scope="global">
              <template #icon><Share :size="15" class="inline-icon" aria-hidden="true" /></template>
            </i18n-t>
          </li>
          <li>{{ t('pwa.ios.step2') }}</li>
          <li>{{ t('pwa.ios.step3') }}</li>
        </ol>
      </template>
      <template v-else-if="guide === 'macSafari'">
        <p>{{ t('pwa.macSafari') }}</p>
      </template>
      <template v-else-if="guide === 'insecure'">
        <p class="warn">{{ t('pwa.insecure') }}</p>
      </template>
      <template v-else-if="guide === 'unsupported'">
        <p>{{ t('pwa.unsupported') }}</p>
      </template>
      <template v-else>
        <p>{{ t('pwa.browserMenu') }}</p>
      </template>
    </div>
    <template #footer>
      <el-button type="primary" @click="emit('update:modelValue', false)">{{ t('pwa.ok') }}</el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { Share } from 'lucide-vue-next'
import AppLogo from './AppLogo.vue'
import type { InstallGuide } from '../pwa'

defineProps<{ modelValue: boolean; guide: InstallGuide }>()
const emit = defineEmits<{ 'update:modelValue': [value: boolean] }>()
const { t } = useI18n()
</script>

<style scoped>
.head {
  display: flex;
  align-items: center;
  gap: 14px;
  margin-bottom: 14px;
}
.intro {
  margin: 0;
  line-height: 1.6;
}
.guide p {
  margin: 0;
  line-height: 1.7;
}
.steps {
  margin: 0;
  padding-left: var(--g-space-7);
  line-height: 1.9;
}
.inline-icon {
  vertical-align: -2px;
  margin: 0 var(--g-space-0);
}
.warn {
  color: var(--el-color-warning);
}
</style>
