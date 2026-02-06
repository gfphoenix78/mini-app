<template>
  <div>
    <n-h2>消息监控</n-h2>

    <n-grid :cols="3" :x-gap="16" style="margin-bottom: 16px;">
      <n-gi>
        <n-card>
          <n-statistic label="总消息数" :value="stats.total_messages" />
        </n-card>
      </n-gi>
      <n-gi>
        <n-card>
          <n-statistic label="今日消息" :value="stats.today_messages" />
        </n-card>
      </n-gi>
      <n-gi>
        <n-card>
          <n-statistic label="未读消息" :value="stats.unread_messages" />
        </n-card>
      </n-gi>
    </n-grid>

    <n-card title="消息列表">
      <n-space style="margin-bottom: 16px;">
        <n-input-number
          v-model:value="memberIdFilter"
          placeholder="会员ID"
          clearable
          style="width: 150px;"
        />
        <n-button @click="loadMessages">搜索</n-button>
      </n-space>

      <n-data-table
        :columns="columns"
        :data="messages"
        :loading="loading"
        :pagination="pagination"
        :row-key="(row: Message) => row.id"
        @update:page="handlePageChange"
      />
    </n-card>
  </div>
</template>

<script setup lang="ts">
import { h, ref, reactive, onMounted } from 'vue'
import { NTag } from 'naive-ui'
import { messageApi } from '@/api'
import type { Message, MessageStats } from '@/api/types'
import type { DataTableColumns } from 'naive-ui'

const loading = ref(false)
const messages = ref<Message[]>([])
const memberIdFilter = ref<number | null>(null)

const stats = ref<MessageStats>({
  total_messages: 0,
  today_messages: 0,
  unread_messages: 0
})

const pagination = reactive({
  page: 1,
  pageSize: 20,
  itemCount: 0
})

const columns: DataTableColumns<Message> = [
  {
    title: '发送者',
    key: 'from_member',
    width: 150,
    render: (row) => row.from_member ? `${row.from_member.name}` : '-'
  },
  {
    title: '接收者',
    key: 'to_member',
    width: 150,
    render: (row) => row.to_member ? `${row.to_member.name}` : '-'
  },
  {
    title: '内容',
    key: 'content',
    ellipsis: { tooltip: true }
  },
  {
    title: '类型',
    key: 'type',
    width: 80,
    render: (row) => {
      const labelMap: Record<string, string> = {
        text: '文本',
        image: '图片',
        system: '系统'
      }
      return labelMap[row.type] || row.type
    }
  },
  {
    title: '状态',
    key: 'is_read',
    width: 80,
    render: (row) => {
      return h(NTag, { type: row.is_read ? 'success' : 'warning', size: 'small' }, {
        default: () => row.is_read ? '已读' : '未读'
      })
    }
  },
  {
    title: '时间',
    key: 'created_at',
    width: 180,
    render: (row) => new Date(row.created_at).toLocaleString()
  }
]

async function loadStats() {
  try {
    stats.value = await messageApi.getStats()
  } catch (e) {
    console.error('Failed to load stats:', e)
  }
}

async function loadMessages() {
  loading.value = true
  try {
    const res = await messageApi.list({
      page: pagination.page,
      page_size: pagination.pageSize,
      member_id: memberIdFilter.value || undefined
    })
    messages.value = res.messages
    pagination.itemCount = res.total
  } catch (e) {
    console.error('Failed to load messages:', e)
  } finally {
    loading.value = false
  }
}

function handlePageChange(page: number) {
  pagination.page = page
  loadMessages()
}

onMounted(() => {
  loadStats()
  loadMessages()
})
</script>
