<template>
  <div class="page">
    <div class="card-box">
      <div class="toolbar">
        <div style="font-weight:600">{{ t('ab.title') }}</div>
        <div class="spacer"></div>
        <el-button type="primary" @click="newCol">{{ t('ab.newCol') }}</el-button>
      </div>
      <el-table :data="cols" v-loading="loading" stripe>
        <el-table-column prop="id" label="ID" width="70" />
        <el-table-column prop="name" :label="t('ab.name')" min-width="160" />
        <el-table-column :label="t('ab.owner')" min-width="140">
          <template #default="{ row }">{{ row.username || row.user_id }}</template>
        </el-table-column>
        <el-table-column :label="t('common.createdAt')" width="170">
          <template #default="{ row }">{{ fmt(row.created_at) }}</template>
        </el-table-column>
        <el-table-column :label="t('common.actions')" width="180" fixed="right">
          <template #default="{ row }">
            <el-button size="small" @click="openRules(row)">{{ t('ab.rules') }}</el-button>
            <el-button size="small" type="danger" @click="delCol(row)">{{ t('common.delete') }}</el-button>
          </template>
        </el-table-column>
      </el-table>
    </div>

    <el-dialog v-model="colDialog" :title="t('ab.newCol')" width="420px">
      <el-form label-position="top">
        <el-form-item :label="t('ab.colName')">
          <el-input v-model="colForm.name" />
        </el-form-item>
        <el-form-item :label="t('ab.user')">
          <el-input v-model.number="colForm.user_id" type="number" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="colDialog = false">{{ t('common.cancel') }}</el-button>
        <el-button type="primary" @click="saveCol">{{ t('common.save') }}</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="ruleDialog" :title="t('ab.rules') + ' · ' + (curCol?.name || '')" width="560px">
      <el-table :data="rules" size="small" stripe>
        <el-table-column prop="to_id" :label="t('ab.user')" width="100" />
        <el-table-column prop="username" :label="t('logs.user')" min-width="120" />
        <el-table-column :label="t('ab.ruleLevel')" width="110">
          <template #default="{ row }">{{ ruleName(row.rule) }}</template>
        </el-table-column>
        <el-table-column :label="t('common.actions')" width="90">
          <template #default="{ row }">
            <el-button size="small" type="danger" @click="delRule(row)">{{ t('common.delete') }}</el-button>
          </template>
        </el-table-column>
      </el-table>
      <div class="toolbar" style="margin-top:14px">
        <el-input v-model.number="ruleForm.user_id" :placeholder="t('ab.targetUser')" style="width:180px" type="number" />
        <el-select v-model="ruleForm.rule" style="width:140px">
          <el-option :label="t('ab.rule1')" :value="1" />
          <el-option :label="t('ab.rule2')" :value="2" />
          <el-option :label="t('ab.rule3')" :value="3" />
        </el-select>
        <el-button type="primary" @click="addRule">{{ t('ab.newRule') }}</el-button>
      </div>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { useI18n } from 'vue-i18n'
import { api } from '../api'

const { t } = useI18n()
const cols = ref([])
const rules = ref([])
const loading = ref(false)
const colDialog = ref(false)
const ruleDialog = ref(false)
const curCol = ref(null)
const colForm = reactive({ name: '', user_id: 1 })
const ruleForm = reactive({ user_id: null, rule: 1 })

function fmt(ts) { return ts ? new Date(ts * 1000).toLocaleString() : '-' }
function ruleName(r) { return t('ab.rule' + r) || r }

async function load() {
  loading.value = true
  try {
    const data = await api.get('/admin/api/ab/collections')
    cols.value = data.list || []
  } finally { loading.value = false }
}

function newCol() {
  colForm.name = ''
  colDialog.value = true
}

async function saveCol() {
  try {
    await api.post('/admin/api/ab/collections', { name: colForm.name, user_id: colForm.user_id })
    colDialog.value = false
    ElMessage.success(t('common.success'))
    load()
  } catch (e) { ElMessage.error(e.message) }
}

async function delCol(row) {
  try {
    await ElMessageBox.confirm(t('ab.delCol', { name: row.name }), {
      type: 'warning', confirmButtonText: t('common.confirm'), cancelButtonText: t('common.cancel')
    })
  } catch { return }
  await api.del(`/admin/api/ab/collections/${row.id}`)
  ElMessage.success(t('common.success'))
  load()
}

async function openRules(row) {
  curCol.value = row
  ruleForm.user_id = null
  ruleForm.rule = 1
  const data = await api.get(`/admin/api/ab/collections/${row.id}/rules`)
  rules.value = data.list || []
  ruleDialog.value = true
}

async function addRule() {
  if (!ruleForm.user_id) return
  await api.post(`/admin/api/ab/collections/${curCol.value.id}/rules`,
    { user_id: ruleForm.user_id, rule: ruleForm.rule })
  ElMessage.success(t('common.success'))
  openRules(curCol.value)
}

async function delRule(row) {
  try {
    await ElMessageBox.confirm(t('ab.delRule'), {
      type: 'warning', confirmButtonText: t('common.confirm'), cancelButtonText: t('common.cancel')
    })
  } catch { return }
  await api.del(`/admin/api/ab/share-rules/${row.id}`)
  openRules(curCol.value)
}

onMounted(load)
</script>
