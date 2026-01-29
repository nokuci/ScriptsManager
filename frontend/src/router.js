import { createRouter, createWebHistory } from 'vue-router'
import Home from './components/Home.vue'
import ApiDbCheck from './components/ApiDbCheck.vue'
import FileConverter from './components/FileConverter.vue'
import CsvToXlsx from './components/CsvToXlsx.vue'
import XlsxToCsv from './components/XlsxToCsv.vue'
import BatchCsvToXlsx from './components/BatchCsvToXlsx.vue'
import MergeCsv from './components/MergeCsv.vue'
import TimezoneConverter from './components/TimezoneConverter.vue'
import ExchangeRateCalculator from './components/ExchangeRateCalculator.vue'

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
    path: '/file-converter/timezone-converter',
    name: 'TimezoneConverter',
    component: TimezoneConverter
  },
  {
    path: '/exchange-rate-calculator',
    name: 'ExchangeRateCalculator',
    component: ExchangeRateCalculator
  }
]

const router = createRouter({
  history: createWebHistory(),
  routes
})

export default router
