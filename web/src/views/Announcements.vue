<template>
  <div>
    <n-space justify="space-between" style="margin-bottom: 16px;">
      <n-h2 style="margin: 0;">公告管理</n-h2>
      <n-button type="primary" @click="showCreateModal = true">新增公告</n-button>
    </n-space>

    <n-card>
      <n-space style="margin-bottom: 16px;">
        <n-select
          v-model:value="typeFilter"
          placeholder="类型筛选"
          :options="typeOptions"
          clearable
          style="width: 120px;"
          @update:value="handleSearch"
        />
        <n-select
          v-model:value="statusFilter"
          placeholder="状态筛选"
          :options="statusOptions"
          clearable
          style="width: 120px;"
          @update:value="handleSearch"
        />
      </n-space>

      <n-data-table
        :columns="columns"
        :data="announcements"
        :loading="loading"
        :pagination="pagination"
        :row-key="(row: Announcement) => row.id"
        @update:page="handlePageChange"
      />
    </n-card>

    <n-modal v-model:show="showCreateModal" preset="dialog" title="新增公告" style="width: 600px;">
      <n-form ref="createFormRef" :model="createForm" :rules="createRules" label-placement="left" label-width="80">
        <n-form-item label="标题" path="title">
          <n-input v-model:value="createForm.title" placeholder="请输入标题" />
        </n-form-item>
        <n-form-item label="类型" path="type">
          <n-select v-model:value="createForm.type" :options="typeOptions" placeholder="请选择类型" />
        </n-form-item>
        <n-form-item label="内容" path="content">
          <n-input v-model:value="createForm.content" type="textarea" :rows="5" placeholder="请输入内容" />
        </n-form-item>
        <n-form-item label="发布时间">
          <n-date-picker v-model:value="createForm.publish_time" type="datetime" style="width: 100%;" />
        </n-form-item>
        <n-form-item label="过期时间">
          <n-date-picker v-model:value="createForm.expire_time" type="datetime" style="width: 100%;" />
        </n-form-item>
      </n-form>
      <template #action>
        <n-button @click="showCreateModal = false">取消</n-button>
        <n-button type="primary" :loading="creating" @click="handleCreate">确定</n-button>
      </template>
    </n-modal>

    <n-modal v-model:show="showEditModal" preset="dialog" title="编辑公告" style="width: 600px;">
      <n-form ref="editFormRef" :model="editForm" label-placement="left" label-width="80">
        <n-form-item label="标题">
          <n-input v-model:value="editForm.title" placeholder="请输入标题" />
        </n-form-item>
        <n-form-item label="类型">
          <n-select v-model:value="editForm.type" :options="typeOptions" placeholder="请选择类型" />
        </n-form-item>
        <n-form-item label="内容">
          <n-input v-model:value="editForm.content" type="textarea" :rows="5" placeholder="请输入内容" />
        </n-form-item>
      </n-form>
      <template #action>
        <n-button @click="showEditModal = false">取消</n-button>
        <n-button type="primary" :loading="updating" @click="handleUpdate">保存</n-button>
      </template>
    </n-modal>
  </div>
</template>

<script setup lang="ts">
import { h, ref, reactive, onMounted } from 'vue'
import { NButton, NTag, NSpace, useMessage, useDialog } from 'naive-ui'
import { announcementApi } from '@/api'
import type { Announcement } from '@/api/types'
import type { DataTableColumns, FormInst, FormRules } from 'naive-ui'

const message = useMessage()
const dialog = useDialog()

const loading = ref(false)
const announcements = ref<Announcement[]>([])
const typeFilter = ref<string | null>(null)
const statusFilter = ref<string | null>(null)

const pagination = reactive({
  page: 1,
  pageSize: 10,
  itemCount: 0,
  showSizePicker: true,
  pageSizes: [10, 20, 50]
})

const typeOptions = [
  { label: '通知', value: 'notice' },
  { label: '活动', value: 'activity' },
  { label: '促销', value: 'promotion' }
]

const statusOptions = [
  { label: '草稿', value: 'draft' },
  { label: '已发布', value: 'published' },
  { label: '已归档', value: 'archived' }
]

const columns: DataTableColumns<Announcement> = [
  { title: '标题', key: 'title', ellipsis: { tooltip: true } },
  {
    title: '类型',
    key: 'type',
    width: 100,
    render: (row) => {
      const labelMap: Record<string, string> = {
        notice: '通知',
        activity: '活动',
        promotion: '促销'
      }
      return labelMap[row.type] || row.type
    }
  },
  {
    title: '状态',
    key: 'status',
    width: 100,
    render: (row) => {
      const typeMap: Record<string, 'default' | 'success' | 'warning'> = {
        draft: 'default',
        published: 'success',
        archived: 'warning'
      }
      const labelMap: Record<string, string> = {
        draft: '草稿',
        published: '已发布',
        archived: '已归档'
      }
      return h(NTag, { type: typeMap[row.status] }, { default: () => labelMap[row.status] })
    }
  },
  {
    title: '创建时间',
    key: 'created_at',
    width: 180,
    render: (row) => new Date(row.created_at).toLocaleString()
  },
  {
    title: '操作',
    key: 'actions',
    width: 250,
    render: (row) => {
      return h(NSpace, null, {
        default: () => [
          h(NButton, { size: 'small', type: 'info', onClick: () => handleEdit(row) }, { default: () => '编辑' }),
          row.status === 'draft'
            ? h(NButton, { size: 'small', type: 'success', onClick: () => handlePublish(row) }, { default: () => '发布' })
            : null,
          h(NButton, { size: 'small', type: 'error', onClick: () => handleDelete(row) }, { default: () => '删除' })
        ].filter(Boolean)
      })
    }
  }
]

// Create Modal
const showCreateModal = ref(false)
const createFormRef = ref<FormInst | null>(null)
const creating = ref(false)
const createForm = reactive({
  title: '',
  type: 'notice',
  content: '',
  publish_time: null as number | null,
  expire_time: null as number | null
})

const createRules: FormRules = {
  title: { required: true, message: '请输入标题', trigger: 'blur' },
  content: { required: true, message: '请输入内容', trigger: 'blur' }
}

// Edit Modal
const showEditModal = ref(false)
const editFormRef = ref<FormInst | null>(null)
const updating = ref(false)
const editingId = ref<number | null>(null)
const editForm = reactive({
  title: '',
  type: '',
  content: ''
})

async function loadAnnouncements() {
  loading.value = true
  try {
    const res = await announcementApi.list({
      page: pagination.page,
      page_size: pagination.pageSize,
      type: typeFilter.value || undefined,
      status: statusFilter.value || undefined
    })
    announcements.value = res.announcements
    pagination.itemCount = res.total
  } catch (e: any) {
    message.error(e.message || '加载公告列表失败')
  } finally {
    loading.value = false
  }
}

function handleSearch() {
  pagination.page = 1
  loadAnnouncements()
}

function handlePageChange(page: number) {
  pagination.page = page
  loadAnnouncements()
}

async function handleCreate() {
  try {
    await createFormRef.value?.validate()
    creating.value = true
    await announcementApi.create({
      ...createForm,
      publish_time: createForm.publish_time ? new Date(createForm.publish_time).toISOString() : undefined,
      expire_time: createForm.expire_time ? new Date(createForm.expire_time).toISOString() : undefined
    })
    message.success('创建成功')
    showCreateModal.value = false
    Object.assign(createForm, { title: '', type: 'notice', content: '', publish_time: null, expire_time: null })
    loadAnnouncements()
  } catch (e: any) {
    message.error(e.message || '创建失败')
  } finally {
    creating.value = false
  }
}

function handleEdit(row: Announcement) {
  editingId.value = row.id
  Object.assign(editForm, {
    title: row.title,
    type: row.type,
    content: row.content
  })
  showEditModal.value = true
}

async function handleUpdate() {
  if (!editingId.value) return
  updating.value = true
  try {
    await announcementApi.update(editingId.value, editForm)
    message.success('更新成功')
    showEditModal.value = false
    loadAnnouncements()
  } catch (e: any) {
    message.error(e.message || '更新失败')
  } finally {
    updating.value = false
  }
}

function handlePublish(row: Announcement) {
  dialog.info({
    title: '确认发布',
    content: `确定要发布公告 "${row.title}" 吗？`,
    positiveText: '确定',
    negativeText: '取消',
    onPositiveClick: async () => {
      try {
        await announcementApi.publish(row.id)
        message.success('发布成功')
        loadAnnouncements()
      } catch (e: any) {
        message.error(e.message || '发布失败')
      }
    }
  })
}

function handleDelete(row: Announcement) {
  dialog.warning({
    title: '确认删除',
    content: `确定要删除公告 "${row.title}" 吗？`,
    positiveText: '确定',
    negativeText: '取消',
    onPositiveClick: async () => {
      try {
        await announcementApi.delete(row.id)
        message.success('删除成功')
        loadAnnouncements()
      } catch (e: any) {
        message.error(e.message || '删除失败')
      }
    }
  })
}

onMounted(() => {
  loadAnnouncements()
})
</script>
