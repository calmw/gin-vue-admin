
<template>
  <div>
    <div class="gva-form-box">
      <el-form :model="formData" ref="elFormRef" label-position="right" :rules="rule" label-width="80px">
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
        <el-form-item>
          <el-button :loading="btnLoading" type="primary" @click="save">保存</el-button>
          <el-button type="primary" @click="back">返回</el-button>
        </el-form-item>
      </el-form>
    </div>
  </div>
</template>

<script setup>
import {
  createAmmSellRecord,
  updateAmmSellRecord,
  findAmmSellRecord
} from '@/api/example/ammSellRecord'

defineOptions({
    name: 'AmmSellRecordForm'
})

// 自动获取字典
import { getDictFunc } from '@/utils/format'
import { useRoute, useRouter } from "vue-router"
import { ElMessage } from 'element-plus'
import { ref, reactive } from 'vue'


const route = useRoute()
const router = useRouter()

// 提交按钮loading
const btnLoading = ref(false)

const type = ref('')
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

// 初始化方法
const init = async () => {
 // 建议通过url传参获取目标数据ID 调用 find方法进行查询数据操作 从而决定本页面是create还是update 以下为id作为url参数示例
    if (route.query.id) {
      const res = await findAmmSellRecord({ ID: route.query.id })
      if (res.code === 0) {
        formData.value = res.data
        type.value = 'update'
      }
    } else {
      type.value = 'create'
    }
}

init()
// 保存按钮
const save = async() => {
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
           }
       })
}

// 返回按钮
const back = () => {
    router.go(-1)
}

</script>

<style>
</style>
