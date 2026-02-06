<template>
  <div>
    <n-h2>仪表盘</n-h2>
    <n-grid :cols="4" :x-gap="16" :y-gap="16">
      <n-gi>
        <n-card>
          <n-statistic label="总会员数" :value="memberStats.total" />
        </n-card>
      </n-gi>
      <n-gi>
        <n-card>
          <n-statistic label="活跃会员" :value="memberStats.active">
            <template #suffix>
              <n-text depth="3"> / {{ memberStats.total }}</n-text>
            </template>
          </n-statistic>
        </n-card>
      </n-gi>
      <n-gi>
        <n-card>
          <n-statistic label="今日新增" :value="memberStats.new_today" />
        </n-card>
      </n-gi>
      <n-gi>
        <n-card>
          <n-statistic label="本周新增" :value="memberStats.new_this_week" />
        </n-card>
      </n-gi>
    </n-grid>

    <n-grid :cols="2" :x-gap="16" style="margin-top: 16px;">
      <n-gi>
        <n-card title="会员性别分布">
          <n-space vertical>
            <n-space>
              <n-tag type="info">男性: {{ memberStats.male_count }}</n-tag>
              <n-tag type="warning">女性: {{ memberStats.female_count }}</n-tag>
            </n-space>
            <n-progress
              type="line"
              :percentage="memberStats.total ? Math.round(memberStats.male_count / memberStats.total * 100) : 0"
              indicator-placement="inside"
            >
              男性占比
            </n-progress>
          </n-space>
        </n-card>
      </n-gi>
      <n-gi>
        <n-card title="消息统计">
          <n-space vertical>
            <n-statistic label="总消息数" :value="messageStats.total_messages" />
            <n-statistic label="今日消息" :value="messageStats.today_messages" />
            <n-statistic label="未读消息" :value="messageStats.unread_messages" />
          </n-space>
        </n-card>
      </n-gi>
    </n-grid>

    <n-card title="会员状态分布" style="margin-top: 16px;">
      <n-space>
        <n-tag type="success">活跃: {{ memberStats.active }}</n-tag>
        <n-tag type="warning">非活跃: {{ memberStats.inactive }}</n-tag>
        <n-tag type="error">已注销: {{ memberStats.cancelled }}</n-tag>
      </n-space>
    </n-card>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { memberApi, messageApi } from '@/api'
import type { MemberStats, MessageStats } from '@/api/types'

const memberStats = ref<MemberStats>({
  total: 0,
  active: 0,
  inactive: 0,
  cancelled: 0,
  male_count: 0,
  female_count: 0,
  new_today: 0,
  new_this_week: 0
})

const messageStats = ref<MessageStats>({
  total_messages: 0,
  today_messages: 0,
  unread_messages: 0
})

onMounted(async () => {
  try {
    memberStats.value = await memberApi.getStats()
  } catch (e) {
    console.error('Failed to load member stats:', e)
  }

  try {
    messageStats.value = await messageApi.getStats()
  } catch (e) {
    console.error('Failed to load message stats:', e)
  }
})
</script>
