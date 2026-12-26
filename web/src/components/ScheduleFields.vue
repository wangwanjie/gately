<template>
  <!-- 维护时段的表单项：重复方式、起止时间或开始时刻与时长、星期。放在父级 el-form 中，校验规则由 useSchedule 的 scheduleRules 提供 -->
  <el-form-item :label="t('uptime.windowKind')">
    <el-radio-group v-model="s.kind" @change="onKind">
      <el-radio-button value="once">{{ t('uptime.kindOnce') }}</el-radio-button>
      <el-radio-button value="daily">{{ t('uptime.kindDaily') }}</el-radio-button>
      <el-radio-button value="weekly">{{ t('uptime.kindWeekly') }}</el-radio-button>
    </el-radio-group>
  </el-form-item>
  <el-form-item v-if="s.kind === 'once'" :label="t('uptime.windowPeriod')" prop="start">
    <!-- 手机上双面板的范围选择器放不下，改为两个单独的时间选择器 -->
    <div v-if="isMobile" class="pair">
      <el-date-picker v-model="onceStart" type="datetime" :placeholder="t('uptime.windowStart')" class="single" />
      <el-date-picker v-model="onceEnd" type="datetime" :placeholder="t('uptime.windowEnd')" class="single" />
    </div>
    <el-date-picker v-else v-model="onceRange" type="datetimerange" :start-placeholder="t('uptime.windowStart')" :end-placeholder="t('uptime.windowEnd')" class="range" />
    <div class="form-help">{{ t('uptime.windowOnceHelp') }}</div>
  </el-form-item>
  <template v-else>
    <el-form-item :label="t('uptime.windowStartTime')" prop="start">
      <el-input v-model="s.start" placeholder="03:00" maxlength="5" class="clock" />
      <div class="form-help">{{ t('uptime.windowTimeHelp', { tz: zoneLabel }) }}</div>
    </el-form-item>
    <el-form-item :label="t('uptime.windowDuration')" prop="duration">
      <div class="num"><el-input-number v-model="s.duration" :min="1" :max="10080" controls-position="right" /><span class="meta">{{ t('uptime.minutes') }}</span></div>
    </el-form-item>
    <el-form-item v-if="s.kind === 'weekly'" :label="t('uptime.windowDays')" prop="days">
      <el-checkbox-group v-model="s.days">
        <el-checkbox v-for="d in [1, 2, 3, 4, 5, 6, 0]" :key="d" :value="d">{{ dayName(d) }}</el-checkbox>
      </el-checkbox-group>
    </el-form-item>
  </template>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useIsMobile } from '../composables/useIsMobile'
import { useSchedule } from '../composables/useSchedule'
import { clockValid, type Schedule } from '../maintSchedule'

// form 为父级的响应式表单对象，这里直接修改其中的时段字段
const props = defineProps<{ form: Schedule; zoneLabel: string }>()
const { t } = useI18n()
const isMobile = useIsMobile()
const { dayName } = useSchedule()
const s = computed(() => props.form)

// 一次性时段的起止：日期选择器使用 Date，表单中保存 RFC 3339 文本
function dateField(key: 'start' | 'end') {
  return computed<Date | null>({
    get: () => {
      const d = new Date(props.form[key])
      return Number.isNaN(d.getTime()) ? null : d
    },
    set: (v) => {
      props.form[key] = v ? v.toISOString() : ''
    },
  })
}
const onceStart = dateField('start')
const onceEnd = dateField('end')
const onceRange = computed<[Date, Date] | null>({
  get: () => (onceStart.value && onceEnd.value ? ([onceStart.value, onceEnd.value] as [Date, Date]) : null),
  set: (v) => {
    onceStart.value = v ? v[0] : null
    onceEnd.value = v ? v[1] : null
  },
})

// onKind 切换重复方式后，把不适用的开始时间换成默认值，避免把日期时间留在时刻输入框里
function onKind() {
  const f = props.form
  if (f.kind === 'once') {
    if (clockValid(f.start)) {
      f.start = ''
      f.end = ''
    }
    return
  }
  if (!clockValid(f.start)) {
    f.start = '03:00'
  }
  if (!(f.duration >= 1)) {
    f.duration = 60
  }
}
</script>

<style scoped>
.range,
.single {
  max-width: 100%;
}
.pair {
  display: flex;
  flex-direction: column;
  gap: var(--g-space-3);
}
.clock {
  width: 120px;
}
.num {
  display: flex;
  align-items: center;
  gap: var(--g-space-3);
}
</style>
