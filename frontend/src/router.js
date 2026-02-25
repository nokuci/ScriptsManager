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
import NotFound from './components/NotFound.vue'
import { getEnabledFeatures } from './featureProfiles.js'

const enabledSet = new Set(getEnabledFeatures())

const allRoutesWithFeature = [
  { path: '/', name: 'Home', component: Home, featureId: null },
  { path: '/api-db-check', name: 'ApiDbCheck', component: ApiDbCheck, featureId: 'api_db_check' },
  { path: '/file-converter', name: 'FileConverter', component: FileConverter, featureId: 'file_converter' },
  { path: '/file-converter/csv-to-xlsx', name: 'CsvToXlsx', component: CsvToXlsx, featureId: 'file_converter' },
  { path: '/file-converter/xlsx-to-csv', name: 'XlsxToCsv', component: XlsxToCsv, featureId: 'file_converter' },
  { path: '/file-converter/batch-csv-to-xlsx', name: 'BatchCsvToXlsx', component: BatchCsvToXlsx, featureId: 'file_converter' },
  { path: '/file-converter/merge-csv', name: 'MergeCsv', component: MergeCsv, featureId: 'file_converter' },
  { path: '/file-converter/merge-files-by-column', name: 'MergeFilesByColumn', component: MergeFilesByColumn, featureId: 'file_converter' },
  { path: '/file-converter/timezone-converter', name: 'TimezoneConverter', component: TimezoneConverter, featureId: 'file_converter' },
  { path: '/exchange-rate-calculator', name: 'ExchangeRateCalculator', component: ExchangeRateCalculator, featureId: 'exchange_rate' },
  { path: '/transaction-statistics', name: 'TransactionStatistics', component: TransactionStatistics, featureId: 'transaction_statistics' },
  { path: '/chart-analysis', name: 'ChartAnalysis', component: ChartAnalysis, featureId: 'chart_analysis' },
  { path: '/anomaly-detection', name: 'AnomalyDetection', component: AnomalyDetection, featureId: 'anomaly_detection' },
  { path: '/fb-consumption-calc', name: 'FbConsumptionCalc', component: FbConsumptionCalc, featureId: 'fb_consumption_calc' },
  { path: '/:pathMatch(.*)*', name: 'NotFound', component: NotFound, featureId: null }
]

const routes = allRoutesWithFeature.filter(
  r => r.featureId == null || enabledSet.has(r.featureId)
)

const router = createRouter({
  history: createWebHistory(),
  routes
})

export default router
