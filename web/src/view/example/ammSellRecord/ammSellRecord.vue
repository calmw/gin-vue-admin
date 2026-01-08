
<template>
  <div>
    <div class="gva-search-box">
      <el-form ref="elSearchFormRef" :inline="true" :model="searchInfo" class="demo-form-inline" @keyup.enter="onSubmit">

        <template v-if="showAllQuery">
          <!-- 将需要控制显示状态的查询条件添加到此范围内 -->
        </template>

        <el-form-item>
          <el-button type="primary" icon="search" @click="onSubmit">查询</el-button>
          <el-button icon="refresh" @click="onReset">重置</el-button>
          <el-button link type="primary" icon="arrow-down" @click="showAllQuery=true" v-if="!showAllQuery">展开</el-button>
          <el-button link type="primary" icon="arrow-up" @click="showAllQuery=false" v-else>收起</el-button>
        </el-form-item>
      </el-form>
    </div>
    <div class="gva-table-box">
        <div class="gva-btn-list">
            <el-button  type="primary" icon="plus" @click="openDialog()">新增</el-button>
            <el-button  icon="delete" style="margin-left: 10px;" :disabled="!multipleSelection.length" @click="onDelete">删除</el-button>
            
        </div>
        <el-table
        ref="multipleTable"
        style="width: 100%"
        tooltip-effect="dark"
        :data="tableData"
        row-key="id"
        @selection-change="handleSelectionChange"
        >
        <el-table-column type="selection" width="55" />
        
            <el-table-column align="left" label="主键ID" prop="id" width="120" />

<!--            <el-table-column align="left" label="周期ID" prop="cycleId" width="200" />-->

<!--            <el-table-column align="left" label="关联的AMM配置ID" prop="ammConfigId" width="200" />-->

            <el-table-column align="left" label="入金量" prop="totalTokenIn" width="120" />

<!--            <el-table-column align="left" label="卖出比例" prop="sellRatio" width="120" />-->

            <el-table-column align="left" label="卖出量" prop="tokenAmountToSell" width="120" />

            <el-table-column align="left" label="收入" prop="usdcReceived" width="200" />

            <el-table-column align="left" label="hash" prop="transactionHash" width="600" />

<!--            <el-table-column align="left" label="卖出状态" prop="sellStatus" width="120" />-->

<!--            <el-table-column align="left" label="合约是否开启" prop="contractEnabled" width="120">-->
<!--    <template #default="scope">{{ formatBoolean(scope.row.contractEnabled) }}</template>-->
<!--</el-table-column>-->
            <el-table-column align="left" label="错误信息" prop="errorMessage" width="400" />

<!--            <el-table-column align="left" label="消耗的gas" prop="gasUsed" width="120" />-->

<!--            <el-table-column align="left" label="gas价格(wei)" prop="gasPrice" width="120" />-->

<!--            <el-table-column align="left" label="执行时间" prop="executedAt" width="180">-->
<!--   <template #default="scope">{{ formatDate(scope.row.executedAt) }}</template>-->
<!--</el-table-column>-->
            <el-table-column align="left" label="创建时间" prop="createdAt" width="180">
   <template #default="scope">{{ formatDate(scope.row.createdAt) }}</template>
</el-table-column>
            <el-table-column align="left" label="更新时间" prop="updatedAt" width="180">
   <template #default="scope">{{ formatDate(scope.row.updatedAt) }}</template>
</el-table-column>
<!--            <el-table-column align="left" label="是否删除（软删除）" prop="isDeleted" width="120">-->
<!--    <template #default="scope">{{ formatBoolean(scope.row.isDeleted) }}</template>-->
<!--</el-table-column>-->
        <el-table-column align="left" label="操作" fixed="right" :min-width="appStore.operateMinWith">
            <template #default="scope">
            <el-button  type="primary" link class="table-button" @click="getDetails(scope.row)"><el-icon style="margin-right: 5px"><InfoFilled /></el-icon>查看</el-button>
            <el-button  type="primary" link icon="edit" class="table-button" @click="updateAmmSellRecordFunc(scope.row)">编辑</el-button>
            <el-button   type="primary" link icon="delete" @click="deleteRow(scope.row)">删除</el-button>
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
    <el-drawer destroy-on-close :size="appStore.drawerSize" v-model="dialogFormVisible" :show-close="false" :before-close="closeDialog">
       <template #header>
              <div class="flex justify-between items-center">
                <span class="text-lg">{{type==='create'?'新增':'编辑'}}</span>
                <div>
                  <el-button :loading="btnLoading" type="primary" @click="enterDialog">确 定</el-button>
                  <el-button @click="closeDialog">取 消</el-button>
                </div>
              </div>
            </template>

          <el-form :model="formData" label-position="top" ref="elFormRef" :rules="rule" label-width="80px">
            <el-form-item label="主键ID:" prop="id">
    <el-input v-model.number="formData.id" :clearable="true" placeholder="请输入主键ID" />
</el-form-item>
            <el-form-item label="周期ID:" prop="cycleId">
    <el-input v-model="formData.cycleId" :clearable="true" placeholder="请输入周期ID" />
</el-form-item>
            <el-form-item label="关联的AMM配置ID:" prop="ammConfigId">
    <el-input v-model.number="formData.ammConfigId" :clearable="true" placeholder="请输入关联的AMM配置ID" />
</el-form-item>
            <el-form-item label="入金token总数:" prop="totalTokenIn">
    <el-input-number v-model="formData.totalTokenIn" style="width:100%" :precision="2" :clearable="true" />
</el-form-item>
            <el-form-item label="执行时从合约读取的卖出比例:" prop="sellRatio">
    <el-input-number v-model="formData.sellRatio" style="width:100%" :precision="2" :clearable="true" />
</el-form-item>
            <el-form-item label="计划卖出token数量:" prop="tokenAmountToSell">
    <el-input-number v-model="formData.tokenAmountToSell" style="width:100%" :precision="2" :clearable="true" />
</el-form-item>
            <el-form-item label="实际收到的USDC数量:" prop="usdcReceived">
    <el-input-number v-model="formData.usdcReceived" style="width:100%" :precision="2" :clearable="true" />
</el-form-item>
            <el-form-item label="卖出交易hash:" prop="transactionHash">
    <el-input v-model="formData.transactionHash" :clearable="true" placeholder="请输入卖出交易hash" />
</el-form-item>
            <el-form-item label="卖出状态: pending/processing/success/failed:" prop="sellStatus">
    <el-input v-model="formData.sellStatus" :clearable="true" placeholder="请输入卖出状态: pending/processing/success/failed" />
</el-form-item>
            <el-form-item label="执行时合约是否开启:" prop="contractEnabled">
    <el-switch v-model="formData.contractEnabled" active-color="#13ce66" inactive-color="#ff4949" active-text="是" inactive-text="否" clearable ></el-switch>
</el-form-item>
            <el-form-item label="错误信息:" prop="errorMessage">
    <el-input v-model="formData.errorMessage" :clearable="true" placeholder="请输入错误信息" />
</el-form-item>
            <el-form-item label="消耗的gas:" prop="gasUsed">
    <el-input v-model.number="formData.gasUsed" :clearable="true" placeholder="请输入消耗的gas" />
</el-form-item>
            <el-form-item label="gas价格(wei):" prop="gasPrice">
    <el-input-number v-model="formData.gasPrice" style="width:100%" :precision="2" :clearable="true" />
</el-form-item>
            <el-form-item label="执行时间:" prop="executedAt">
    <el-date-picker v-model="formData.executedAt" type="date" style="width:100%" placeholder="选择日期" :clearable="true" />
</el-form-item>
            <el-form-item label="创建时间:" prop="createdAt">
    <el-date-picker v-model="formData.createdAt" type="date" style="width:100%" placeholder="选择日期" :clearable="true" />
</el-form-item>
            <el-form-item label="更新时间:" prop="updatedAt">
    <el-date-picker v-model="formData.updatedAt" type="date" style="width:100%" placeholder="选择日期" :clearable="true" />
</el-form-item>
            <el-form-item label="是否删除（软删除）:" prop="isDeleted">
    <el-switch v-model="formData.isDeleted" active-color="#13ce66" inactive-color="#ff4949" active-text="是" inactive-text="否" clearable ></el-switch>
</el-form-item>
          </el-form>
    </el-drawer>

    <el-drawer destroy-on-close :size="appStore.drawerSize" v-model="detailShow" :show-close="true" :before-close="closeDetailShow" title="查看">
            <el-descriptions :column="1" border>
                    <el-descriptions-item label="主键ID">
    {{ detailForm.id }}
</el-descriptions-item>
                    <el-descriptions-item label="周期ID">
    {{ detailForm.cycleId }}
</el-descriptions-item>
                    <el-descriptions-item label="关联的AMM配置ID">
    {{ detailForm.ammConfigId }}
</el-descriptions-item>
                    <el-descriptions-item label="入金token总数">
    {{ detailForm.totalTokenIn }}
</el-descriptions-item>
                    <el-descriptions-item label="执行时从合约读取的卖出比例">
    {{ detailForm.sellRatio }}
</el-descriptions-item>
                    <el-descriptions-item label="计划卖出token数量">
    {{ detailForm.tokenAmountToSell }}
</el-descriptions-item>
                    <el-descriptions-item label="实际收到的USDC数量">
    {{ detailForm.usdcReceived }}
</el-descriptions-item>
                    <el-descriptions-item label="卖出交易hash">
    {{ detailForm.transactionHash }}
</el-descriptions-item>
                    <el-descriptions-item label="卖出状态: pending/processing/success/failed">
    {{ detailForm.sellStatus }}
</el-descriptions-item>
                    <el-descriptions-item label="执行时合约是否开启">
    {{ detailForm.contractEnabled }}
</el-descriptions-item>
                    <el-descriptions-item label="错误信息">
    {{ detailForm.errorMessage }}
</el-descriptions-item>
                    <el-descriptions-item label="消耗的gas">
    {{ detailForm.gasUsed }}
</el-descriptions-item>
                    <el-descriptions-item label="gas价格(wei)">
    {{ detailForm.gasPrice }}
</el-descriptions-item>
                    <el-descriptions-item label="执行时间">
    {{ detailForm.executedAt }}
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
</template>

<script setup>
import {
  createAmmSellRecord,
  deleteAmmSellRecord,
  deleteAmmSellRecordByIds,
  updateAmmSellRecord,
  findAmmSellRecord,
  getAmmSellRecordList
} from '@/api/example/ammSellRecord'

// 全量引入格式化工具 请按需保留
import { getDictFunc, formatDate, formatBoolean, filterDict ,filterDataSource, returnArrImg, onDownloadFile } from '@/utils/format'
import { ElMessage, ElMessageBox } from 'element-plus'
import { ref, reactive } from 'vue'
import { useAppStore } from "@/pinia"




defineOptions({
    name: 'AmmSellRecord'
})

// 提交按钮loading
const btnLoading = ref(false)
const appStore = useAppStore()

// 控制更多查询条件显示/隐藏状态
const showAllQuery = ref(false)

// 自动化生成的字典（可能为空）以及字段
const formData = ref({
            id: undefined,
            cycleId: '',
            ammConfigId: undefined,
            totalTokenIn: 0,
            sellRatio: 0,
            tokenAmountToSell: 0,
            usdcReceived: 0,
            transactionHash: '',
            sellStatus: '',
            contractEnabled: false,
            errorMessage: '',
            gasUsed: undefined,
            gasPrice: 0,
            executedAt: new Date(),
            createdAt: new Date(),
            updatedAt: new Date(),
            isDeleted: false,
        })



// 验证规则
const rule = reactive({
})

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
  elSearchFormRef.value?.validate(async(valid) => {
    if (!valid) return
    page.value = 1
    if (searchInfo.value.contractEnabled === ""){
        searchInfo.value.contractEnabled=null
    }
    if (searchInfo.value.isDeleted === ""){
        searchInfo.value.isDeleted=null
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
const getTableData = async() => {
  const table = await getAmmSellRecordList({ page: page.value, pageSize: pageSize.value, ...searchInfo.value })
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
const setOptions = async () =>{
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
            deleteAmmSellRecordFunc(row)
        })
    }

// 多选删除
const onDelete = async() => {
  ElMessageBox.confirm('确定要删除吗?', '提示', {
    confirmButtonText: '确定',
    cancelButtonText: '取消',
    type: 'warning'
  }).then(async() => {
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
      const res = await deleteAmmSellRecordByIds({ ids })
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
const updateAmmSellRecordFunc = async(row) => {
    const res = await findAmmSellRecord({ id: row.id })
    type.value = 'update'
    if (res.code === 0) {
        formData.value = res.data
        dialogFormVisible.value = true
    }
}


// 删除行
const deleteAmmSellRecordFunc = async (row) => {
    const res = await deleteAmmSellRecord({ id: row.id })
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
        cycleId: '',
        ammConfigId: undefined,
        totalTokenIn: 0,
        sellRatio: 0,
        tokenAmountToSell: 0,
        usdcReceived: 0,
        transactionHash: '',
        sellStatus: '',
        contractEnabled: false,
        errorMessage: '',
        gasUsed: undefined,
        gasPrice: 0,
        executedAt: new Date(),
        createdAt: new Date(),
        updatedAt: new Date(),
        isDeleted: false,
        }
}
// 弹窗确定
const enterDialog = async () => {
     btnLoading.value = true
     elFormRef.value?.validate( async (valid) => {
             if (!valid) return btnLoading.value = false
              let res
              switch (type.value) {
                case 'create':
                  res = await createAmmSellRecord(formData.value)
                  break
                case 'update':
                  res = await updateAmmSellRecord(formData.value)
                  break
                default:
                  res = await createAmmSellRecord(formData.value)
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
  const res = await findAmmSellRecord({ id: row.id })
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


</script>

<style>

</style>
