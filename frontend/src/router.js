import { createRouter, createWebHistory } from 'vue-router'
import Home from './components/Home.vue'
import ApiDbCheck from './components/ApiDbCheck.vue'
import FileConverter from './components/FileConverter.vue'
import CsvToXlsx from './components/CsvToXlsx.vue'
import XlsxToCsv from './components/XlsxToCsv.vue'
import BatchCsvToXlsx from './components/BatchCsvToXlsx.vue'
import MergeCsv from './components/MergeCsv.vue'
import MergeFilesByColumn from './components/MergeFilesByColumn.vue'
import TimezoneConverter from './components/TimezoneConverter.vue'
import ExchangeRateCalculator from './components/ExchangeRateCalculator.vue'
import TransactionStatistics from './components/TransactionStatistics.vue'
import ChartAnalysis from './components/ChartAnalysis.vue'
import AnomalyDetection from './components/AnomalyDetection.vue'
import FbConsumptionCalc from './components/FbConsumptionCalc.vue'

const routes = [
  {
    path: '/',
    name: 'Home',
    component: Home
  },
  {
    path: '/api-db-check',
    name: 'ApiDbCheck',
    component: ApiDbCheck
  },
  {
    path: '/file-converter',
    name: 'FileConverter',
    component: FileConverter
  },
  {
    path: '/file-converter/csv-to-xlsx',
    name: 'CsvToXlsx',
    component: CsvToXlsx
  },
  {
    path: '/file-converter/xlsx-to-csv',
    name: 'XlsxToCsv',
    component: XlsxToCsv
  },
  {
    path: '/file-converter/batch-csv-to-xlsx',
    name: 'BatchCsvToXlsx',
    component: BatchCsvToXlsx
  },
  {
    path: '/file-converter/merge-csv',
    name: 'MergeCsv',
    component: MergeCsv
  },
  {
    path: '/file-converter/merge-files-by-column',
    name: 'MergeFilesByColumn',
    component: MergeFilesByColumn
  },
  {
    path: '/file-converter/timezone-converter',
    name: 'TimezoneConverter',
    component: TimezoneConverter
  },
  {
    path: '/exchange-rate-calculator',
    name: 'ExchangeRateCalculator',
    component: ExchangeRateCalculator
  },
  {
    path: '/transaction-statistics',
    name: 'TransactionStatistics',
    component: TransactionStatistics
  },
  {
    path: '/chart-analysis',
    name: 'ChartAnalysis',
    component: ChartAnalysis
  },
  {
    path: '/anomaly-detection',
    name: 'AnomalyDetection',
    component: AnomalyDetection
  },
  {
    path: '/fb-consumption-calc',
    name: 'FbConsumptionCalc',
    component: FbConsumptionCalc
  }
]

const router = createRouter({
  history: createWebHistory(),
  routes
})

export default router
