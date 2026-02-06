<template>
  <div>
    <n-h2>好友关系</n-h2>

    <n-tabs type="line">
      <n-tab-pane name="friendships" tab="好友列表">
        <n-card>
          <n-space style="margin-bottom: 16px;">
            <n-select
              v-model:value="friendshipTypeFilter"
              placeholder="类型筛选"
              :options="friendshipTypeOptions"
              clearable
              style="width: 150px;"
              @update:value="loadFriendships"
            />
          </n-space>

          <n-data-table
            :columns="friendshipColumns"
            :data="friendships"
            :loading="friendshipsLoading"
            :pagination="friendshipPagination"
            :row-key="(row: Friendship) => row.id"
            @update:page="(page: number) => { friendshipPagination.page = page; loadFriendships() }"
          />
        </n-card>
      </n-tab-pane>

      <n-tab-pane name="requests" tab="好友请求">
        <n-card>
          <n-space style="margin-bottom: 16px;">
            <n-select
              v-model:value="requestTypeFilter"
              placeholder="类型筛选"
              :options="requestTypeOptions"
              clearable
              style="width: 120px;"
              @update:value="loadRequests"
            />
            <n-select
              v-model:value="requestStatusFilter"
              placeholder="状态筛选"
              :options="requestStatusOptions"
              clearable
              style="width: 120px;"
              @update:value="loadRequests"
            />
          </n-space>

          <n-data-table
            :columns="requestColumns"
            :data="requests"
            :loading="requestsLoading"
            :pagination="requestPagination"
            :row-key="(row: FriendRequest) => row.id"
            @update:page="(page: number) => { requestPagination.page = page; loadRequests() }"
          />
        </n-card>
      </n-tab-pane>
    </n-tabs>
  </div>
</template>

<script setup lang="ts">
import { h, ref, reactive, onMounted } from 'vue'
import { NTag } from 'naive-ui'
import { friendApi } from '@/api'
import type { Friendship, FriendRequest } from '@/api/types'
import type { DataTableColumns } from 'naive-ui'

// Friendships
const friendshipsLoading = ref(false)
const friendships = ref<Friendship[]>([])
const friendshipTypeFilter = ref<string | null>(null)

const friendshipPagination = reactive({
  page: 1,
  pageSize: 10,
  itemCount: 0
})

const friendshipTypeOptions = [
  { label: '互相喜欢', value: 'mutual_like' },
  { label: '好友', value: 'friend' }
]

const friendshipColumns: DataTableColumns<Friendship> = [
  {
    title: '会员',
    key: 'member',
    render: (row) => row.member ? `${row.member.name} (${row.member.phone})` : '-'
  },
  {
    title: '好友',
    key: 'friend',
    render: (row) => row.friend ? `${row.friend.name} (${row.friend.phone})` : '-'
  },
  {
    title: '类型',
    key: 'type',
    width: 120,
    render: (row) => {
      const typeMap: Record<string, 'success' | 'info'> = {
        mutual_like: 'success',
        friend: 'info'
      }
      const labelMap: Record<string, string> = {
        mutual_like: '互相喜欢',
        friend: '好友'
      }
      return h(NTag, { type: typeMap[row.type] }, { default: () => labelMap[row.type] })
    }
  },
  {
    title: '建立时间',
    key: 'created_at',
    width: 180,
    render: (row) => new Date(row.created_at).toLocaleString()
  }
]

// Friend Requests
const requestsLoading = ref(false)
const requests = ref<FriendRequest[]>([])
const requestTypeFilter = ref<string | null>(null)
const requestStatusFilter = ref<string | null>(null)

const requestPagination = reactive({
  page: 1,
  pageSize: 10,
  itemCount: 0
})

const requestTypeOptions = [
  { label: '喜欢', value: 'like' },
  { label: '好友申请', value: 'friend' }
]

const requestStatusOptions = [
  { label: '待处理', value: 'pending' },
  { label: '已接受', value: 'accepted' },
  { label: '已拒绝', value: 'rejected' }
]

const requestColumns: DataTableColumns<FriendRequest> = [
  {
    title: '发起人',
    key: 'from_member',
    render: (row) => row.from_member ? `${row.from_member.name} (${row.from_member.phone})` : '-'
  },
  {
    title: '接收人',
    key: 'to_member',
    render: (row) => row.to_member ? `${row.to_member.name} (${row.to_member.phone})` : '-'
  },
  {
    title: '类型',
    key: 'type',
    width: 100,
    render: (row) => {
      const labelMap: Record<string, string> = {
        like: '喜欢',
        friend: '好友申请'
      }
      return labelMap[row.type] || row.type
    }
  },
  {
    title: '附言',
    key: 'message',
    ellipsis: { tooltip: true },
    render: (row) => row.message || '-'
  },
  {
    title: '状态',
    key: 'status',
    width: 100,
    render: (row) => {
      const typeMap: Record<string, 'warning' | 'success' | 'error'> = {
        pending: 'warning',
        accepted: 'success',
        rejected: 'error'
      }
      const labelMap: Record<string, string> = {
        pending: '待处理',
        accepted: '已接受',
        rejected: '已拒绝'
      }
      return h(NTag, { type: typeMap[row.status] }, { default: () => labelMap[row.status] })
    }
  },
  {
    title: '时间',
    key: 'created_at',
    width: 180,
    render: (row) => new Date(row.created_at).toLocaleString()
  }
]

async function loadFriendships() {
  friendshipsLoading.value = true
  try {
    const res = await friendApi.listFriendships({
      page: friendshipPagination.page,
      page_size: friendshipPagination.pageSize,
      type: friendshipTypeFilter.value || undefined
    })
    friendships.value = res.friendships
    friendshipPagination.itemCount = res.total
  } catch (e) {
    console.error('Failed to load friendships:', e)
  } finally {
    friendshipsLoading.value = false
  }
}

async function loadRequests() {
  requestsLoading.value = true
  try {
    const res = await friendApi.listRequests({
      page: requestPagination.page,
      page_size: requestPagination.pageSize,
      type: requestTypeFilter.value || undefined,
      status: requestStatusFilter.value || undefined
    })
    requests.value = res.requests
    requestPagination.itemCount = res.total
  } catch (e) {
    console.error('Failed to load requests:', e)
  } finally {
    requestsLoading.value = false
  }
}

onMounted(() => {
  loadFriendships()
  loadRequests()
})
</script>
