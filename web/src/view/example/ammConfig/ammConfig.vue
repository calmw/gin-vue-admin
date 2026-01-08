<template>
  <div>
    <div class="gva-search-box">
      <el-form ref="elSearchFormRef" :inline="true" :model="searchInfo" class="demo-form-inline"
               @keyup.enter="onSubmit">

        <template v-if="showAllQuery">
          <!-- 将需要控制显示状态的查询条件添加到此范围内 -->
        </template>

        <el-form-item>
          <el-button type="primary" icon="search" @click="onSubmit">查询</el-button>
          <el-button icon="refresh" @click="onReset">重置</el-button>
          <el-button link type="primary" icon="arrow-down" @click="showAllQuery=true" v-if="!showAllQuery">展开
          </el-button>
          <el-button link type="primary" icon="arrow-up" @click="showAllQuery=false" v-else>收起</el-button>
        </el-form-item>
      </el-form>
    </div>
    <div class="gva-table-box">
      <div class="gva-btn-list">
        <el-button type="primary" icon="plus" @click="openDialog()">新增</el-button>
        <el-button icon="delete" style="margin-left: 10px;" :disabled="!multipleSelection.length" @click="onDelete">
          删除
        </el-button>

      </div>
      <el-table
          ref="multipleTable"
          style="width: 100%"
          tooltip-effect="dark"
          :data="tableData"
          row-key="id"
          @selection-change="handleSelectionChange"
      >
        <el-table-column type="selection" width="55"/>

        <el-table-column align="left" label="主键ID" prop="id" width="120"/>

        <el-table-column align="left" label="AMM合约地址" prop="ammContractAddress" width="400"/>
        <!--            <el-table-column align="left" label="接收USDC地址" prop="ammUsdcReceiver" width="400" />-->
        <el-table-column align="left" label="接收USDC地址" prop="ammUsdcReceiver" width="400">
          <template #default="scope">
            <el-button type="text" @click="callContractDialog(scope.row)">
              {{ scope.row.ammUsdcReceiver }}
            </el-button>
          </template>
        </el-table-column>

<!--        <el-table-column align="left" label="自动卖出比例" prop="ammAutoSalePercent" width="120"/>-->
        <el-table-column align="left" label="自动卖出比例" prop="ammAutoSalePercent" width="120">
          <template #default="scope">
            <el-button type="text" @click="callAutoSaleDialog(scope.row)">
              {{ scope.row.ammAutoSalePercent }}%
            </el-button>
          </template>
        </el-table-column>

        <el-table-column align="left" label="周期[单位分钟]" prop="cycleMinutes" width="240"/>

        <el-table-column align="left" label="报警阈值" prop="alertThreshold" width="120"/>

        <el-table-column align="left" label="是否启用" prop="isEnabled" width="120">
          <template #default="scope">{{ formatBoolean(scope.row.isEnabled) }}</template>
        </el-table-column>
        <el-table-column align="left" label="创建时间" prop="createdAt" width="180">
          <template #default="scope">{{ formatDate(scope.row.createdAt) }}</template>
        </el-table-column>
        <el-table-column align="left" label="更新时间" prop="updatedAt" width="180">
          <template #default="scope">{{ formatDate(scope.row.updatedAt) }}</template>
          <!--</el-table-column>-->
          <!--            <el-table-column align="left" label="是否删除（软删除）" prop="isDeleted" width="120">-->
          <!--    <template #default="scope">{{ formatBoolean(scope.row.isDeleted) }}</template>-->
        </el-table-column>
        <el-table-column align="left" label="操作" fixed="right" :min-width="appStore.operateMinWith">
          <template #default="scope">
            <el-button type="primary" link class="table-button" @click="getDetails(scope.row)">
              <el-icon style="margin-right: 5px">
                <InfoFilled/>
              </el-icon>
              查看
            </el-button>
            <el-button type="primary" link icon="edit" class="table-button" @click="updateAmmConfigFunc(scope.row)">
              编辑
            </el-button>
            <el-button type="primary" link icon="delete" @click="deleteRow(scope.row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>
      <div class="gva-pagination">
        <el-pagination
            layout="total, sizes, prev, pager, next, jumper"
            :current-page="page"
            :page-size="pageSize"
            :page-sizes="[10, 30, 50, 100]"
            :total="total"
            @current-change="handleCurrentChange"
            @size-change="handleSizeChange"
        />
      </div>
    </div>
    <el-drawer destroy-on-close :size="appStore.drawerSize" v-model="dialogFormVisible" :show-close="false"
               :before-close="closeDialog">
      <template #header>
        <div class="flex justify-between items-center">
          <span class="text-lg">{{ type === 'create' ? '新增' : '编辑' }}</span>
          <div>
            <el-button :loading="btnLoading" type="primary" @click="enterDialog">确 定</el-button>
            <el-button @click="closeDialog">取 消</el-button>
          </div>
        </div>
      </template>

      <el-form :model="formData" label-position="top" ref="elFormRef" :rules="rule" label-width="80px">
        <el-form-item label="主键ID:" prop="id">
          <el-input v-model.number="formData.id" :clearable="true" placeholder="请输入主键ID"/>
        </el-form-item>
        <el-form-item label="AMM合约地址，唯一标识:" prop="ammContractAddress">
          <el-input v-model="formData.ammContractAddress" :clearable="true" placeholder="请输入AMM合约地址，唯一标识"/>
        </el-form-item>
        <el-form-item label="扫链和卖出的执行周期，单位分钟:" prop="cycleMinutes">
          <el-input v-model.number="formData.cycleMinutes" :clearable="true"
                    placeholder="请输入扫链和卖出的执行周期，单位分钟"/>
        </el-form-item>
        <el-form-item label="报警阈值，暂不使用:" prop="alertThreshold">
          <el-input-number v-model="formData.alertThreshold" style="width:100%" :precision="2" :clearable="true"/>
        </el-form-item>
        <el-form-item label="是否启用该配置:" prop="isEnabled">
          <el-switch v-model="formData.isEnabled" active-color="#13ce66" inactive-color="#ff4949" active-text="是"
                     inactive-text="否" clearable></el-switch>
        </el-form-item>
        <el-form-item label="创建时间:" prop="createdAt">
          <el-date-picker v-model="formData.createdAt" type="date" style="width:100%" placeholder="选择日期"
                          :clearable="true"/>
        </el-form-item>
        <el-form-item label="更新时间:" prop="updatedAt">
          <el-date-picker v-model="formData.updatedAt" type="date" style="width:100%" placeholder="选择日期"
                          :clearable="true"/>
        </el-form-item>
        <el-form-item label="是否删除（软删除）:" prop="isDeleted">
          <el-switch v-model="formData.isDeleted" active-color="#13ce66" inactive-color="#ff4949" active-text="是"
                     inactive-text="否" clearable></el-switch>
        </el-form-item>
      </el-form>
    </el-drawer>

    <el-drawer destroy-on-close :size="appStore.drawerSize" v-model="detailShow" :show-close="true"
               :before-close="closeDetailShow" title="查看">
      <el-descriptions :column="1" border>
        <el-descriptions-item label="主键ID">
          {{ detailForm.id }}
        </el-descriptions-item>
        <el-descriptions-item label="AMM合约地址，唯一标识">
          {{ detailForm.ammContractAddress }}
        </el-descriptions-item>
        <el-descriptions-item label="扫链和卖出的执行周期，单位分钟">
          {{ detailForm.cycleMinutes }}
        </el-descriptions-item>
        <el-descriptions-item label="报警阈值，暂不使用">
          {{ detailForm.alertThreshold }}
        </el-descriptions-item>
        <el-descriptions-item label="是否启用该配置">
          {{ detailForm.isEnabled }}
        </el-descriptions-item>
        <el-descriptions-item label="创建时间">
          {{ detailForm.createdAt }}
        </el-descriptions-item>
        <el-descriptions-item label="更新时间">
          {{ detailForm.updatedAt }}
        </el-descriptions-item>
        <el-descriptions-item label="是否删除（软删除）">
          {{ detailForm.isDeleted }}
        </el-descriptions-item>
      </el-descriptions>
    </el-drawer>

  </div>

  <!-- 合约弹窗 -->
  <el-dialog
      title="设置接收USDC地址"
      v-model="dialogContractVisible"
      width="600px"
      :before-close="closeContractDialog"
  >
    <el-form label-width="120px">
      <el-form-item label="接收地址">
        <el-input v-model="contractInputAddress" placeholder="请输入接收地址" clearable></el-input>
      </el-form-item>
    </el-form>
    <template #footer>
      <el-button @click="closeContractDialog">取消</el-button>
      <el-button type="primary" :loading="contractBtnLoading" @click="callContractWithInput">确定</el-button>
    </template>
  </el-dialog>

  <el-dialog
      title="设置自动卖出比例"
      v-model="dialogAutoSaleVisible"
      width="400px"
      :before-close="() => { dialogAutoSaleVisible.value = false }"
  >
    <el-form label-width="120px">
      <el-form-item label="比例 (%)">
        <el-input-number
            v-model="autoSaleInputValue"
            :min="0"
            :max="100"
            :step="1"
            style="width: 100%"
        />
      </el-form-item>
    </el-form>
    <template #footer>
      <el-button @click="dialogAutoSaleVisible=false">取消</el-button>
      <el-button type="primary" :loading="btnLoading" @click="callAutoSaleWithInput">确定</el-button>
    </template>
  </el-dialog>



</template>

<script setup>
import {
  createAmmConfig,
  deleteAmmConfig,
  deleteAmmConfigByIds,
  findAmmConfig,
  getAmmConfigList,
  updateAmmConfig
} from '@/api/example/ammConfig'

// 全量引入格式化工具 请按需保留
import {formatBoolean, formatDate} from '@/utils/format'
import {ElMessage, ElMessageBox} from 'element-plus'
import {reactive, ref} from 'vue'
import {useAppStore} from "@/pinia"
import {ethers} from 'ethers'
import {CONTRACT_ABI} from '@/contracts/AmmContractABI'


// 固定合约地址
const CONTRACT_ADDRESS = '0x447C689D1539E1274eF69041B3DC5eaacB209b05'

defineOptions({
  name: 'AmmConfig'
})

// 提交按钮loading
const btnLoading = ref(false)
const appStore = useAppStore()

// 控制更多查询条件显示/隐藏状态
const showAllQuery = ref(false)

// 自动化生成的字典（可能为空）以及字段
const formData = ref({
  id: undefined,
  ammContractAddress: '',
  cycleMinutes: undefined,
  alertThreshold: 0,
  isEnabled: false,
  createdAt: new Date(),
  updatedAt: new Date(),
  isDeleted: false,
})


// 验证规则
const rule = reactive({})

const elFormRef = ref()
const elSearchFormRef = ref()

// =========== 表格控制部分 ===========
const page = ref(1)
const total = ref(0)
const pageSize = ref(10)
const tableData = ref([])
const searchInfo = ref({})
// 重置
const onReset = () => {
  searchInfo.value = {}
  getTableData()
}

// 搜索
const onSubmit = () => {
  elSearchFormRef.value?.validate(async (valid) => {
    if (!valid) return
    page.value = 1
    if (searchInfo.value.isEnabled === "") {
      searchInfo.value.isEnabled = null
    }
    if (searchInfo.value.isDeleted === "") {
      searchInfo.value.isDeleted = null
    }
    getTableData()
  })
}

// 分页
const handleSizeChange = (val) => {
  pageSize.value = val
  getTableData()
}

// 修改页面容量
const handleCurrentChange = (val) => {
  page.value = val
  getTableData()
}

// 查询
const getTableData = async () => {
  const table = await getAmmConfigList({page: page.value, pageSize: pageSize.value, ...searchInfo.value})
  if (table.code === 0) {
    tableData.value = table.data.list
    total.value = table.data.total
    page.value = table.data.page
    pageSize.value = table.data.pageSize
  }
}

getTableData()

// ============== 表格控制部分结束 ===============

// 获取需要的字典 可能为空 按需保留
const setOptions = async () => {
}

// 获取需要的字典 可能为空 按需保留
setOptions()


// 多选数据
const multipleSelection = ref([])
// 多选
const handleSelectionChange = (val) => {
  multipleSelection.value = val
}

// 删除行
const deleteRow = (row) => {
  ElMessageBox.confirm('确定要删除吗?', '提示', {
    confirmButtonText: '确定',
    cancelButtonText: '取消',
    type: 'warning'
  }).then(() => {
    deleteAmmConfigFunc(row)
  })
}

// 多选删除
const onDelete = async () => {
  ElMessageBox.confirm('确定要删除吗?', '提示', {
    confirmButtonText: '确定',
    cancelButtonText: '取消',
    type: 'warning'
  }).then(async () => {
    const ids = []
    if (multipleSelection.value.length === 0) {
      ElMessage({
        type: 'warning',
        message: '请选择要删除的数据'
      })
      return
    }
    multipleSelection.value &&
    multipleSelection.value.map(item => {
      ids.push(item.id)
    })
    const res = await deleteAmmConfigByIds({ids})
    if (res.code === 0) {
      ElMessage({
        type: 'success',
        message: '删除成功'
      })
      if (tableData.value.length === ids.length && page.value > 1) {
        page.value--
      }
      getTableData()
    }
  })
}

// 行为控制标记（弹窗内部需要增还是改）
const type = ref('')

// 更新行
const updateAmmConfigFunc = async (row) => {
  const res = await findAmmConfig({id: row.id})
  type.value = 'update'
  if (res.code === 0) {
    formData.value = res.data
    dialogFormVisible.value = true
  }
}


// 删除行
const deleteAmmConfigFunc = async (row) => {
  const res = await deleteAmmConfig({id: row.id})
  if (res.code === 0) {
    ElMessage({
      type: 'success',
      message: '删除成功'
    })
    if (tableData.value.length === 1 && page.value > 1) {
      page.value--
    }
    getTableData()
  }
}

// 弹窗控制标记
const dialogFormVisible = ref(false)

// 打开弹窗
const openDialog = () => {
  type.value = 'create'
  dialogFormVisible.value = true
}

// 关闭弹窗
const closeDialog = () => {
  dialogFormVisible.value = false
  formData.value = {
    id: undefined,
    ammContractAddress: '',
    cycleMinutes: undefined,
    alertThreshold: 0,
    isEnabled: false,
    createdAt: new Date(),
    updatedAt: new Date(),
    isDeleted: false,
  }
}
// 弹窗确定
const enterDialog = async () => {
  btnLoading.value = true
  elFormRef.value?.validate(async (valid) => {
    if (!valid) return btnLoading.value = false
    let res
    switch (type.value) {
      case 'create':
        res = await createAmmConfig(formData.value)
        break
      case 'update':
        res = await updateAmmConfig(formData.value)
        break
      default:
        res = await createAmmConfig(formData.value)
        break
    }
    btnLoading.value = false
    if (res.code === 0) {
      ElMessage({
        type: 'success',
        message: '创建/更改成功'
      })
      closeDialog()
      getTableData()
    }
  })
}

const detailForm = ref({})

// 查看详情控制标记
const detailShow = ref(false)


// 打开详情弹窗
const openDetailShow = () => {
  detailShow.value = true
}


// 打开详情
const getDetails = async (row) => {
  // 打开弹窗
  const res = await findAmmConfig({id: row.id})
  if (res.code === 0) {
    detailForm.value = res.data
    openDetailShow()
  }
}


// 关闭详情弹窗
const closeDetailShow = () => {
  detailShow.value = false
  detailForm.value = {}
}

// 点击表格按钮调用合约
// <script setup> 内新增部分
const dialogContractVisible = ref(false)
const contractInputAddress = ref('')
const currentRow = ref(null) // 保存当前行

// 打开输入弹窗
const callContractDialog = (row) => {
  currentRow.value = row
  contractInputAddress.value = row.ammUsdcReceiver || ''
  dialogContractVisible.value = true
}

// 关闭弹窗
const closeContractDialog = () => {
  dialogContractVisible.value = false
  contractInputAddress.value = ''
  currentRow.value = null
}

// 弹窗确定调用合约
const callContractWithInput = async () => {
  if (!contractInputAddress.value) {
    ElMessage.warning('请输入地址')
    return
  }

  if (!window.ethereum) {
    alert('请安装 MetaMask!')
    return
  }

  try {
    btnLoading.value = true
    await window.ethereum.request({method: 'eth_requestAccounts'})
    const provider = new ethers.providers.Web3Provider(window.ethereum)
    const signer = provider.getSigner()
    const contract = new ethers.Contract(CONTRACT_ADDRESS, CONTRACT_ABI, signer)

    const tx = await contract.setReceiver(contractInputAddress.value)

    // 后台轮询回执
    const receipt = await provider.waitForTransaction(tx.hash, 1, 60000) // 最多等待60秒
    if (receipt && receipt.status === 1) {
      console.log('交易完成！')
      // 更新表格数据
      if (currentRow.value) {
        currentRow.value.ammUsdcReceiver = contractInputAddress.value
      }
    } else {
      console.warn('交易失败或回执未返回')
    }

    closeContractDialog()
  } catch (err) {
    console.error(err)
    ElMessage.error('交易失败: ' + err.message)
  } finally {
    btnLoading.value = false
  }
}

//------
const dialogAutoSaleVisible = ref(false)
const autoSaleInputValue = ref(0)
const currentAutoSaleRow = ref(null)

const callAutoSaleDialog = (row) => {
  currentAutoSaleRow.value = row
  autoSaleInputValue.value = row.ammAutoSalePercent || 0
  dialogAutoSaleVisible.value = true
}

const callAutoSaleWithInput = async () => {
  if (autoSaleInputValue.value < 0 || autoSaleInputValue.value > 100) {
    ElMessage.warning('请输入0-100之间的比例')
    return
  }

  if (!window.ethereum) {
    alert('请安装 MetaMask!')
    return
  }

  try {
    btnLoading.value = true
    await window.ethereum.request({ method: 'eth_requestAccounts' })
    const provider = new ethers.providers.Web3Provider(window.ethereum)
    const signer = provider.getSigner()
    const contract = new ethers.Contract(CONTRACT_ADDRESS, CONTRACT_ABI, signer)

    // 调用你的方法 updateSellPercentage
    const tx = await contract.updateSellPercentage(autoSaleInputValue.value)

    const receipt = await provider.waitForTransaction(tx.hash, 1, 60000)
    if (receipt && receipt.status === 1) {
      console.log('交易完成！')
      // ElMessage.success('自动卖出比例设置成功')
      // 更新表格数据
      if (currentAutoSaleRow.value) {
        currentAutoSaleRow.value.ammAutoSalePercent = autoSaleInputValue.value
      }
    } else {
      console.warn('交易失败或回执未返回')
      ElMessage.error('交易失败')
    }

    dialogAutoSaleVisible.value = false
    autoSaleInputValue.value = 0
    currentAutoSaleRow.value = null
  } catch (err) {
    console.error(err)
    ElMessage.error('交易失败: ' + err.message)
  } finally {
    btnLoading.value = false
  }
}



</script>

<style>

</style>
