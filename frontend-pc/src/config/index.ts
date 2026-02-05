// 应用配置
// 上线后修改这里的配置即可

// PDA端的基础URL
// 开发环境: http://localhost:5174 或 http://192.168.x.x:5174
// 生产环境: 修改为实际的PDA端访问地址，例如 http://your-domain.com:5174 或 http://192.168.1.100:5174
export const PDA_BASE_URL = 'http://120.198.21.5:23302'

// 获取批量入库的完整URL
export function getBatchInboundUrl(boxCodes: string[]): string {
  return `${PDA_BASE_URL}/batch-inbound?codes=${boxCodes.join(',')}`
}
