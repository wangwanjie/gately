<template>
  <!-- QUIC 调节参数（frpc 与 frps 共用）：0 为 frp 默认值，输入框后提示默认值 -->
  <el-form-item :label="t('frp.quicKeepalive')" prop="quicKeepalivePeriod">
    <el-input-number v-model="model.quicKeepalivePeriod" :min="0" :max="86400" /><span class="help">{{ t('frp.quicDefaultHint', { n: 10 }) }}</span>
  </el-form-item>
  <el-form-item :label="t('frp.quicMaxIdle')" prop="quicMaxIdleTimeout">
    <el-input-number v-model="model.quicMaxIdleTimeout" :min="0" :max="86400" /><span class="help">{{ t('frp.quicDefaultHint', { n: 30 }) }}</span>
  </el-form-item>
  <el-form-item :label="t('frp.quicMaxStreams')" prop="quicMaxIncomingStreams">
    <el-input-number v-model="model.quicMaxIncomingStreams" :min="0" :max="1000000" /><span class="help">{{ t('frp.quicDefaultHint', { n: 100000 }) }}</span>
    <div v-if="tuningHelp" class="form-help">{{ t('frp.quicTuningHelp') }}</div>
  </el-form-item>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'

// model 为正在编辑的实例（直接修改其 quic 字段）；tuningHelp 为是否显示调节说明（frps 一侧）
defineProps<{ model: { quicKeepalivePeriod: number; quicMaxIdleTimeout: number; quicMaxIncomingStreams: number }; tuningHelp?: boolean }>()
const { t } = useI18n()
</script>
