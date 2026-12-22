<template>
  <!-- DDNS 全局设置：模块开关与「删除时同时删除服务商解析」的默认值；编辑副本保存成功后才通知页面写回 -->
  <el-dialog v-model="visible" :title="t('ddns.settingsTitle')" width="560px" :fullscreen="isMobile" :before-close="guard.beforeClose">
    <el-form :model="form" label-width="180px" :label-position="labelPosition" @submit.prevent>
      <el-form-item :label="t('ddns.enableModule')">
        <el-switch v-model="form.enable" />
        <div class="form-help">{{ t('ddns.moduleOffDesc') }}</div>
      </el-form-item>
      <el-form-item :label="t('ddns.deleteRemoteDefault')">
        <el-switch v-model="form.deleteRemote" />
        <div class="form-help">{{ t('ddns.deleteRemoteDefaultHelp') }}</div>
      </el-form-item>
    </el-form>
    <template #footer>
      <EditFooter :saving="saving" @cancel="guard.close()" @save="submit" />
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { ElMessage } from 'element-plus'
import { api } from '../../api'
import EditFooter from '../EditFooter.vue'
import { useEditGuard } from '../../composables/useEditGuard'
import { useFormLayout } from '../../composables/useIsMobile'
import { isReadonly } from '../../nav'

export interface DDNSSettings {
  enable: boolean
  deleteRemote: boolean
}

// settings 为当前生效的全局设置；打开对话框时复制为编辑副本
const props = defineProps<{ settings: DDNSSettings }>()
const visible = defineModel<boolean>({ required: true })
// saved 在保存成功后带上新设置，由页面写回并刷新列表
const emit = defineEmits<{ saved: [settings: DDNSSettings] }>()
const { t } = useI18n()
const { isMobile, labelPosition } = useFormLayout()
const form = reactive<DDNSSettings>({ enable: true, deleteRemote: false })
const saving = ref(false)
const guard = useEditGuard({ visible, value: () => form, disabled: () => isReadonly.value })

// 每次打开时从当前设置复制，未保存的修改不会残留到下一次
watch(visible, (v) => {
  if (v) {
    Object.assign(form, props.settings)
  }
}, { flush: 'sync' })

async function submit() {
  saving.value = true
  try {
    await api.put('/api/ddns/settings', form)
    visible.value = false
    ElMessage.success(t('ddns.settingsSaved'))
    emit('saved', { ...form })
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    saving.value = false
  }
}
</script>
