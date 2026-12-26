<template>
  <el-dialog v-model="visible" :title="form.key ? t('uptime.editWindow') : t('uptime.addWindow')" width="560px" :fullscreen="isMobile">
    <el-form ref="formRef" :model="form" :rules="rules" label-width="120px" :label-position="labelPosition" @submit.prevent>
      <el-form-item :label="t('common.name')" prop="name"><el-input v-model="form.name" maxlength="64" /></el-form-item>
      <el-form-item :label="t('uptime.windowScope')">
        <el-select v-model="form.monitors" multiple filterable clearable collapse-tags collapse-tags-tooltip style="width: 100%" :placeholder="t('uptime.windowAll')">
          <el-option v-for="m in monitors" :key="m.key" :label="m.name" :value="m.key" />
        </el-select>
        <div class="form-help">{{ t('uptime.windowScopeHelp') }}</div>
      </el-form-item>
      <ScheduleFields :form="form" :zone-label="zoneLabel" />
      <el-form-item :label="t('common.remark')"><el-input v-model="form.remark" maxlength="200" /></el-form-item>
      <el-form-item :label="t('common.enable')"><el-switch v-model="form.enable" /></el-form-item>
    </el-form>
    <div class="form-help">{{ t('uptime.windowBehavior') }}</div>
    <template #footer>
      <el-button @click="visible = false">{{ t('common.cancel') }}</el-button>
      <el-button type="primary" :loading="saving" @click="save">{{ t('common.save') }}</el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { ElMessage, type FormInstance, type FormRules } from 'element-plus'
import { useI18n } from 'vue-i18n'
import { api } from '../api'
import { useFormLayout } from '../composables/useIsMobile'
import { validateForm } from '../composables/useFormValidate'
import { useSchedule } from '../composables/useSchedule'
import { cleanSchedule } from '../maintSchedule'
import ScheduleFields from './ScheduleFields.vue'
import { defaultWindow, windowError, type MaintWindow, type MonitorView } from '../uptime'

const props = defineProps<{ window: MaintWindow; monitors: MonitorView[]; zoneLabel: string }>()
const emit = defineEmits<{ saved: [] }>()
const visible = defineModel<boolean>({ default: false })
const { t } = useI18n()
const { scheduleRules } = useSchedule()
const { isMobile, labelPosition } = useFormLayout()
const formRef = ref<FormInstance>()
const form = ref<MaintWindow>(defaultWindow())
const saving = ref(false)

watch(visible, (v) => {
  if (v) {
    form.value = { ...defaultWindow(), ...props.window, monitors: [...(props.window.monitors ?? [])], days: [...(props.window.days ?? [])] }
  }
})

const rules = computed<FormRules>(() => ({
  name: [
    {
      validator: (_r: unknown, _v: unknown, cb: (e?: Error) => void) => cb(windowError(form.value) === 'name' ? new Error(t('uptime.errName')) : undefined),
      trigger: 'change',
    },
  ],
  ...scheduleRules(() => form.value),
}))

async function save() {
  if (!(await validateForm(formRef.value))) {
    return
  }
  saving.value = true
  try {
    const { key, ...body } = form.value
    const out = cleanSchedule({ ...body, name: body.name.trim() })
    if (key) {
      await api.put(`/api/uptime/windows/${key}`, out)
    } else {
      await api.post('/api/uptime/windows', out)
    }
    visible.value = false
    emit('saved')
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    saving.value = false
  }
}
</script>
