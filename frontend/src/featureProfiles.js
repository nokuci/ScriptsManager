/**
 * 分权限打包：角色 → 功能列表、功能元数据（用于首页卡片与路由）
 * 构建时通过 VITE_APP_PROFILE 指定角色键，未设置则视为 default
 */

/** 角色键 → 该角色可用的功能键列表 */
export const PROFILE_FEATURES = {
  default: [
    'api_db_check',
    'file_converter',
    'exchange_rate',
    'transaction_statistics',
    'chart_analysis',
    'anomaly_detection',
    'fb_consumption_calc'
  ],
  account_center: [
    'fb_consumption_calc'
  ]
}

/** 功能键 → 首页卡片展示信息（仅顶层入口，子路由不单独成卡） */
export const FEATURE_META = {
  api_db_check: {
    path: '/api-db-check',
    name: '核对API-DB交易数据',
    icon: '📊',
    desc: '对比API和数据库的交易数据，进行全连接并生成核对结果'
  },
  file_converter: {
    path: '/file-converter',
    name: '文件转换',
    icon: '🔄',
    desc: '支持CSV和XLSX格式之间的转换，以及批量转换和文件合并'
  },
  exchange_rate: {
    path: '/exchange-rate-calculator',
    name: '汇率计算',
    icon: '💰',
    desc: '根据交易时间和货币，计算实汇金额和汇率差'
  },
  transaction_statistics: {
    path: '/transaction-statistics',
    name: '交易统计',
    icon: '📈',
    desc: '按类型和金额范围统计交易记录，支持多维度分组分析'
  },
  chart_analysis: {
    path: '/chart-analysis',
    name: '数据分析',
    icon: '📊',
    desc: '统计退款率、失败率、异常交易率等指标的分布情况，使用饼图展示'
  },
  anomaly_detection: {
    path: '/anomaly-detection',
    name: '异常交易判断',
    icon: '⚠️',
    desc: '根据时间间隔识别连续发生的异常交易，支持按卡号或类型分组'
  },
  fb_consumption_calc: {
    path: '/fb-consumption-calc',
    name: 'FB消耗计算',
    icon: '📉',
    desc: '账户中心：上传消耗表、原始表、账户状态表，选择子表并读取表头'
  }
}

/** 当前构建的角色键 */
const currentProfile = (typeof import.meta !== 'undefined' && import.meta.env && import.meta.env.VITE_APP_PROFILE) || 'default'

/** 当前角色下启用的功能键列表 */
export function getEnabledFeatures() {
  const list = PROFILE_FEATURES[currentProfile]
  return list != null ? list : PROFILE_FEATURES.default
}
