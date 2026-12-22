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
      <el-form-item :label="t('uptime.windowKind')">
        <el-radio-group v-model="form.kind">
          <el-radio-button value="once">{{ t('uptime.kindOnce') }}</el-radio-button>
          <el-radio-button value="daily">{{ t('uptime.kindDaily') }}</el-radio-button>
          <el-radio-button value="weekly">{{ t('uptime.kindWeekly') }}</el-radio-button>
        </el-radio-group>
      </el-form-item>
      <template v-if="form.kind === 'once'">
        <el-form-item :label="t('uptime.windowPeriod')" prop="start">
          <el-date-picker v-model="onceRange" type="datetimerange" :start-placeholder="t('uptime.windowStart')" :end-placeholder="t('uptime.windowEnd')" style="max-width: 100%" />
          <div class="form-help">{{ t('uptime.windowOnceHelp') }}</div>
        </el-form-item>
      </template>
      <template v-else>
        <el-form-item :label="t('uptime.windowStartTime')" prop="start">
          <el-input v-model="form.start" placeholder="03:00" maxlength="5" style="width: 120px" />
          <div class="form-help">{{ t('uptime.windowTimeHelp', { tz: zoneLabel }) }}</div>
        </el-form-item>
        <el-form-item :label="t('uptime.windowDuration')" prop="duration">
          <div class="num"><el-input-number v-model="form.duration" :min="1" :max="10080" controls-position="right" /><span class="meta">{{ t('uptime.minutes') }}</span></div>
        </el-form-item>
        <el-form-item v-if="form.kind === 'weekly'" :label="t('uptime.windowDays')" prop="days">
          <el-checkbox-group v-model="form.days">
            <el-checkbox v-for="d in dayOptions" :key="d.value" :value="d.value">{{ d.label }}</el-checkbox>
          </el-checkbox-group>
        </el-form-item>
      </template>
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
import { defaultWindow, windowError, type MaintWindow, type MonitorView } from '../uptime'

const props = defineProps<{ window: MaintWindow; monitors: MonitorView[]; zoneLabel: string }>()
const emit = defineEmits<{ saved: [] }>()
const visible = defineModel<boolean>({ default: false })
const { t } = useI18n()
const { isMobile, labelPosition } = useFormLayout()
const formRef = ref<FormInstance>()
const form = ref<MaintWindow>(defaultWindow())
const saving = ref(false)

watch(visible, (v) => {
  if (v) {
    form.value = { ...defaultWindow(), ...props.window, monitors: [...(props.window.monitors ?? [])], days: [...(props.window.days ?? [])] }
  }
})

// 一次性窗口的起止：日期选择器使用 Date，提交时转成 RFC3339
const onceRange = computed<[Date, Date] | null>({
  get: () => {
    const a = new Date(form.value.start)
    const b = new Date(form.value.end)
    return form.value.kind === 'once' && !Number.isNaN(a.getTime()) && !Number.isNaN(b.getTime()) ? ([a, b] as [Date, Date]) : null
  },
  set: (v) => {
    form.value.start = v ? v[0].toISOString() : ''
    form.value.end = v ? v[1].toISOString() : ''
  },
})

const dayOptions = computed(() => [
  { value: 1, label: t('uptime.day1') },
  { value: 2, label: t('uptime.day2') },
  { value: 3, label: t('uptime.day3') },
  { value: 4, label: t('uptime.day4') },
  { value: 5, label: t('uptime.day5') },
  { value: 6, label: t('uptime.day6') },
  { value: 0, label: t('uptime.day0') },
])

function messageOf(code: string): string {
  switch (code) {
    case 'name':
      return t('uptime.errName')
    case 'start':
      return form.value.kind === 'once' ? t('uptime.errOnceStart') : t('uptime.errTimeSlot')
    case 'range':
      return t('uptime.errOnceRange')
    case 'duration':
      return t('uptime.errDuration')
    default:
      return t('uptime.errDays')
  }
}

// 校验规则统一走 windowError，只在对应字段上显示自己的错误
function ruleFor(...codes: string[]) {
  return [
    {
      validator: (_r: unknown, _v: unknown, cb: (e?: Error) => void) => {
        const code = windowError(form.value)
        cb(code && codes.includes(code) ? new Error(messageOf(code)) : undefined)
      },
      trigger: 'change',
    },
  ]
}

const rules = computed<FormRules>(() => ({
  name: ruleFor('name'),
  start: ruleFor('start', 'range'),
  duration: ruleFor('duration'),
  days: ruleFor('days'),
}))

async function save() {
  if (!(await validateForm(formRef.value))) {
    return
  }
  saving.value = true
  try {
    const { key, ...body } = form.value
    // 一次性窗口不使用星期，周期窗口不使用结束时间
    const out = { ...body, name: body.name.trim() }
    if (body.kind === 'once') {
      out.days = []
    } else {
      out.end = ''
      if (body.kind === 'daily') {
        out.days = []
      }
    }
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

<style scoped>
.num {
  display: flex;
  align-items: center;
  gap: var(--g-space-3);
}
</style>
