# 设计文档

## 概述

本设计文档描述成品仓储管理系统（WMS）的技术架构和实现方案。系统采用前后端分离架构，后端使用 Go + Gin 框架，数据库使用 MySQL，前端使用 Vue3 + TypeScript。系统支持 PC 端管理和 PDA 移动端扫码操作。

### 技术栈

- **后端**: Go 1.21+, Gin, GORM, JWT, Redis
- **数据库**: MySQL 8.0+
- **前端 PC**: Vue3, TypeScript, Element Plus, Axios, Pinia
- **前端 PDA**: Vue3, TypeScript, Vant, 支持 PWA 离线模式
- **条码**: 支持 Code128（一维码）和 QR Code（二维码）

## 架构设计

### 系统架构图

```mermaid
graph TB
    subgraph 客户端
        PC[PC 管理端<br/>Vue3 + Element Plus]
        PDA[PDA 移动端<br/>Vue3 + Vant + PWA]
    end
    
    subgraph 后端服务
        API[Gin API Server]
        Auth[JWT 认证中间件]
        Cache[Redis 缓存]
    end
    
    subgraph 数据层
        DB[(MySQL 数据库)]
    end
    
    PC --> API
    PDA --> API
    API --> Auth
    API --> Cache
    API --> DB
```

### 后端分层架构

```
├── cmd/                    # 应用入口
├── internal/
│   ├── handler/           # HTTP 处理器（Controller 层）
│   ├── service/           # 业务逻辑层
│   ├── repository/        # 数据访问层
│   ├── model/             # 数据模型
│   ├── middleware/        # 中间件
│   └── pkg/               # 公共工具包
├── api/                   # API 路由定义
└── config/                # 配置文件
```

### 前端项目结构

```
├── src/
│   ├── api/               # API 接口封装
│   ├── components/        # 公共组件
│   ├── views/             # 页面视图
│   ├── stores/            # Pinia 状态管理
│   ├── router/            # 路由配置
│   ├── utils/             # 工具函数
│   └── types/             # TypeScript 类型定义
```

## 组件和接口

### 核心模块划分

```mermaid
graph LR
    subgraph 基础数据
        A1[成品管理]
        A2[仓库管理]
        A3[库位管理]
        A4[客户管理]
    end
    
    subgraph 业务流程
        B1[销售订单]
        B2[入库管理]
        B3[出库管理]
        B4[库存管理]
    end
    
    subgraph 辅助功能
        C1[条码管理]
        C2[报表统计]
        C3[异常处理]
    end
    
    subgraph 系统管理
        D1[用户管理]
        D2[角色权限]
        D3[操作日志]
    end
```

### API 接口设计

#### 认证接口
| 方法 | 路径 | 描述 |
|------|------|------|
| POST | /api/auth/login | 用户登录 |
| POST | /api/auth/logout | 用户登出 |
| PUT | /api/auth/password | 修改密码 |

#### 基础数据接口
| 方法 | 路径 | 描述 |
|------|------|------|
| GET/POST | /api/products | 成品列表/创建 |
| GET/PUT/DELETE | /api/products/:id | 成品详情/更新/删除 |
| GET/POST | /api/warehouses | 仓库列表/创建 |
| GET/POST | /api/locations | 库位列表/创建 |
| GET/POST | /api/customers | 客户列表/创建 |

#### 业务接口
| 方法 | 路径 | 描述 |
|------|------|------|
| GET/POST | /api/sales-orders | 销售订单列表/创建 |
| GET/POST | /api/inbound-orders | 入库单列表/创建 |
| POST | /api/inbound-orders/:id/confirm | 确认入库单 |
| GET/POST | /api/outbound-orders | 出库单列表/创建 |
| POST | /api/outbound-orders/:id/complete | 完成出库单 |

#### PDA 扫码接口
| 方法 | 路径 | 描述 |
|------|------|------|
| POST | /api/pda/scan | 扫码解析 |
| POST | /api/pda/putaway | 扫码上架 |
| POST | /api/pda/pick | 扫码拣货 |
| POST | /api/pda/inventory | 扫码盘点 |
| POST | /api/pda/transfer | 扫码调拨 |
| POST | /api/pda/split | 扫码拆箱 |
| POST | /api/pda/sync | 离线数据同步 |
| POST | /api/pda/direct-ship | 预分配直发出库 |

#### 预分配直发接口
| 方法 | 路径 | 描述 |
|------|------|------|
| POST | /api/labels/pre-allocate | 打印预分配标签 |
| GET | /api/box-codes/pre-allocated | 查询预分配箱码列表 |
| PUT | /api/box-codes/:code/cancel-pre-allocate | 取消预分配 |

#### 箱码接口
| 方法 | 路径 | 描述 |
|------|------|------|
| GET | /api/box-codes/:code | 箱码详情 |
| GET | /api/box-codes/:code/trace | 箱码追溯 |
| PUT | /api/box-codes/:code/quality | 修改质量状态 |
| PUT | /api/box-codes/:code/freeze | 冻结/解冻 |

## 数据模型

### ER 图

```mermaid
erDiagram
    Product ||--o{ BoxCode : has
    Product ||--o{ SalesOrderItem : contains
    Product ||--o{ InboundOrderItem : contains
    
    Warehouse ||--o{ Location : contains
    Location ||--o{ BoxCode : stores
    
    Customer ||--o{ SalesOrder : places
    SalesOrder ||--o{ SalesOrderItem : contains
    SalesOrder ||--o{ OutboundOrder : generates
    
    InboundOrder ||--o{ InboundOrderItem : contains
    InboundOrderItem ||--o{ BoxCode : generates
    
    OutboundOrder ||--o{ OutboundOrderItem : contains
    OutboundOrderItem ||--o{ PickRecord : has
    
    BoxCode ||--o{ BoxCodeTrace : has
    BoxCode ||--o{ PickRecord : picked
    
    User ||--o{ Role : has
    Role ||--o{ Permission : has
```

### 核心数据表设计

#### 审计字段规范

所有业务数据表都包含以下审计字段，用于操作追溯：

| 字段 | 类型 | 说明 |
|------|------|------|
| created_by | bigint | 创建人ID，关联 users 表 |
| created_at | datetime | 创建时间 |
| updated_by | bigint | 最后修改人ID，关联 users 表 |
| updated_at | datetime | 最后修改时间 |

**自动填充规则：**
- 创建记录时：`created_by` 和 `updated_by` 都设为当前登录用户ID
- 修改记录时：只更新 `updated_by` 为当前登录用户ID
- 通过 GORM 的 Hooks 或中间件自动注入用户ID

#### 成品表 (products)
| 字段 | 类型 | 说明 |
|------|------|------|
| id | bigint | 主键 |
| code | varchar(50) | 成品编码（唯一） |
| name | varchar(100) | 成品名称 |
| spec | varchar(100) | 规格 |
| unit | varchar(20) | 单位 |
| barcode | varchar(50) | 条码 |
| shelf_life_days | int | 保质期天数 |
| warning_days | int | 临期预警天数 |
| min_stock | int | 安全库存下限 |
| max_stock | int | 安全库存上限 |
| status | tinyint | 状态：1启用 0禁用 |
| created_by | bigint | 创建人ID |
| created_at | datetime | 创建时间 |
| updated_by | bigint | 最后修改人ID |
| updated_at | datetime | 更新时间 |

#### 仓库表 (warehouses)
| 字段 | 类型 | 说明 |
|------|------|------|
| id | bigint | 主键 |
| code | varchar(50) | 仓库编码（唯一） |
| name | varchar(100) | 仓库名称 |
| address | varchar(200) | 地址 |
| manager | varchar(50) | 负责人 |
| status | tinyint | 状态：1启用 0禁用 |
| created_by | bigint | 创建人ID |
| created_at | datetime | 创建时间 |
| updated_by | bigint | 最后修改人ID |
| updated_at | datetime | 更新时间 |

#### 库位表 (locations)
| 字段 | 类型 | 说明 |
|------|------|------|
| id | bigint | 主键 |
| warehouse_id | bigint | 所属仓库ID |
| code | varchar(50) | 库位编码（区域-排-货架-层） |
| zone | varchar(10) | 区域 |
| row | varchar(10) | 排号 |
| shelf | varchar(10) | 货架号 |
| level | varchar(10) | 层号 |
| barcode | varchar(100) | 层条码 |
| status | tinyint | 状态：1启用 0禁用 |
| created_by | bigint | 创建人ID |
| created_at | datetime | 创建时间 |
| updated_by | bigint | 最后修改人ID |
| updated_at | datetime | 更新时间 |

#### 箱码表 (box_codes)
| 字段 | 类型 | 说明 |
|------|------|------|
| id | bigint | 主键 |
| code | varchar(100) | 箱码（唯一） |
| product_id | bigint | 成品ID |
| batch_no | varchar(50) | 批次号 |
| quantity | int | 当前数量 |
| initial_quantity | int | 初始数量 |
| location_id | bigint | 当前库位ID |
| inbound_order_id | bigint | 入库单ID |
| production_date | date | 生产日期 |
| expiry_date | date | 过期日期 |
| status | varchar(20) | 状态：pending_putaway/on_shelf/picked/scrapped/split |
| quality_status | varchar(20) | 质量状态：good/defective/pending_check |
| is_frozen | tinyint | 是否冻结：1是 0否 |
| parent_box_code | varchar(100) | 父箱码（拆箱来源） |
| is_pre_allocated | tinyint | 是否预分配：1是 0否 |
| sales_order_id | bigint | 预分配销售订单ID |
| sales_order_item_id | bigint | 预分配销售订单明细ID |
| created_by | bigint | 创建人ID |
| created_at | datetime | 创建时间 |
| updated_by | bigint | 最后修改人ID |
| updated_at | datetime | 更新时间 |

#### 箱码流转记录表 (box_code_traces)
| 字段 | 类型 | 说明 |
|------|------|------|
| id | bigint | 主键 |
| box_code | varchar(100) | 箱码 |
| action | varchar(50) | 操作类型 |
| from_location_id | bigint | 源库位ID |
| to_location_id | bigint | 目标库位ID |
| quantity_change | int | 数量变化 |
| related_order_no | varchar(50) | 关联单号 |
| operator_id | bigint | 操作人ID |
| remark | varchar(200) | 备注 |
| created_at | datetime | 操作时间 |

#### 入库单表 (inbound_orders)
| 字段 | 类型 | 说明 |
|------|------|------|
| id | bigint | 主键 |
| order_no | varchar(50) | 入库单号（唯一） |
| type | varchar(20) | 入库类型：production/return/direct_ship |
| related_order_no | varchar(50) | 关联单号（退货入库时） |
| return_reason | varchar(200) | 退货原因 |
| status | varchar(20) | 状态：draft/confirmed |
| operator_id | bigint | 操作人ID |
| order_date | date | 入库日期 |
| created_by | bigint | 创建人ID |
| created_at | datetime | 创建时间 |
| updated_by | bigint | 最后修改人ID |
| updated_at | datetime | 更新时间 |

**入库类型说明：**
- `production`: 生产入库 - 正常生产入库流程
- `return`: 退货入库 - 客户退货入库
- `direct_ship`: 生产直发 - 预分配直发自动生成的入库单

#### 入库单明细表 (inbound_order_items)
| 字段 | 类型 | 说明 |
|------|------|------|
| id | bigint | 主键 |
| inbound_order_id | bigint | 入库单ID |
| product_id | bigint | 成品ID |
| box_count | int | 箱数 |
| quantity_per_box | int | 每箱数量 |
| total_quantity | int | 总数量 |
| batch_no | varchar(50) | 批次号 |
| production_date | date | 生产日期 |
| created_by | bigint | 创建人ID |
| created_at | datetime | 创建时间 |

#### 销售订单表 (sales_orders)
| 字段 | 类型 | 说明 |
|------|------|------|
| id | bigint | 主键 |
| order_no | varchar(50) | 订单号（唯一） |
| customer_id | bigint | 客户ID |
| status | varchar(20) | 状态：pending/partial/completed/cancelled |
| total_amount | decimal(12,2) | 订单金额 |
| remark | varchar(200) | 备注 |
| order_date | date | 订单日期 |
| created_by | bigint | 创建人ID |
| created_at | datetime | 创建时间 |
| updated_by | bigint | 最后修改人ID |
| updated_at | datetime | 更新时间 |

#### 出库单表 (outbound_orders)
| 字段 | 类型 | 说明 |
|------|------|------|
| id | bigint | 主键 |
| order_no | varchar(50) | 出库单号（唯一） |
| sales_order_id | bigint | 销售订单ID |
| status | varchar(20) | 状态：pending/picking/completed |
| operator_id | bigint | 操作人ID |
| order_date | date | 出库日期 |
| created_by | bigint | 创建人ID |
| created_at | datetime | 创建时间 |
| updated_by | bigint | 最后修改人ID |
| updated_at | datetime | 更新时间 |

#### 拣货记录表 (pick_records)
| 字段 | 类型 | 说明 |
|------|------|------|
| id | bigint | 主键 |
| outbound_order_id | bigint | 出库单ID |
| outbound_item_id | bigint | 出库明细ID |
| box_code | varchar(100) | 箱码 |
| location_id | bigint | 库位ID |
| quantity | int | 拣货数量 |
| operator_id | bigint | 操作人ID |
| picked_at | datetime | 拣货时间 |

#### 异常单表 (exceptions)
| 字段 | 类型 | 说明 |
|------|------|------|
| id | bigint | 主键 |
| exception_no | varchar(50) | 异常单号 |
| type | varchar(20) | 异常类型：box_code/location |
| box_code | varchar(100) | 相关箱码 |
| location_id | bigint | 相关库位ID |
| description | varchar(500) | 异常描述 |
| images | text | 图片URL列表（JSON） |
| status | varchar(20) | 状态：pending/processing/resolved |
| resolution | varchar(500) | 处理结果 |
| reporter_id | bigint | 上报人ID |
| handler_id | bigint | 处理人ID |
| created_at | datetime | 创建时间 |
| resolved_at | datetime | 处理时间 |


### 库存视图设计

为了支持多维度库存查询，设计库存汇总视图：

```sql
-- 库位库存汇总视图
CREATE VIEW v_location_stock AS
SELECT 
    l.id as location_id,
    l.code as location_code,
    l.warehouse_id,
    bc.product_id,
    p.code as product_code,
    p.name as product_name,
    SUM(CASE WHEN bc.is_frozen = 0 AND bc.quality_status = 'good' 
             AND bc.status = 'on_shelf' THEN bc.quantity ELSE 0 END) as available_qty,
    SUM(CASE WHEN bc.is_frozen = 1 AND bc.status = 'on_shelf' 
             THEN bc.quantity ELSE 0 END) as frozen_qty,
    SUM(CASE WHEN bc.status = 'on_shelf' THEN bc.quantity ELSE 0 END) as total_qty,
    COUNT(DISTINCT bc.id) as box_count
FROM locations l
LEFT JOIN box_codes bc ON bc.location_id = l.id AND bc.status = 'on_shelf'
LEFT JOIN products p ON p.id = bc.product_id
GROUP BY l.id, bc.product_id;

-- 成品库存汇总视图
CREATE VIEW v_product_stock AS
SELECT 
    p.id as product_id,
    p.code as product_code,
    p.name as product_name,
    p.min_stock,
    p.max_stock,
    SUM(CASE WHEN bc.is_frozen = 0 AND bc.quality_status = 'good' 
             AND bc.status = 'on_shelf' THEN bc.quantity ELSE 0 END) as available_qty,
    SUM(CASE WHEN bc.is_frozen = 1 AND bc.status = 'on_shelf' 
             THEN bc.quantity ELSE 0 END) as frozen_qty,
    SUM(CASE WHEN bc.status = 'on_shelf' THEN bc.quantity ELSE 0 END) as total_qty
FROM products p
LEFT JOIN box_codes bc ON bc.product_id = p.id AND bc.status = 'on_shelf'
GROUP BY p.id;
```

## 核心业务流程

### 入库上架流程

```mermaid
sequenceDiagram
    participant PC as PC端
    participant API as 后端API
    participant DB as 数据库
    participant PDA as PDA端
    
    PC->>API: 创建入库单
    API->>DB: 保存入库单（草稿）
    PC->>API: 确认入库单
    API->>DB: 生成箱码（状态：待上架）
    API-->>PC: 返回箱码列表
    PC->>PC: 打印箱码标签
    
    Note over PDA: 仓库操作员上架
    PDA->>API: 扫描库位层条码
    API-->>PDA: 返回库位信息
    loop 连续扫码上架
        PDA->>API: 扫描箱码
        API->>DB: 更新箱码状态为已上架
        API->>DB: 记录流转日志
        API-->>PDA: 返回上架成功（语音+震动）
    end
```

### 出库拣货流程

```mermaid
sequenceDiagram
    participant PC as PC端
    participant API as 后端API
    participant DB as 数据库
    participant PDA as PDA端
    
    PC->>API: 创建出库单（关联销售订单）
    API->>DB: 生成拣货任务
    API->>API: 按FIFO推荐箱码和库位
    API-->>PC: 返回拣货任务列表
    
    Note over PDA: 仓库操作员拣货
    PDA->>API: 获取拣货任务
    API-->>PDA: 返回任务列表（含推荐路径）
    
    loop 按任务拣货
        PDA->>API: 扫描库位确认
        alt 库位正确
            API-->>PDA: 确认库位
        else 库位错误
            API-->>PDA: 警告提示
        end
        PDA->>API: 扫描箱码拣货
        alt 整箱拣货
            API->>DB: 更新箱码状态为已出库
        else 部分拣货
            API->>DB: 扣减箱码数量
        end
        API->>DB: 记录拣货记录
        API->>DB: 记录流转日志
        API-->>PDA: 返回拣货成功
    end
    
    PDA->>API: 完成拣货
    API->>DB: 更新出库单状态
    API->>DB: 更新销售订单状态
```

### 离线同步流程

```mermaid
sequenceDiagram
    participant PDA as PDA端
    participant Local as 本地存储
    participant API as 后端API
    participant DB as 数据库
    
    Note over PDA: 网络断开
    PDA->>Local: 缓存操作数据
    PDA->>PDA: 显示离线状态
    
    Note over PDA: 网络恢复
    PDA->>API: 提交离线数据
    API->>API: 校验数据有效性
    alt 数据有效
        API->>DB: 批量处理操作
        API-->>PDA: 同步成功
        PDA->>Local: 清除已同步数据
    else 数据冲突
        API-->>PDA: 返回冲突详情
        PDA->>PDA: 提示人工处理
    end
```

### 预分配直发流程

```mermaid
sequenceDiagram
    participant PC as PC端/车间
    participant API as 后端API
    participant DB as 数据库
    participant PDA as PDA端
    
    Note over PC: 车间打印预分配标签
    PC->>API: 请求打印标签（关联销售订单）
    API->>DB: 查询销售订单明细
    API->>DB: 生成箱码（is_pre_allocated=1）
    API->>DB: 关联销售订单ID和明细ID
    API-->>PC: 返回标签数据（含订单信息）
    PC->>PC: 打印预分配标签
    
    Note over PDA: 直发出库扫码
    PDA->>API: 扫描预分配箱码
    API->>DB: 检查箱码预分配状态
    alt 是预分配箱码
        API->>DB: 自动创建入库单（类型：生产直发）
        API->>DB: 自动创建出库单（关联销售订单）
        API->>DB: 更新箱码状态为已出库
        API->>DB: 更新销售订单出库进度
        API->>DB: 记录流转日志
        API-->>PDA: 返回直发出库成功
    else 普通箱码
        API-->>PDA: 提示需要先上架
    end
```

## 箱码编码规则

### 箱码格式
```
{成品编码}-{批次号}-{流水号}
例如：PRD001-20240115-0001
```

### 生成规则
1. 成品编码：取成品表的 code 字段
2. 批次号：入库日期，格式 YYYYMMDD
3. 流水号：当日该成品的入库序号，4位数字，从0001开始

### 条码类型
- 箱码标签：推荐使用 QR Code（二维码），包含完整箱码信息
- 库位层条码：推荐使用 Code128（一维码），包含库位编码

## 先进先出（FIFO）算法

### 出库推荐逻辑
```go
// 获取推荐出库箱码
func GetRecommendedBoxCodes(productID int64, quantity int) []BoxCode {
    // 1. 查询可用箱码（已上架、未冻结、良品、未过期）
    // 2. 优先推荐临期箱码（过期日期 - 当前日期 < 临期预警天数）
    // 3. 按批次号升序排序（先入先出）
    // 4. 同批次按箱码创建时间升序
    // 5. 累计数量直到满足需求
    return boxCodes
}
```

### 拣货路径优化
```go
// 优化拣货路径
func OptimizePickPath(tasks []PickTask) []PickTask {
    // 按库位编码排序，减少行走距离
    // 排序规则：区域 -> 排 -> 货架 -> 层
    sort.Slice(tasks, func(i, j int) bool {
        return tasks[i].LocationCode < tasks[j].LocationCode
    })
    return tasks
}
```


## 错误处理

### HTTP 错误码规范

| 状态码 | 说明 | 使用场景 |
|--------|------|----------|
| 200 | 成功 | 请求成功 |
| 400 | 请求错误 | 参数校验失败 |
| 401 | 未授权 | Token 无效或过期 |
| 403 | 禁止访问 | 无权限访问 |
| 404 | 未找到 | 资源不存在 |
| 409 | 冲突 | 数据冲突（如重复编码） |
| 500 | 服务器错误 | 系统内部错误 |

### 统一响应格式

```json
{
  "code": 200,
  "message": "success",
  "data": {}
}
```

### 错误响应格式

```json
{
  "code": 400,
  "message": "成品编码已存在",
  "data": null
}
```

### 业务错误码

| 错误码 | 说明 |
|--------|------|
| 10001 | 成品编码已存在 |
| 10002 | 成品存在库存，无法删除 |
| 10003 | 仓库编码已存在 |
| 10004 | 仓库存在库位，无法删除 |
| 10005 | 库位编码已存在 |
| 10006 | 库位存在库存，无法删除 |
| 20001 | 箱码不存在 |
| 20002 | 箱码已上架 |
| 20003 | 箱码已出库 |
| 20004 | 箱码已冻结 |
| 20005 | 箱码已过期 |
| 20006 | 箱码质量状态异常 |
| 20007 | 库存不足 |
| 30001 | 订单不存在 |
| 30002 | 订单状态不允许操作 |
| 30003 | 订单已有出库记录，无法删除 |
| 40001 | 操作已超时，无法撤销 |
| 40002 | 调整数量超过阈值，需审批 |

## 正确性属性

*正确性属性是系统在所有有效执行中都应保持为真的特征或行为。属性作为人类可读规范和机器可验证正确性保证之间的桥梁。*

### Property 1: 编码唯一性约束

*对于任意* 编码类型（成品编码、仓库编码、库位编码、订单号、箱码），在其作用域内创建重复编码时，系统应拒绝创建并返回冲突错误。

**Validates: Requirements 1.7, 2.5, 3.7, 5.3, 6.5**

### Property 2: 库存数量守恒

*对于任意* 库存操作（上架、出库、报损、调拨、盘点调整），操作前后的库存总量变化应等于操作的数量变化。具体地：
- 上架：库位库存增加量 = 箱码数量
- 出库：库位库存减少量 = 拣货数量
- 报损：库位库存减少量 = 报损数量
- 调拨：源库位减少量 = 目标库位增加量

**Validates: Requirements 6.1.6, 7.1.7, 7.1.9, 8.4.6, 10.6**

### Property 3: 箱码格式正确性

*对于任意* 入库操作生成的箱码，其格式应符合 "{成品编码}-{批次号}-{流水号}" 的规则，其中批次号为入库日期（YYYYMMDD），流水号为4位数字。

**Validates: Requirements 6.5**

### Property 4: 过期日期计算正确性

*对于任意* 设置了保质期的成品入库，生成的箱码过期日期应等于生产日期加上保质期天数。

**Validates: Requirements 6.6**

### Property 5: 订单状态机正确性

*对于任意* 销售订单，其状态流转应遵循：
- 创建时状态为"待出库"
- 部分出库后状态为"部分出库"
- 全部出库后状态为"已完成"
- 状态只能单向流转，不可逆转

**Validates: Requirements 5.5, 5.6, 5.7**

### Property 6: 出库可用性过滤

*对于任意* 出库推荐的箱码列表，不应包含以下箱码：
- 已冻结的箱码
- 已过期的箱码
- 质量状态为"待检"或"次品"的箱码

**Validates: Requirements 8.9, 8.2.4, 8.3.4**

### Property 7: FIFO 出库顺序

*对于任意* 出库推荐，在可用箱码中应优先推荐：
1. 临期箱码（过期日期最近的）
2. 批次号较小的（入库较早的）
3. 同批次中创建时间较早的

**Validates: Requirements 7.4, 8.2.5**

### Property 8: 拆箱数量守恒

*对于任意* 拆箱操作，原箱码剩余数量 + 新箱码数量 = 原箱码操作前数量。

**Validates: Requirements 8.1.3, 8.1.4**

### Property 9: 删除约束完整性

*对于任意* 存在关联数据的记录，删除操作应被拒绝：
- 有库存的成品不可删除
- 有库位的仓库不可删除
- 有库存的库位不可删除
- 有出库记录的订单不可删除
- 有订单的客户不可删除

**Validates: Requirements 1.6, 2.4, 3.5, 4.4, 5.9**

### Property 10: 权限访问控制

*对于任意* 用户请求，如果用户角色不包含该功能的权限，系统应拒绝访问并返回403错误。

**Validates: Requirements 14.4, 14.5**

### Property 11: Token 有效性验证

*对于任意* 需要认证的 API 请求：
- 无 Token 或 Token 无效时返回401
- Token 过期时返回401并提示重新登录
- Token 有效时正常处理请求

**Validates: Requirements 16.3, 16.4**

### Property 12: 撤销时间限制

*对于任意* 撤销操作请求，如果原操作时间距当前时间超过30分钟，系统应拒绝撤销。

**Validates: Requirements 9.3.1**

### Property 13: 库位编码格式正确性

*对于任意* 创建的库位，其编码应自动生成为 "{区域}-{排号}-{货架号}-{层号}" 格式。

**Validates: Requirements 3.2**

### Property 14: 模糊查询结果正确性

*对于任意* 模糊查询请求，返回的结果集中每条记录的查询字段都应包含查询关键字。

**Validates: Requirements 1.5, 4.3**

### Property 15: 预分配直发数据一致性

*对于任意* 预分配直发出库操作，系统应同时创建入库单和出库单，且：
- 入库单类型为"生产直发"
- 出库单关联正确的销售订单
- 箱码状态更新为"已出库"
- 销售订单出库数量正确累加

**Validates: Requirements 6.3.6, 6.3.7, 6.3.8, 6.3.9**

### Property 16: 预分配状态约束

*对于任意* 预分配箱码：
- 必须关联有效的销售订单ID和明细ID
- 关联的销售订单明细成品必须与箱码成品一致
- 取消预分配后，销售订单关联字段应清空

**Validates: Requirements 6.3.2, 6.3.3, 6.3.11, 6.3.12**

## 测试策略

### 测试框架选择

- **后端单元测试**: Go testing + testify
- **后端属性测试**: gopter (Go Property Testing)
- **前端单元测试**: Vitest
- **前端属性测试**: fast-check
- **API 集成测试**: Go testing + httptest

### 测试分层

```
┌─────────────────────────────────────┐
│         E2E 测试 (手动)              │
├─────────────────────────────────────┤
│         API 集成测试                 │
├─────────────────────────────────────┤
│    属性测试 (Property-Based)         │
├─────────────────────────────────────┤
│         单元测试                     │
└─────────────────────────────────────┘
```

### 单元测试覆盖

单元测试用于验证具体示例和边界情况：

1. **Service 层测试**
   - 业务逻辑正确性
   - 边界条件处理
   - 错误情况处理

2. **Repository 层测试**
   - 数据库操作正确性
   - SQL 查询正确性

3. **工具函数测试**
   - 箱码生成函数
   - 日期计算函数
   - 编码格式化函数

### 属性测试覆盖

属性测试用于验证普遍性质，每个属性测试至少运行100次迭代：

1. **Property 1-3**: 编码唯一性、库存守恒、箱码格式
2. **Property 4-6**: 过期日期计算、订单状态机、出库过滤
3. **Property 7-9**: FIFO顺序、拆箱守恒、删除约束
4. **Property 10-14**: 权限控制、Token验证、撤销限制、库位编码、模糊查询

### 测试数据生成

使用属性测试框架的生成器创建测试数据：

```go
// 示例：箱码生成器
func BoxCodeGenerator() gopter.Gen {
    return gen.Struct(reflect.TypeOf(BoxCode{}), map[string]gopter.Gen{
        "ProductCode": gen.AlphaNumString().SuchThat(func(s string) bool {
            return len(s) >= 3 && len(s) <= 20
        }),
        "BatchNo": gen.TimeRange(time.Now().AddDate(-1, 0, 0), time.Now()).
            Map(func(t time.Time) string {
                return t.Format("20060102")
            }),
        "Quantity": gen.IntRange(1, 1000),
    })
}
```

### 测试命名规范

属性测试命名格式：
```
// Feature: warehouse-management-system, Property N: {property_text}
func TestProperty_N_PropertyName(t *testing.T) {
    // ...
}
```

