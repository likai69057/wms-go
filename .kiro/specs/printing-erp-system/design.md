# 设计文档：纸制品印刷加工行业ERP系统

## 概述

本设计文档描述纸制品印刷加工行业ERP系统的技术架构和实现方案。系统在现有WMS仓库管理系统基础上扩展，采用相同的技术栈（Go + Gin后端，Vue3 + Element Plus PC端，Vant PDA端），实现基础数据、销售、采购、生产、质量、财务等核心模块的完整功能。

### 设计目标

1. **与WMS无缝集成**：复用现有基础设施，共享数据和用户体系
2. **印刷行业适配**：支持纸张、油墨、工序等印刷行业特有业务
3. **业务流程闭环**：实现从询价到财务结算的完整业务链路
4. **可扩展性**：模块化设计，便于后续功能扩展

## 架构设计

### 系统架构图

```mermaid
graph TB
    subgraph 前端层
        PC[PC端 Vue3+ElementPlus]
        PDA[PDA端 Vue3+Vant]
    end
    
    subgraph API网关层
        GW[Gin Router]
    end
    
    subgraph 业务服务层
        BS[基础数据服务]
        SS[销售服务]
        PS[采购服务]
        MS[生产服务]
        QS[质量服务]
        FS[财务服务]
        RS[报表服务]
    end
    
    subgraph 数据访问层
        REPO[Repository层]
    end
    
    subgraph 数据层
        DB[(MySQL)]
        CACHE[(Redis)]
    end
    
    subgraph 现有WMS系统
        WMS[WMS服务]
    end
    
    PC --> GW
    PDA --> GW
    GW --> BS
    GW --> SS
    GW --> PS
    GW --> MS
    GW --> QS
    GW --> FS
    GW --> RS
    BS --> REPO
    SS --> REPO
    PS --> REPO
    MS --> REPO
    QS --> REPO
    FS --> REPO
    RS --> REPO
    REPO --> DB
    REPO --> CACHE
    BS <--> WMS
    MS <--> WMS
    SS <--> WMS

```

### 模块划分

```mermaid
graph LR
    subgraph 基础数据模块
        SUP[供应商管理]
        MAT[物料管理]
        UNIT[计量单位]
        PROC[工序管理]
        EQUIP[设备管理]
    end
    
    subgraph 销售模块
        INQ[询价管理]
        QUO[报价管理]
        SO[销售订单]
        SHIP[发货计划]
        SRET[销售退货]
    end
    
    subgraph 采购模块
        PR[采购申请]
        PO[采购订单]
        PI[采购入库]
        PRET[采购退货]
        PREC[供应商对账]
    end
    
    subgraph 生产模块
        BOM[BOM管理]
        ROUTE[工艺路线]
        WO[生产工单]
        SCHED[生产排程]
        PICK[生产领料]
        REPORT[生产报工]
        LOSS[损耗管理]
        OUT[外协加工]
    end
    
    subgraph 质量模块
        IQC[来料检验]
        IPQC[过程检验]
        FQC[成品检验]
        NCR[不良品处理]
        TRACE[质量追溯]
    end
    
    subgraph 财务模块
        AR[应收账款]
        AP[应付账款]
        REC[收款管理]
        PAY[付款管理]
        INV[发票管理]
        COST[成本核算]
    end
```

## 组件和接口

### 目录结构

```
backend/
├── internal/
│   ├── handler/           # HTTP处理器
│   │   ├── supplier_handler.go
│   │   ├── material_handler.go
│   │   ├── process_handler.go
│   │   ├── equipment_handler.go
│   │   ├── inquiry_handler.go
│   │   ├── quotation_handler.go
│   │   ├── sales_order_handler.go
│   │   ├── purchase_request_handler.go
│   │   ├── purchase_order_handler.go
│   │   ├── work_order_handler.go
│   │   ├── production_schedule_handler.go
│   │   ├── quality_inspection_handler.go
│   │   ├── finance_handler.go
│   │   └── report_handler.go
│   ├── service/           # 业务逻辑层
│   │   ├── supplier_service.go
│   │   ├── material_service.go
│   │   ├── bom_service.go
│   │   ├── routing_service.go
│   │   ├── work_order_service.go
│   │   ├── mrp_service.go
│   │   ├── quality_service.go
│   │   ├── finance_service.go
│   │   └── report_service.go
│   ├── repository/        # 数据访问层
│   │   ├── supplier_repository.go
│   │   ├── material_repository.go
│   │   ├── bom_repository.go
│   │   ├── work_order_repository.go
│   │   ├── quality_repository.go
│   │   └── finance_repository.go
│   └── model/             # 数据模型
│       ├── supplier.go
│       ├── material.go
│       ├── bom.go
│       ├── routing.go
│       ├── work_order.go
│       ├── quality.go
│       └── finance.go
├── migrations/            # 数据库迁移
└── config/               # 配置文件

frontend-pc/
├── src/
│   ├── views/
│   │   ├── supplier/      # 供应商管理
│   │   ├── material/      # 物料管理
│   │   ├── sales/         # 销售管理
│   │   ├── purchase/      # 采购管理
│   │   ├── production/    # 生产管理
│   │   ├── quality/       # 质量管理
│   │   ├── finance/       # 财务管理
│   │   └── report/        # 报表中心
│   ├── api/              # API接口
│   └── components/       # 公共组件
```

### 核心接口定义

#### 供应商服务接口

```go
// SupplierService 供应商服务接口
type SupplierService interface {
    // 创建供应商
    Create(ctx context.Context, req *CreateSupplierRequest) (*Supplier, error)
    // 更新供应商
    Update(ctx context.Context, id uint, req *UpdateSupplierRequest) (*Supplier, error)
    // 删除供应商
    Delete(ctx context.Context, id uint) error
    // 获取供应商详情
    GetByID(ctx context.Context, id uint) (*Supplier, error)
    // 查询供应商列表
    List(ctx context.Context, query *SupplierQuery) (*PageResult[Supplier], error)
    // 获取供应商采购统计
    GetPurchaseStats(ctx context.Context, id uint) (*SupplierPurchaseStats, error)
}
```

#### 物料服务接口

```go
// MaterialService 物料服务接口
type MaterialService interface {
    // 创建物料
    Create(ctx context.Context, req *CreateMaterialRequest) (*Material, error)
    // 更新物料
    Update(ctx context.Context, id uint, req *UpdateMaterialRequest) (*Material, error)
    // 删除物料
    Delete(ctx context.Context, id uint) error
    // 获取物料详情
    GetByID(ctx context.Context, id uint) (*Material, error)
    // 查询物料列表
    List(ctx context.Context, query *MaterialQuery) (*PageResult[Material], error)
    // 单位换算
    ConvertUnit(ctx context.Context, materialID uint, quantity float64, fromUnit, toUnit string) (float64, error)
    // 计算纸张每令重量
    CalculatePaperReamWeight(ctx context.Context, grammage float64, length, width float64) float64
}
```

#### BOM服务接口

```go
// BOMService BOM服务接口
type BOMService interface {
    // 创建BOM
    Create(ctx context.Context, req *CreateBOMRequest) (*BOM, error)
    // 更新BOM
    Update(ctx context.Context, id uint, req *UpdateBOMRequest) (*BOM, error)
    // 删除BOM
    Delete(ctx context.Context, id uint) error
    // 获取BOM详情（含明细）
    GetByID(ctx context.Context, id uint) (*BOMWithItems, error)
    // 查询BOM列表
    List(ctx context.Context, query *BOMQuery) (*PageResult[BOM], error)
    // 复制BOM
    Copy(ctx context.Context, sourceID uint, targetProductID uint) (*BOM, error)
    // 计算BOM成本
    CalculateCost(ctx context.Context, bomID uint) (*BOMCost, error)
    // 计算物料需求
    CalculateMaterialRequirement(ctx context.Context, bomID uint, quantity float64) ([]*MaterialRequirement, error)
    // 审批BOM
    Approve(ctx context.Context, id uint, approverID uint) error
}
```

#### 生产工单服务接口

```go
// WorkOrderService 生产工单服务接口
type WorkOrderService interface {
    // 创建工单
    Create(ctx context.Context, req *CreateWorkOrderRequest) (*WorkOrder, error)
    // 从销售订单生成工单
    CreateFromSalesOrder(ctx context.Context, salesOrderID uint) (*WorkOrder, error)
    // 更新工单
    Update(ctx context.Context, id uint, req *UpdateWorkOrderRequest) (*WorkOrder, error)
    // 删除工单
    Delete(ctx context.Context, id uint) error
    // 获取工单详情
    GetByID(ctx context.Context, id uint) (*WorkOrderDetail, error)
    // 查询工单列表
    List(ctx context.Context, query *WorkOrderQuery) (*PageResult[WorkOrder], error)
    // 更新工单状态
    UpdateStatus(ctx context.Context, id uint, status WorkOrderStatus) error
    // 获取工单工序进度
    GetProcessProgress(ctx context.Context, id uint) ([]*ProcessProgress, error)
    // 获取工单物料领用情况
    GetMaterialUsage(ctx context.Context, id uint) ([]*MaterialUsage, error)
}

// ProductionScheduleService 生产排程服务接口
type ProductionScheduleService interface {
    // 创建排程
    Create(ctx context.Context, req *CreateScheduleRequest) (*ProductionSchedule, error)
    // 更新排程
    Update(ctx context.Context, id uint, req *UpdateScheduleRequest) (*ProductionSchedule, error)
    // 自动排程
    AutoSchedule(ctx context.Context, workOrderIDs []uint) ([]*ProductionSchedule, error)
    // 获取设备排程日历
    GetEquipmentCalendar(ctx context.Context, equipmentID uint, startDate, endDate time.Time) ([]*ScheduleCalendarItem, error)
    // 获取设备负荷率
    GetEquipmentLoad(ctx context.Context, equipmentID uint, startDate, endDate time.Time) float64
    // 检查排程冲突
    CheckConflict(ctx context.Context, schedule *ProductionSchedule) ([]*ScheduleConflict, error)
}

// ProductionReportService 生产报工服务接口
type ProductionReportService interface {
    // 创建报工记录
    Create(ctx context.Context, req *CreateReportRequest) (*ProductionReport, error)
    // 获取工单报工历史
    GetByWorkOrder(ctx context.Context, workOrderID uint) ([]*ProductionReport, error)
    // 计算工序完成进度
    CalculateProgress(ctx context.Context, workOrderID uint, processID uint) float64
    // 计算实际损耗率
    CalculateLossRate(ctx context.Context, workOrderID uint, processID uint) float64
}
```

#### 质量检验服务接口

```go
// QualityInspectionService 质量检验服务接口
type QualityInspectionService interface {
    // 创建来料检验单
    CreateIQC(ctx context.Context, req *CreateIQCRequest) (*IQCInspection, error)
    // 创建过程检验单
    CreateIPQC(ctx context.Context, req *CreateIPQCRequest) (*IPQCInspection, error)
    // 创建成品检验单
    CreateFQC(ctx context.Context, req *CreateFQCRequest) (*FQCInspection, error)
    // 录入检验结果
    RecordResult(ctx context.Context, inspectionID uint, req *InspectionResultRequest) error
    // 获取检验单详情
    GetByID(ctx context.Context, id uint, inspectionType string) (interface{}, error)
    // 查询检验记录
    List(ctx context.Context, query *InspectionQuery) (*PageResult[interface{}], error)
    // 获取供应商质量统计
    GetSupplierQualityStats(ctx context.Context, supplierID uint) (*SupplierQualityStats, error)
}

// QualityTraceService 质量追溯服务接口
type QualityTraceService interface {
    // 按批次追溯
    TraceByBatch(ctx context.Context, batchNo string) (*QualityTraceResult, error)
    // 按箱码追溯
    TraceByBoxCode(ctx context.Context, boxCode string) (*QualityTraceResult, error)
    // 导出追溯报告
    ExportTraceReport(ctx context.Context, batchNo string) ([]byte, error)
}
```

#### 财务服务接口

```go
// AccountReceivableService 应收账款服务接口
type AccountReceivableService interface {
    // 生成应收账款（出库时自动调用）
    Generate(ctx context.Context, outboundOrderID uint) (*AccountReceivable, error)
    // 获取客户应收余额
    GetCustomerBalance(ctx context.Context, customerID uint) float64
    // 应收账龄分析
    GetAgingAnalysis(ctx context.Context, customerID uint) (*AgingAnalysis, error)
    // 查询应收明细
    List(ctx context.Context, query *ARQuery) (*PageResult[AccountReceivable], error)
    // 生成客户对账单
    GenerateStatement(ctx context.Context, customerID uint, startDate, endDate time.Time) (*CustomerStatement, error)
}

// PaymentService 收付款服务接口
type PaymentService interface {
    // 创建收款单
    CreateReceipt(ctx context.Context, req *CreateReceiptRequest) (*Receipt, error)
    // 创建付款单
    CreatePayment(ctx context.Context, req *CreatePaymentRequest) (*Payment, error)
    // 核销应收
    WriteOffAR(ctx context.Context, receiptID uint, arIDs []uint) error
    // 核销应付
    WriteOffAP(ctx context.Context, paymentID uint, apIDs []uint) error
}

// CostAccountingService 成本核算服务接口
type CostAccountingService interface {
    // 按工单归集成本
    CollectCost(ctx context.Context, workOrderID uint) (*WorkOrderCost, error)
    // 计算材料成本
    CalculateMaterialCost(ctx context.Context, workOrderID uint) float64
    // 计算人工成本
    CalculateLaborCost(ctx context.Context, workOrderID uint) float64
    // 分摊制造费用
    AllocateOverhead(ctx context.Context, workOrderID uint) float64
    // 计算产品单位成本
    CalculateUnitCost(ctx context.Context, workOrderID uint) float64
    // 成本差异分析
    AnalyzeCostVariance(ctx context.Context, workOrderID uint) (*CostVarianceAnalysis, error)
}
```

## 数据模型

### 核心实体关系图

```mermaid
erDiagram
    Supplier ||--o{ PurchaseOrder : supplies
    Supplier ||--o{ Material : provides
    
    Material ||--o{ BOMItem : contains
    Material ||--o{ MaterialInventory : stored
    Material }|--|| MaterialCategory : belongs
    Material }|--|| Unit : measured
    
    Product ||--o{ BOM : has
    Product ||--o{ Routing : has
    Product ||--o{ SalesOrderItem : ordered
    
    BOM ||--o{ BOMItem : contains
    BOMItem }|--|| Material : uses
    
    Routing ||--o{ RoutingStep : contains
    RoutingStep }|--|| Process : uses
    RoutingStep }|--o| Equipment : requires
    
    Customer ||--o{ Inquiry : requests
    Customer ||--o{ Quotation : receives
    Customer ||--o{ SalesOrder : places
    
    Inquiry ||--o| Quotation : converts
    Quotation ||--o| SalesOrder : converts
    
    SalesOrder ||--o{ SalesOrderItem : contains
    SalesOrder ||--o{ WorkOrder : generates
    SalesOrder ||--o{ ShipmentPlan : plans
    
    WorkOrder ||--o{ WorkOrderProcess : contains
    WorkOrder ||--o{ MaterialPicking : requires
    WorkOrder ||--o{ ProductionReport : reports
    WorkOrder }|--|| BOM : uses
    WorkOrder }|--|| Routing : follows
    
    PurchaseRequest ||--o| PurchaseOrder : converts
    PurchaseOrder ||--o{ PurchaseOrderItem : contains
    PurchaseOrder ||--o{ PurchaseReceipt : receives
    
    IQCInspection }|--|| PurchaseReceipt : inspects
    IPQCInspection }|--|| WorkOrderProcess : inspects
    FQCInspection }|--|| WorkOrder : inspects
    
    AccountReceivable }|--|| SalesOrder : from
    AccountPayable }|--|| PurchaseOrder : from
    Receipt ||--o{ ARWriteOff : writes
    Payment ||--o{ APWriteOff : writes
```

### 数据库表设计

#### 基础数据表

```sql
-- 供应商表
CREATE TABLE suppliers (
    id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
    code VARCHAR(50) NOT NULL UNIQUE COMMENT '供应商编码',
    name VARCHAR(200) NOT NULL COMMENT '供应商名称',
    short_name VARCHAR(100) COMMENT '简称',
    type ENUM('paper', 'ink', 'auxiliary', 'comprehensive') NOT NULL COMMENT '类型',
    contact_person VARCHAR(100) COMMENT '联系人',
    phone VARCHAR(50) COMMENT '电话',
    email VARCHAR(100) COMMENT '邮箱',
    address VARCHAR(500) COMMENT '地址',
    bank_name VARCHAR(200) COMMENT '开户行',
    bank_account VARCHAR(100) COMMENT '银行账号',
    tax_number VARCHAR(50) COMMENT '税号',
    grade ENUM('A', 'B', 'C', 'D') DEFAULT 'C' COMMENT '等级',
    status ENUM('qualified', 'pending', 'blacklist') DEFAULT 'pending' COMMENT '状态',
    remark TEXT COMMENT '备注',
    created_by BIGINT UNSIGNED COMMENT '创建人',
    updated_by BIGINT UNSIGNED COMMENT '更新人',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL,
    INDEX idx_code (code),
    INDEX idx_type (type),
    INDEX idx_status (status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='供应商表';

-- 物料分类表
CREATE TABLE material_categories (
    id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
    code VARCHAR(50) NOT NULL UNIQUE COMMENT '分类编码',
    name VARCHAR(100) NOT NULL COMMENT '分类名称',
    parent_id BIGINT UNSIGNED COMMENT '父分类ID',
    sort_order INT DEFAULT 0 COMMENT '排序',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_parent (parent_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='物料分类表';

-- 计量单位表
CREATE TABLE units (
    id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
    code VARCHAR(20) NOT NULL UNIQUE COMMENT '单位编码',
    name VARCHAR(50) NOT NULL COMMENT '单位名称',
    symbol VARCHAR(10) COMMENT '符号',
    precision_digits INT DEFAULT 2 COMMENT '精度(小数位数)',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='计量单位表';

-- 单位换算表
CREATE TABLE unit_conversions (
    id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
    from_unit_id BIGINT UNSIGNED NOT NULL COMMENT '源单位ID',
    to_unit_id BIGINT UNSIGNED NOT NULL COMMENT '目标单位ID',
    conversion_rate DECIMAL(18,6) NOT NULL COMMENT '换算率',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE KEY uk_conversion (from_unit_id, to_unit_id),
    FOREIGN KEY (from_unit_id) REFERENCES units(id),
    FOREIGN KEY (to_unit_id) REFERENCES units(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='单位换算表';

-- 物料表
CREATE TABLE materials (
    id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
    code VARCHAR(50) NOT NULL UNIQUE COMMENT '物料编码',
    name VARCHAR(200) NOT NULL COMMENT '物料名称',
    spec VARCHAR(200) COMMENT '规格',
    category_id BIGINT UNSIGNED COMMENT '分类ID',
    base_unit_id BIGINT UNSIGNED NOT NULL COMMENT '基本单位ID',
    material_type ENUM('paper', 'ink', 'auxiliary', 'packaging') NOT NULL COMMENT '物料类型',
    default_supplier_id BIGINT UNSIGNED COMMENT '默认供应商ID',
    lead_time INT DEFAULT 0 COMMENT '采购提前期(天)',
    safety_stock_min DECIMAL(18,4) DEFAULT 0 COMMENT '安全库存下限',
    safety_stock_max DECIMAL(18,4) DEFAULT 0 COMMENT '安全库存上限',
    -- 纸张特有属性
    paper_grammage DECIMAL(10,2) COMMENT '克重(g/m²)',
    paper_length DECIMAL(10,2) COMMENT '长度(mm)',
    paper_width DECIMAL(10,2) COMMENT '宽度(mm)',
    paper_type VARCHAR(50) COMMENT '纸张类型',
    paper_brand VARCHAR(100) COMMENT '纸张品牌',
    -- 油墨特有属性
    ink_color_type ENUM('CMYK', 'spot') COMMENT '颜色类型',
    ink_color_code VARCHAR(50) COMMENT '色号',
    ink_brand VARCHAR(100) COMMENT '油墨品牌',
    ink_pantone VARCHAR(50) COMMENT '潘通色号',
    -- 覆膜材料特有属性
    film_type VARCHAR(50) COMMENT '膜类型(亮膜/哑膜/触感膜)',
    film_thickness DECIMAL(10,4) COMMENT '厚度(mm)',
    film_width DECIMAL(10,2) COMMENT '宽度(mm)',
    remark TEXT COMMENT '备注',
    created_by BIGINT UNSIGNED,
    updated_by BIGINT UNSIGNED,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL,
    INDEX idx_code (code),
    INDEX idx_category (category_id),
    INDEX idx_type (material_type),
    FOREIGN KEY (category_id) REFERENCES material_categories(id),
    FOREIGN KEY (base_unit_id) REFERENCES units(id),
    FOREIGN KEY (default_supplier_id) REFERENCES suppliers(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='物料表';

-- 工序表
CREATE TABLE processes (
    id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
    code VARCHAR(50) NOT NULL UNIQUE COMMENT '工序编码',
    name VARCHAR(100) NOT NULL COMMENT '工序名称',
    process_type VARCHAR(50) COMMENT '工序类型',
    standard_time DECIMAL(10,2) COMMENT '标准工时(分钟/千件)',
    standard_loss_rate DECIMAL(5,2) DEFAULT 0 COMMENT '标准损耗率(%)',
    pricing_method ENUM('piece', 'area', 'color') DEFAULT 'piece' COMMENT '计价方式',
    unit_price DECIMAL(18,4) DEFAULT 0 COMMENT '单价',
    equipment_type VARCHAR(50) COMMENT '所需设备类型',
    can_outsource TINYINT(1) DEFAULT 0 COMMENT '是否可外协',
    remark TEXT COMMENT '备注',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL,
    INDEX idx_code (code),
    INDEX idx_type (process_type)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='工序表';

-- 设备表
CREATE TABLE equipments (
    id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
    code VARCHAR(50) NOT NULL UNIQUE COMMENT '设备编码',
    name VARCHAR(200) NOT NULL COMMENT '设备名称',
    equipment_type VARCHAR(50) NOT NULL COMMENT '设备类型',
    model VARCHAR(100) COMMENT '规格型号',
    daily_capacity DECIMAL(18,2) COMMENT '日产能',
    max_width DECIMAL(10,2) COMMENT '最大幅面宽度(mm)',
    max_length DECIMAL(10,2) COMMENT '最大幅面长度(mm)',
    max_colors INT COMMENT '最大色数(印刷机)',
    status ENUM('normal', 'maintenance', 'disabled') DEFAULT 'normal' COMMENT '状态',
    location VARCHAR(200) COMMENT '位置(车间/工位)',
    purchase_date DATE COMMENT '购置日期',
    purchase_price DECIMAL(18,2) COMMENT '购置价格',
    depreciation_years INT COMMENT '折旧年限',
    remark TEXT COMMENT '备注',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL,
    INDEX idx_code (code),
    INDEX idx_type (equipment_type),
    INDEX idx_status (status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='设备表';
```

#### 销售管理表

```sql
-- 询价单表
CREATE TABLE inquiries (
    id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
    inquiry_no VARCHAR(50) NOT NULL UNIQUE COMMENT '询价单号',
    customer_id BIGINT UNSIGNED NOT NULL COMMENT '客户ID',
    inquiry_date DATE NOT NULL COMMENT '询价日期',
    contact_person VARCHAR(100) COMMENT '联系人',
    status ENUM('pending', 'quoted', 'won', 'lost') DEFAULT 'pending' COMMENT '状态',
    remark TEXT COMMENT '备注',
    created_by BIGINT UNSIGNED,
    updated_by BIGINT UNSIGNED,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL,
    INDEX idx_no (inquiry_no),
    INDEX idx_customer (customer_id),
    INDEX idx_status (status),
    FOREIGN KEY (customer_id) REFERENCES customers(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='询价单表';

-- 询价单明细表
CREATE TABLE inquiry_items (
    id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
    inquiry_id BIGINT UNSIGNED NOT NULL COMMENT '询价单ID',
    product_name VARCHAR(200) NOT NULL COMMENT '产品名称',
    spec VARCHAR(200) COMMENT '规格',
    quantity DECIMAL(18,4) NOT NULL COMMENT '数量',
    -- 工艺要求
    paper_type VARCHAR(50) COMMENT '纸张类型',
    paper_grammage DECIMAL(10,2) COMMENT '克重',
    print_colors INT COMMENT '印刷色数',
    has_spot_color TINYINT(1) DEFAULT 0 COMMENT '是否专色',
    lamination_type VARCHAR(50) COMMENT '覆膜类型',
    need_die_cut TINYINT(1) DEFAULT 0 COMMENT '是否模切',
    need_glue TINYINT(1) DEFAULT 0 COMMENT '是否糊盒',
    remark TEXT COMMENT '备注',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (inquiry_id) REFERENCES inquiries(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='询价单明细表';

-- 报价单表
CREATE TABLE quotations (
    id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
    quotation_no VARCHAR(50) NOT NULL UNIQUE COMMENT '报价单号',
    customer_id BIGINT UNSIGNED NOT NULL COMMENT '客户ID',
    inquiry_id BIGINT UNSIGNED COMMENT '关联询价单ID',
    quotation_date DATE NOT NULL COMMENT '报价日期',
    valid_until DATE COMMENT '有效期至',
    salesperson_id BIGINT UNSIGNED COMMENT '业务员ID',
    total_amount DECIMAL(18,2) DEFAULT 0 COMMENT '总金额',
    status ENUM('draft', 'sent', 'confirmed', 'expired') DEFAULT 'draft' COMMENT '状态',
    version INT DEFAULT 1 COMMENT '版本号',
    remark TEXT COMMENT '备注',
    created_by BIGINT UNSIGNED,
    updated_by BIGINT UNSIGNED,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL,
    INDEX idx_no (quotation_no),
    INDEX idx_customer (customer_id),
    INDEX idx_status (status),
    FOREIGN KEY (customer_id) REFERENCES customers(id),
    FOREIGN KEY (inquiry_id) REFERENCES inquiries(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='报价单表';

-- 报价单明细表
CREATE TABLE quotation_items (
    id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
    quotation_id BIGINT UNSIGNED NOT NULL COMMENT '报价单ID',
    product_name VARCHAR(200) NOT NULL COMMENT '产品名称',
    spec VARCHAR(200) COMMENT '规格',
    quantity DECIMAL(18,4) NOT NULL COMMENT '数量',
    unit_price DECIMAL(18,4) NOT NULL COMMENT '单价',
    amount DECIMAL(18,2) NOT NULL COMMENT '金额',
    -- 工艺信息
    paper_type VARCHAR(50) COMMENT '纸张类型',
    paper_grammage DECIMAL(10,2) COMMENT '克重',
    paper_spec VARCHAR(100) COMMENT '纸张规格',
    paper_usage DECIMAL(18,4) COMMENT '纸张用量',
    print_colors INT COMMENT '印刷色数',
    has_spot_color TINYINT(1) DEFAULT 0 COMMENT '是否专色',
    plate_fee DECIMAL(18,2) DEFAULT 0 COMMENT '版费',
    lamination_type VARCHAR(50) COMMENT '覆膜类型',
    lamination_area DECIMAL(18,4) COMMENT '覆膜面积',
    die_fee DECIMAL(18,2) DEFAULT 0 COMMENT '刀模费',
    die_cut_fee DECIMAL(18,2) DEFAULT 0 COMMENT '模切费',
    glue_fee DECIMAL(18,2) DEFAULT 0 COMMENT '糊盒费',
    other_fee DECIMAL(18,2) DEFAULT 0 COMMENT '其他费用',
    material_cost DECIMAL(18,2) DEFAULT 0 COMMENT '材料成本',
    process_cost DECIMAL(18,2) DEFAULT 0 COMMENT '加工成本',
    profit_rate DECIMAL(5,2) DEFAULT 0 COMMENT '利润率(%)',
    remark TEXT COMMENT '备注',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (quotation_id) REFERENCES quotations(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='报价单明细表';

-- 销售订单扩展表（扩展现有sales_orders表）
CREATE TABLE sales_order_ext (
    id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
    sales_order_id BIGINT UNSIGNED NOT NULL UNIQUE COMMENT '销售订单ID',
    quotation_id BIGINT UNSIGNED COMMENT '关联报价单ID',
    required_date DATE COMMENT '要求交期',
    promised_date DATE COMMENT '承诺交期',
    priority ENUM('urgent', 'normal', 'low') DEFAULT 'normal' COMMENT '优先级',
    need_sample TINYINT(1) DEFAULT 0 COMMENT '是否需要打样',
    sample_type VARCHAR(50) COMMENT '打样类型',
    approval_status ENUM('pending', 'approved', 'rejected') DEFAULT 'pending' COMMENT '审核状态',
    approved_by BIGINT UNSIGNED COMMENT '审核人',
    approved_at TIMESTAMP NULL COMMENT '审核时间',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    FOREIGN KEY (sales_order_id) REFERENCES sales_orders(id),
    FOREIGN KEY (quotation_id) REFERENCES quotations(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='销售订单扩展表';

-- 销售订单明细工艺表
CREATE TABLE sales_order_item_process (
    id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
    sales_order_item_id BIGINT UNSIGNED NOT NULL COMMENT '订单明细ID',
    paper_type VARCHAR(50) COMMENT '纸张类型',
    paper_grammage DECIMAL(10,2) COMMENT '克重',
    paper_spec VARCHAR(100) COMMENT '纸张规格',
    print_colors INT COMMENT '印刷色数',
    print_side ENUM('single', 'double') DEFAULT 'single' COMMENT '印刷面',
    spot_colors TEXT COMMENT '专色信息(JSON)',
    lamination_type VARCHAR(50) COMMENT '覆膜类型',
    need_die_cut TINYINT(1) DEFAULT 0 COMMENT '是否模切',
    need_glue TINYINT(1) DEFAULT 0 COMMENT '是否糊盒',
    packing_method VARCHAR(100) COMMENT '打包方式',
    remark TEXT COMMENT '工艺备注',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (sales_order_item_id) REFERENCES sales_order_items(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='销售订单明细工艺表';

-- 发货计划表
CREATE TABLE shipment_plans (
    id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
    plan_no VARCHAR(50) NOT NULL UNIQUE COMMENT '计划单号',
    sales_order_id BIGINT UNSIGNED NOT NULL COMMENT '销售订单ID',
    planned_date DATE NOT NULL COMMENT '计划发货日期',
    planned_quantity DECIMAL(18,4) NOT NULL COMMENT '计划发货数量',
    carrier VARCHAR(200) COMMENT '承运商',
    tracking_no VARCHAR(100) COMMENT '运单号',
    freight DECIMAL(18,2) DEFAULT 0 COMMENT '运费',
    status ENUM('pending', 'shipped', 'received') DEFAULT 'pending' COMMENT '状态',
    shipped_at TIMESTAMP NULL COMMENT '发货时间',
    received_at TIMESTAMP NULL COMMENT '签收时间',
    remark TEXT COMMENT '备注',
    created_by BIGINT UNSIGNED,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_no (plan_no),
    INDEX idx_order (sales_order_id),
    INDEX idx_status (status),
    FOREIGN KEY (sales_order_id) REFERENCES sales_orders(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='发货计划表';
```

#### 采购管理表

```sql
-- 采购申请表
CREATE TABLE purchase_requests (
    id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
    request_no VARCHAR(50) NOT NULL UNIQUE COMMENT '申请单号',
    request_date DATE NOT NULL COMMENT '申请日期',
    requester_id BIGINT UNSIGNED NOT NULL COMMENT '申请人ID',
    source_type ENUM('manual', 'mrp', 'safety_stock') DEFAULT 'manual' COMMENT '来源类型',
    status ENUM('pending', 'approved', 'converted', 'cancelled') DEFAULT 'pending' COMMENT '状态',
    approved_by BIGINT UNSIGNED COMMENT '审批人',
    approved_at TIMESTAMP NULL COMMENT '审批时间',
    remark TEXT COMMENT '备注',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL,
    INDEX idx_no (request_no),
    INDEX idx_status (status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='采购申请表';

-- 采购申请明细表
CREATE TABLE purchase_request_items (
    id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
    request_id BIGINT UNSIGNED NOT NULL COMMENT '申请单ID',
    material_id BIGINT UNSIGNED NOT NULL COMMENT '物料ID',
    quantity DECIMAL(18,4) NOT NULL COMMENT '数量',
    unit_id BIGINT UNSIGNED NOT NULL COMMENT '单位ID',
    required_date DATE COMMENT '需求日期',
    suggested_supplier_id BIGINT UNSIGNED COMMENT '建议供应商ID',
    remark TEXT COMMENT '备注',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (request_id) REFERENCES purchase_requests(id) ON DELETE CASCADE,
    FOREIGN KEY (material_id) REFERENCES materials(id),
    FOREIGN KEY (unit_id) REFERENCES units(id),
    FOREIGN KEY (suggested_supplier_id) REFERENCES suppliers(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='采购申请明细表';

-- 采购订单表
CREATE TABLE purchase_orders (
    id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
    order_no VARCHAR(50) NOT NULL UNIQUE COMMENT '订单号',
    supplier_id BIGINT UNSIGNED NOT NULL COMMENT '供应商ID',
    order_date DATE NOT NULL COMMENT '订单日期',
    delivery_date DATE COMMENT '交货日期',
    request_id BIGINT UNSIGNED COMMENT '关联申请单ID',
    total_amount DECIMAL(18,2) DEFAULT 0 COMMENT '总金额',
    status ENUM('pending', 'approved', 'partial', 'completed', 'cancelled') DEFAULT 'pending' COMMENT '状态',
    approved_by BIGINT UNSIGNED COMMENT '审批人',
    approved_at TIMESTAMP NULL COMMENT '审批时间',
    remark TEXT COMMENT '备注',
    created_by BIGINT UNSIGNED,
    updated_by BIGINT UNSIGNED,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL,
    INDEX idx_no (order_no),
    INDEX idx_supplier (supplier_id),
    INDEX idx_status (status),
    FOREIGN KEY (supplier_id) REFERENCES suppliers(id),
    FOREIGN KEY (request_id) REFERENCES purchase_requests(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='采购订单表';

-- 采购订单明细表
CREATE TABLE purchase_order_items (
    id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
    order_id BIGINT UNSIGNED NOT NULL COMMENT '订单ID',
    material_id BIGINT UNSIGNED NOT NULL COMMENT '物料ID',
    quantity DECIMAL(18,4) NOT NULL COMMENT '数量',
    unit_id BIGINT UNSIGNED NOT NULL COMMENT '单位ID',
    unit_price DECIMAL(18,4) NOT NULL COMMENT '单价',
    amount DECIMAL(18,2) NOT NULL COMMENT '金额',
    delivery_date DATE COMMENT '交货日期',
    received_quantity DECIMAL(18,4) DEFAULT 0 COMMENT '已收货数量',
    remark TEXT COMMENT '备注',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (order_id) REFERENCES purchase_orders(id) ON DELETE CASCADE,
    FOREIGN KEY (material_id) REFERENCES materials(id),
    FOREIGN KEY (unit_id) REFERENCES units(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='采购订单明细表';

-- 采购入库表
CREATE TABLE purchase_receipts (
    id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
    receipt_no VARCHAR(50) NOT NULL UNIQUE COMMENT '入库单号',
    order_id BIGINT UNSIGNED NOT NULL COMMENT '采购订单ID',
    receipt_date DATE NOT NULL COMMENT '入库日期',
    status ENUM('pending', 'completed') DEFAULT 'pending' COMMENT '状态',
    remark TEXT COMMENT '备注',
    created_by BIGINT UNSIGNED,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_no (receipt_no),
    INDEX idx_order (order_id),
    FOREIGN KEY (order_id) REFERENCES purchase_orders(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='采购入库表';

-- 采购入库明细表
CREATE TABLE purchase_receipt_items (
    id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
    receipt_id BIGINT UNSIGNED NOT NULL COMMENT '入库单ID',
    order_item_id BIGINT UNSIGNED NOT NULL COMMENT '订单明细ID',
    material_id BIGINT UNSIGNED NOT NULL COMMENT '物料ID',
    quantity DECIMAL(18,4) NOT NULL COMMENT '入库数量',
    unit_id BIGINT UNSIGNED NOT NULL COMMENT '单位ID',
    batch_no VARCHAR(50) COMMENT '批次号',
    production_date DATE COMMENT '生产日期',
    expiry_date DATE COMMENT '有效期',
    warehouse_id BIGINT UNSIGNED COMMENT '仓库ID',
    location_id BIGINT UNSIGNED COMMENT '库位ID',
    remark TEXT COMMENT '备注',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (receipt_id) REFERENCES purchase_receipts(id) ON DELETE CASCADE,
    FOREIGN KEY (order_item_id) REFERENCES purchase_order_items(id),
    FOREIGN KEY (material_id) REFERENCES materials(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='采购入库明细表';

-- 供应商报价表
CREATE TABLE supplier_quotations (
    id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
    quotation_no VARCHAR(50) NOT NULL UNIQUE COMMENT '报价编号',
    supplier_id BIGINT UNSIGNED NOT NULL COMMENT '供应商ID',
    material_id BIGINT UNSIGNED COMMENT '物料ID（普通物料报价时使用）',
    paper_type_id BIGINT UNSIGNED COMMENT '纸质ID（纸质报价时使用）',
    quotation_date DATE NOT NULL COMMENT '报价日期',
    valid_until DATE COMMENT '有效期至',
    -- 纸质报价字段
    ton_price DECIMAL(18,2) COMMENT '吨价(元/吨)',
    square_price DECIMAL(18,4) COMMENT '平方价(元/m²)',
    -- 普通物料报价字段
    unit_price DECIMAL(18,4) COMMENT '单价(元/基本单位)',
    -- 阶梯价格
    min_order_qty DECIMAL(18,4) COMMENT '最小起订量',
    tier_prices JSON COMMENT '阶梯价格(JSON数组)',
    status ENUM('active', 'expired', 'cancelled') DEFAULT 'active' COMMENT '状态',
    remark TEXT COMMENT '备注',
    created_by BIGINT UNSIGNED,
    updated_by BIGINT UNSIGNED,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL,
    INDEX idx_no (quotation_no),
    INDEX idx_supplier (supplier_id),
    INDEX idx_material (material_id),
    INDEX idx_paper_type (paper_type_id),
    INDEX idx_status (status),
    INDEX idx_valid_until (valid_until),
    FOREIGN KEY (supplier_id) REFERENCES suppliers(id),
    FOREIGN KEY (material_id) REFERENCES materials(id),
    FOREIGN KEY (paper_type_id) REFERENCES paper_types(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='供应商报价表';
```

#### 生产管理表

```sql
-- BOM表
CREATE TABLE boms (
    id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
    bom_code VARCHAR(50) NOT NULL COMMENT 'BOM编码',
    product_id BIGINT UNSIGNED NOT NULL COMMENT '产品ID',
    version VARCHAR(20) NOT NULL DEFAULT 'V1.0' COMMENT '版本号',
    effective_date DATE COMMENT '生效日期',
    status ENUM('draft', 'pending', 'approved', 'obsolete') DEFAULT 'draft' COMMENT '状态',
    approved_by BIGINT UNSIGNED COMMENT '审批人',
    approved_at TIMESTAMP NULL COMMENT '审批时间',
    remark TEXT COMMENT '备注',
    created_by BIGINT UNSIGNED,
    updated_by BIGINT UNSIGNED,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL,
    UNIQUE KEY uk_product_version (product_id, version),
    INDEX idx_code (bom_code),
    INDEX idx_product (product_id),
    INDEX idx_status (status),
    FOREIGN KEY (product_id) REFERENCES products(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='BOM表';

-- BOM明细表
CREATE TABLE bom_items (
    id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
    bom_id BIGINT UNSIGNED NOT NULL COMMENT 'BOM ID',
    material_id BIGINT UNSIGNED NOT NULL COMMENT '物料ID',
    quantity DECIMAL(18,6) NOT NULL COMMENT '用量',
    unit_id BIGINT UNSIGNED NOT NULL COMMENT '单位ID',
    loss_rate DECIMAL(5,2) DEFAULT 0 COMMENT '损耗率(%)',
    -- 印刷行业特有字段
    usage_type VARCHAR(50) COMMENT '用量类型(按开数/按面积/按色数)',
    sheet_count INT COMMENT '开数',
    remark TEXT COMMENT '备注',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (bom_id) REFERENCES boms(id) ON DELETE CASCADE,
    FOREIGN KEY (material_id) REFERENCES materials(id),
    FOREIGN KEY (unit_id) REFERENCES units(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='BOM明细表';

-- 工艺路线表
CREATE TABLE routings (
    id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
    routing_code VARCHAR(50) NOT NULL COMMENT '路线编码',
    product_id BIGINT UNSIGNED NOT NULL COMMENT '产品ID',
    version VARCHAR(20) NOT NULL DEFAULT 'V1.0' COMMENT '版本号',
    status ENUM('draft', 'approved', 'obsolete') DEFAULT 'draft' COMMENT '状态',
    remark TEXT COMMENT '备注',
    created_by BIGINT UNSIGNED,
    updated_by BIGINT UNSIGNED,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL,
    UNIQUE KEY uk_product_version (product_id, version),
    INDEX idx_code (routing_code),
    INDEX idx_product (product_id),
    FOREIGN KEY (product_id) REFERENCES products(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='工艺路线表';

-- 工艺路线步骤表
CREATE TABLE routing_steps (
    id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
    routing_id BIGINT UNSIGNED NOT NULL COMMENT '路线ID',
    process_id BIGINT UNSIGNED NOT NULL COMMENT '工序ID',
    step_no INT NOT NULL COMMENT '步骤序号',
    standard_time DECIMAL(10,2) COMMENT '标准工时(分钟/千件)',
    loss_rate DECIMAL(5,2) COMMENT '损耗率(%)',
    equipment_id BIGINT UNSIGNED COMMENT '指定设备ID',
    equipment_type VARCHAR(50) COMMENT '设备类型要求',
    is_outsource TINYINT(1) DEFAULT 0 COMMENT '是否外协',
    remark TEXT COMMENT '备注',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (routing_id) REFERENCES routings(id) ON DELETE CASCADE,
    FOREIGN KEY (process_id) REFERENCES processes(id),
    FOREIGN KEY (equipment_id) REFERENCES equipments(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='工艺路线步骤表';

-- 生产工单表
CREATE TABLE work_orders (
    id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
    order_no VARCHAR(50) NOT NULL UNIQUE COMMENT '工单号',
    product_id BIGINT UNSIGNED NOT NULL COMMENT '产品ID',
    sales_order_id BIGINT UNSIGNED COMMENT '销售订单ID',
    sales_order_item_id BIGINT UNSIGNED COMMENT '销售订单明细ID',
    bom_id BIGINT UNSIGNED COMMENT 'BOM ID',
    routing_id BIGINT UNSIGNED COMMENT '工艺路线ID',
    planned_quantity DECIMAL(18,4) NOT NULL COMMENT '计划数量',
    completed_quantity DECIMAL(18,4) DEFAULT 0 COMMENT '完成数量',
    planned_start_date DATE COMMENT '计划开始日期',
    planned_end_date DATE COMMENT '计划完成日期',
    actual_start_date DATE COMMENT '实际开始日期',
    actual_end_date DATE COMMENT '实际完成日期',
    priority ENUM('urgent', 'normal', 'low') DEFAULT 'normal' COMMENT '优先级',
    status ENUM('pending', 'scheduled', 'in_progress', 'completed', 'cancelled') DEFAULT 'pending' COMMENT '状态',
    remark TEXT COMMENT '备注',
    created_by BIGINT UNSIGNED,
    updated_by BIGINT UNSIGNED,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL,
    INDEX idx_no (order_no),
    INDEX idx_product (product_id),
    INDEX idx_sales_order (sales_order_id),
    INDEX idx_status (status),
    FOREIGN KEY (product_id) REFERENCES products(id),
    FOREIGN KEY (sales_order_id) REFERENCES sales_orders(id),
    FOREIGN KEY (bom_id) REFERENCES boms(id),
    FOREIGN KEY (routing_id) REFERENCES routings(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='生产工单表';

-- 工单工序表
CREATE TABLE work_order_processes (
    id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
    work_order_id BIGINT UNSIGNED NOT NULL COMMENT '工单ID',
    routing_step_id BIGINT UNSIGNED COMMENT '工艺步骤ID',
    process_id BIGINT UNSIGNED NOT NULL COMMENT '工序ID',
    step_no INT NOT NULL COMMENT '步骤序号',
    equipment_id BIGINT UNSIGNED COMMENT '设备ID',
    planned_quantity DECIMAL(18,4) NOT NULL COMMENT '计划数量',
    completed_quantity DECIMAL(18,4) DEFAULT 0 COMMENT '完成数量',
    qualified_quantity DECIMAL(18,4) DEFAULT 0 COMMENT '合格数量',
    defect_quantity DECIMAL(18,4) DEFAULT 0 COMMENT '不良数量',
    planned_start_time DATETIME COMMENT '计划开始时间',
    planned_end_time DATETIME COMMENT '计划结束时间',
    actual_start_time DATETIME COMMENT '实际开始时间',
    actual_end_time DATETIME COMMENT '实际结束时间',
    status ENUM('pending', 'in_progress', 'completed') DEFAULT 'pending' COMMENT '状态',
    is_outsource TINYINT(1) DEFAULT 0 COMMENT '是否外协',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    FOREIGN KEY (work_order_id) REFERENCES work_orders(id) ON DELETE CASCADE,
    FOREIGN KEY (process_id) REFERENCES processes(id),
    FOREIGN KEY (equipment_id) REFERENCES equipments(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='工单工序表';

-- 生产排程表
CREATE TABLE production_schedules (
    id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
    work_order_process_id BIGINT UNSIGNED NOT NULL COMMENT '工单工序ID',
    equipment_id BIGINT UNSIGNED NOT NULL COMMENT '设备ID',
    scheduled_start DATETIME NOT NULL COMMENT '排程开始时间',
    scheduled_end DATETIME NOT NULL COMMENT '排程结束时间',
    status ENUM('scheduled', 'in_progress', 'completed', 'cancelled') DEFAULT 'scheduled' COMMENT '状态',
    created_by BIGINT UNSIGNED,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_equipment (equipment_id),
    INDEX idx_time (scheduled_start, scheduled_end),
    FOREIGN KEY (work_order_process_id) REFERENCES work_order_processes(id),
    FOREIGN KEY (equipment_id) REFERENCES equipments(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='生产排程表';

-- 生产领料单表
CREATE TABLE material_pickings (
    id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
    picking_no VARCHAR(50) NOT NULL UNIQUE COMMENT '领料单号',
    work_order_id BIGINT UNSIGNED NOT NULL COMMENT '工单ID',
    picking_date DATE NOT NULL COMMENT '领料日期',
    status ENUM('pending', 'partial', 'completed') DEFAULT 'pending' COMMENT '状态',
    remark TEXT COMMENT '备注',
    created_by BIGINT UNSIGNED,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_no (picking_no),
    INDEX idx_work_order (work_order_id),
    FOREIGN KEY (work_order_id) REFERENCES work_orders(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='生产领料单表';

-- 生产领料明细表
CREATE TABLE material_picking_items (
    id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
    picking_id BIGINT UNSIGNED NOT NULL COMMENT '领料单ID',
    material_id BIGINT UNSIGNED NOT NULL COMMENT '物料ID',
    bom_quantity DECIMAL(18,6) NOT NULL COMMENT 'BOM用量',
    planned_quantity DECIMAL(18,6) NOT NULL COMMENT '计划领料量',
    actual_quantity DECIMAL(18,6) DEFAULT 0 COMMENT '实际领料量',
    unit_id BIGINT UNSIGNED NOT NULL COMMENT '单位ID',
    warehouse_id BIGINT UNSIGNED COMMENT '仓库ID',
    batch_no VARCHAR(50) COMMENT '批次号',
    remark TEXT COMMENT '备注',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (picking_id) REFERENCES material_pickings(id) ON DELETE CASCADE,
    FOREIGN KEY (material_id) REFERENCES materials(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='生产领料明细表';

-- 生产报工表
CREATE TABLE production_reports (
    id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
    work_order_id BIGINT UNSIGNED NOT NULL COMMENT '工单ID',
    work_order_process_id BIGINT UNSIGNED NOT NULL COMMENT '工单工序ID',
    report_date DATE NOT NULL COMMENT '报工日期',
    operator_id BIGINT UNSIGNED COMMENT '操作员ID',
    equipment_id BIGINT UNSIGNED COMMENT '设备ID',
    completed_quantity DECIMAL(18,4) NOT NULL COMMENT '完成数量',
    qualified_quantity DECIMAL(18,4) NOT NULL COMMENT '合格数量',
    defect_quantity DECIMAL(18,4) DEFAULT 0 COMMENT '不良数量',
    actual_hours DECIMAL(10,2) COMMENT '实际工时(小时)',
    remark TEXT COMMENT '备注',
    created_by BIGINT UNSIGNED,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    INDEX idx_work_order (work_order_id),
    INDEX idx_process (work_order_process_id),
    INDEX idx_date (report_date),
    FOREIGN KEY (work_order_id) REFERENCES work_orders(id),
    FOREIGN KEY (work_order_process_id) REFERENCES work_order_processes(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='生产报工表';

-- 外协订单表
CREATE TABLE outsource_orders (
    id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
    order_no VARCHAR(50) NOT NULL UNIQUE COMMENT '外协单号',
    work_order_id BIGINT UNSIGNED NOT NULL COMMENT '工单ID',
    work_order_process_id BIGINT UNSIGNED NOT NULL COMMENT '工单工序ID',
    supplier_id BIGINT UNSIGNED NOT NULL COMMENT '外协供应商ID',
    quantity DECIMAL(18,4) NOT NULL COMMENT '外协数量',
    unit_price DECIMAL(18,4) NOT NULL COMMENT '单价',
    amount DECIMAL(18,2) NOT NULL COMMENT '金额',
    delivery_date DATE COMMENT '交期',
    status ENUM('pending', 'sent', 'received', 'completed') DEFAULT 'pending' COMMENT '状态',
    sent_at TIMESTAMP NULL COMMENT '发出时间',
    received_at TIMESTAMP NULL COMMENT '收回时间',
    received_quantity DECIMAL(18,4) DEFAULT 0 COMMENT '收回数量',
    qualified_quantity DECIMAL(18,4) DEFAULT 0 COMMENT '合格数量',
    remark TEXT COMMENT '备注',
    created_by BIGINT UNSIGNED,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_no (order_no),
    INDEX idx_work_order (work_order_id),
    INDEX idx_supplier (supplier_id),
    FOREIGN KEY (work_order_id) REFERENCES work_orders(id),
    FOREIGN KEY (work_order_process_id) REFERENCES work_order_processes(id),
    FOREIGN KEY (supplier_id) REFERENCES suppliers(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='外协订单表';
```

#### 质量管理表

```sql
-- 检验标准表
CREATE TABLE inspection_standards (
    id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
    code VARCHAR(50) NOT NULL UNIQUE COMMENT '标准编码',
    name VARCHAR(200) NOT NULL COMMENT '标准名称',
    inspection_type ENUM('iqc', 'ipqc', 'fqc') NOT NULL COMMENT '检验类型',
    target_type VARCHAR(50) COMMENT '适用对象类型(物料分类/工序/产品)',
    target_id BIGINT UNSIGNED COMMENT '适用对象ID',
    remark TEXT COMMENT '备注',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_type (inspection_type)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='检验标准表';

-- 检验项目表
CREATE TABLE inspection_items (
    id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
    standard_id BIGINT UNSIGNED NOT NULL COMMENT '标准ID',
    item_name VARCHAR(200) NOT NULL COMMENT '检验项目名称',
    item_type ENUM('quantitative', 'qualitative') NOT NULL COMMENT '项目类型',
    spec_value VARCHAR(200) COMMENT '规格值',
    upper_limit DECIMAL(18,4) COMMENT '上限',
    lower_limit DECIMAL(18,4) COMMENT '下限',
    unit VARCHAR(50) COMMENT '单位',
    inspection_method VARCHAR(500) COMMENT '检验方法',
    sort_order INT DEFAULT 0 COMMENT '排序',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (standard_id) REFERENCES inspection_standards(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='检验项目表';

-- 来料检验单表
CREATE TABLE iqc_inspections (
    id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
    inspection_no VARCHAR(50) NOT NULL UNIQUE COMMENT '检验单号',
    receipt_id BIGINT UNSIGNED NOT NULL COMMENT '采购入库单ID',
    material_id BIGINT UNSIGNED NOT NULL COMMENT '物料ID',
    supplier_id BIGINT UNSIGNED NOT NULL COMMENT '供应商ID',
    batch_no VARCHAR(50) COMMENT '批次号',
    inspection_quantity DECIMAL(18,4) NOT NULL COMMENT '检验数量',
    sample_quantity DECIMAL(18,4) COMMENT '抽样数量',
    inspection_date DATE NOT NULL COMMENT '检验日期',
    inspector_id BIGINT UNSIGNED COMMENT '检验员ID',
    result ENUM('pass', 'fail', 'concession') COMMENT '检验结果',
    remark TEXT COMMENT '备注',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_no (inspection_no),
    INDEX idx_receipt (receipt_id),
    INDEX idx_supplier (supplier_id),
    FOREIGN KEY (receipt_id) REFERENCES purchase_receipts(id),
    FOREIGN KEY (material_id) REFERENCES materials(id),
    FOREIGN KEY (supplier_id) REFERENCES suppliers(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='来料检验单表';

-- 来料检验明细表
CREATE TABLE iqc_inspection_details (
    id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
    inspection_id BIGINT UNSIGNED NOT NULL COMMENT '检验单ID',
    item_id BIGINT UNSIGNED NOT NULL COMMENT '检验项目ID',
    item_name VARCHAR(200) NOT NULL COMMENT '检验项目名称',
    spec_value VARCHAR(200) COMMENT '规格值',
    actual_value VARCHAR(200) COMMENT '实测值',
    result ENUM('pass', 'fail') COMMENT '结果',
    remark TEXT COMMENT '备注',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (inspection_id) REFERENCES iqc_inspections(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='来料检验明细表';

-- 过程检验单表
CREATE TABLE ipqc_inspections (
    id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
    inspection_no VARCHAR(50) NOT NULL UNIQUE COMMENT '检验单号',
    work_order_id BIGINT UNSIGNED NOT NULL COMMENT '工单ID',
    work_order_process_id BIGINT UNSIGNED NOT NULL COMMENT '工单工序ID',
    inspection_type ENUM('first', 'patrol', 'last') NOT NULL COMMENT '检验类型',
    inspection_date DATE NOT NULL COMMENT '检验日期',
    inspector_id BIGINT UNSIGNED COMMENT '检验员ID',
    equipment_id BIGINT UNSIGNED COMMENT '设备ID',
    operator_id BIGINT UNSIGNED COMMENT '操作员ID',
    result ENUM('pass', 'fail') COMMENT '检验结果',
    remark TEXT COMMENT '备注',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_no (inspection_no),
    INDEX idx_work_order (work_order_id),
    FOREIGN KEY (work_order_id) REFERENCES work_orders(id),
    FOREIGN KEY (work_order_process_id) REFERENCES work_order_processes(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='过程检验单表';

-- 过程检验明细表
CREATE TABLE ipqc_inspection_details (
    id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
    inspection_id BIGINT UNSIGNED NOT NULL COMMENT '检验单ID',
    item_name VARCHAR(200) NOT NULL COMMENT '检验项目名称',
    spec_value VARCHAR(200) COMMENT '规格值',
    actual_value VARCHAR(200) COMMENT '实测值',
    result ENUM('pass', 'fail') COMMENT '结果',
    remark TEXT COMMENT '备注',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (inspection_id) REFERENCES ipqc_inspections(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='过程检验明细表';

-- 成品检验单表
CREATE TABLE fqc_inspections (
    id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
    inspection_no VARCHAR(50) NOT NULL UNIQUE COMMENT '检验单号',
    work_order_id BIGINT UNSIGNED NOT NULL COMMENT '工单ID',
    product_id BIGINT UNSIGNED NOT NULL COMMENT '产品ID',
    batch_no VARCHAR(50) COMMENT '批次号',
    inspection_quantity DECIMAL(18,4) NOT NULL COMMENT '检验数量',
    sample_quantity DECIMAL(18,4) COMMENT '抽样数量',
    inspection_method ENUM('sampling', 'full') DEFAULT 'sampling' COMMENT '检验方式',
    inspection_date DATE NOT NULL COMMENT '检验日期',
    inspector_id BIGINT UNSIGNED COMMENT '检验员ID',
    result ENUM('pass', 'fail', 'concession') COMMENT '检验结果',
    remark TEXT COMMENT '备注',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_no (inspection_no),
    INDEX idx_work_order (work_order_id),
    FOREIGN KEY (work_order_id) REFERENCES work_orders(id),
    FOREIGN KEY (product_id) REFERENCES products(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='成品检验单表';

-- 成品检验明细表
CREATE TABLE fqc_inspection_details (
    id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
    inspection_id BIGINT UNSIGNED NOT NULL COMMENT '检验单ID',
    item_name VARCHAR(200) NOT NULL COMMENT '检验项目名称',
    spec_value VARCHAR(200) COMMENT '规格值',
    actual_value VARCHAR(200) COMMENT '实测值',
    result ENUM('pass', 'fail') COMMENT '结果',
    remark TEXT COMMENT '备注',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (inspection_id) REFERENCES fqc_inspections(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='成品检验明细表';

-- 不良品处理单表
CREATE TABLE ncr_records (
    id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
    ncr_no VARCHAR(50) NOT NULL UNIQUE COMMENT '处理单号',
    source_type ENUM('iqc', 'ipqc', 'fqc', 'other') NOT NULL COMMENT '来源类型',
    source_id BIGINT UNSIGNED COMMENT '来源单据ID',
    product_id BIGINT UNSIGNED COMMENT '产品ID',
    material_id BIGINT UNSIGNED COMMENT '物料ID',
    defect_quantity DECIMAL(18,4) NOT NULL COMMENT '不良数量',
    defect_reason TEXT COMMENT '不良原因',
    defect_type VARCHAR(100) COMMENT '不良类型',
    disposition ENUM('rework', 'scrap', 'concession', 'return') COMMENT '处理方式',
    disposition_quantity DECIMAL(18,4) COMMENT '处理数量',
    status ENUM('pending', 'processing', 'completed') DEFAULT 'pending' COMMENT '状态',
    approved_by BIGINT UNSIGNED COMMENT '审批人',
    approved_at TIMESTAMP NULL COMMENT '审批时间',
    remark TEXT COMMENT '备注',
    created_by BIGINT UNSIGNED,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_no (ncr_no),
    INDEX idx_status (status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='不良品处理单表';
```

#### 财务管理表

```sql
-- 应收账款表
CREATE TABLE account_receivables (
    id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
    ar_no VARCHAR(50) NOT NULL UNIQUE COMMENT '应收单号',
    customer_id BIGINT UNSIGNED NOT NULL COMMENT '客户ID',
    sales_order_id BIGINT UNSIGNED COMMENT '销售订单ID',
    outbound_order_id BIGINT UNSIGNED COMMENT '出库单ID',
    ar_date DATE NOT NULL COMMENT '应收日期',
    amount DECIMAL(18,2) NOT NULL COMMENT '应收金额',
    received_amount DECIMAL(18,2) DEFAULT 0 COMMENT '已收金额',
    balance DECIMAL(18,2) NOT NULL COMMENT '余额',
    due_date DATE COMMENT '到期日',
    status ENUM('pending', 'partial', 'completed') DEFAULT 'pending' COMMENT '状态',
    remark TEXT COMMENT '备注',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_no (ar_no),
    INDEX idx_customer (customer_id),
    INDEX idx_status (status),
    FOREIGN KEY (customer_id) REFERENCES customers(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='应收账款表';

-- 应付账款表
CREATE TABLE account_payables (
    id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
    ap_no VARCHAR(50) NOT NULL UNIQUE COMMENT '应付单号',
    supplier_id BIGINT UNSIGNED NOT NULL COMMENT '供应商ID',
    purchase_order_id BIGINT UNSIGNED COMMENT '采购订单ID',
    receipt_id BIGINT UNSIGNED COMMENT '入库单ID',
    ap_date DATE NOT NULL COMMENT '应付日期',
    amount DECIMAL(18,2) NOT NULL COMMENT '应付金额',
    paid_amount DECIMAL(18,2) DEFAULT 0 COMMENT '已付金额',
    balance DECIMAL(18,2) NOT NULL COMMENT '余额',
    due_date DATE COMMENT '到期日',
    status ENUM('pending', 'partial', 'completed') DEFAULT 'pending' COMMENT '状态',
    remark TEXT COMMENT '备注',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_no (ap_no),
    INDEX idx_supplier (supplier_id),
    INDEX idx_status (status),
    FOREIGN KEY (supplier_id) REFERENCES suppliers(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='应付账款表';

-- 收款单表
CREATE TABLE receipts (
    id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
    receipt_no VARCHAR(50) NOT NULL UNIQUE COMMENT '收款单号',
    customer_id BIGINT UNSIGNED NOT NULL COMMENT '客户ID',
    receipt_date DATE NOT NULL COMMENT '收款日期',
    amount DECIMAL(18,2) NOT NULL COMMENT '收款金额',
    payment_method ENUM('cash', 'transfer', 'check', 'acceptance') NOT NULL COMMENT '收款方式',
    bank_account VARCHAR(100) COMMENT '银行账号',
    status ENUM('pending', 'confirmed') DEFAULT 'pending' COMMENT '状态',
    confirmed_by BIGINT UNSIGNED COMMENT '确认人',
    confirmed_at TIMESTAMP NULL COMMENT '确认时间',
    remark TEXT COMMENT '备注',
    created_by BIGINT UNSIGNED,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_no (receipt_no),
    INDEX idx_customer (customer_id),
    FOREIGN KEY (customer_id) REFERENCES customers(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='收款单表';

-- 收款核销表
CREATE TABLE receipt_writeoffs (
    id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
    receipt_id BIGINT UNSIGNED NOT NULL COMMENT '收款单ID',
    ar_id BIGINT UNSIGNED NOT NULL COMMENT '应收单ID',
    writeoff_amount DECIMAL(18,2) NOT NULL COMMENT '核销金额',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (receipt_id) REFERENCES receipts(id),
    FOREIGN KEY (ar_id) REFERENCES account_receivables(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='收款核销表';

-- 付款单表
CREATE TABLE payments (
    id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
    payment_no VARCHAR(50) NOT NULL UNIQUE COMMENT '付款单号',
    supplier_id BIGINT UNSIGNED NOT NULL COMMENT '供应商ID',
    payment_date DATE NOT NULL COMMENT '付款日期',
    amount DECIMAL(18,2) NOT NULL COMMENT '付款金额',
    payment_method ENUM('cash', 'transfer', 'check', 'acceptance') NOT NULL COMMENT '付款方式',
    bank_account VARCHAR(100) COMMENT '银行账号',
    status ENUM('pending', 'approved', 'confirmed') DEFAULT 'pending' COMMENT '状态',
    approved_by BIGINT UNSIGNED COMMENT '审批人',
    approved_at TIMESTAMP NULL COMMENT '审批时间',
    confirmed_by BIGINT UNSIGNED COMMENT '确认人',
    confirmed_at TIMESTAMP NULL COMMENT '确认时间',
    remark TEXT COMMENT '备注',
    created_by BIGINT UNSIGNED,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_no (payment_no),
    INDEX idx_supplier (supplier_id),
    FOREIGN KEY (supplier_id) REFERENCES suppliers(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='付款单表';

-- 付款核销表
CREATE TABLE payment_writeoffs (
    id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
    payment_id BIGINT UNSIGNED NOT NULL COMMENT '付款单ID',
    ap_id BIGINT UNSIGNED NOT NULL COMMENT '应付单ID',
    writeoff_amount DECIMAL(18,2) NOT NULL COMMENT '核销金额',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (payment_id) REFERENCES payments(id),
    FOREIGN KEY (ap_id) REFERENCES account_payables(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='付款核销表';

-- 发票表
CREATE TABLE invoices (
    id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
    invoice_no VARCHAR(50) NOT NULL COMMENT '发票号',
    invoice_type ENUM('sales', 'purchase') NOT NULL COMMENT '发票类型',
    customer_id BIGINT UNSIGNED COMMENT '客户ID',
    supplier_id BIGINT UNSIGNED COMMENT '供应商ID',
    invoice_date DATE NOT NULL COMMENT '开票/收票日期',
    amount DECIMAL(18,2) NOT NULL COMMENT '金额',
    tax_amount DECIMAL(18,2) NOT NULL COMMENT '税额',
    total_amount DECIMAL(18,2) NOT NULL COMMENT '价税合计',
    tax_rate DECIMAL(5,2) COMMENT '税率(%)',
    status ENUM('pending', 'issued', 'cancelled') DEFAULT 'pending' COMMENT '状态',
    related_order_id BIGINT UNSIGNED COMMENT '关联单据ID',
    remark TEXT COMMENT '备注',
    created_by BIGINT UNSIGNED,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_no (invoice_no),
    INDEX idx_type (invoice_type),
    INDEX idx_customer (customer_id),
    INDEX idx_supplier (supplier_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='发票表';

-- 工单成本表
CREATE TABLE work_order_costs (
    id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
    work_order_id BIGINT UNSIGNED NOT NULL UNIQUE COMMENT '工单ID',
    material_cost DECIMAL(18,2) DEFAULT 0 COMMENT '材料成本',
    labor_cost DECIMAL(18,2) DEFAULT 0 COMMENT '人工成本',
    overhead_cost DECIMAL(18,2) DEFAULT 0 COMMENT '制造费用',
    outsource_cost DECIMAL(18,2) DEFAULT 0 COMMENT '外协成本',
    total_cost DECIMAL(18,2) DEFAULT 0 COMMENT '总成本',
    unit_cost DECIMAL(18,4) DEFAULT 0 COMMENT '单位成本',
    calculated_at TIMESTAMP NULL COMMENT '计算时间',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    FOREIGN KEY (work_order_id) REFERENCES work_orders(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='工单成本表';

-- 打样单表
CREATE TABLE sample_orders (
    id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
    sample_no VARCHAR(50) NOT NULL UNIQUE COMMENT '打样单号',
    customer_id BIGINT UNSIGNED NOT NULL COMMENT '客户ID',
    product_name VARCHAR(200) NOT NULL COMMENT '产品名称',
    sample_type ENUM('digital', 'machine') NOT NULL COMMENT '打样类型',
    spec VARCHAR(500) COMMENT '规格要求',
    process_requirement TEXT COMMENT '工艺要求',
    sample_fee DECIMAL(18,2) DEFAULT 0 COMMENT '打样费用',
    status ENUM('pending', 'sampling', 'confirming', 'confirmed', 'cancelled') DEFAULT 'pending' COMMENT '状态',
    confirmed_at TIMESTAMP NULL COMMENT '确认时间',
    confirm_result TEXT COMMENT '确认结果',
    remark TEXT COMMENT '备注',
    created_by BIGINT UNSIGNED,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_no (sample_no),
    INDEX idx_customer (customer_id),
    INDEX idx_status (status),
    FOREIGN KEY (customer_id) REFERENCES customers(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='打样单表';

-- 刀模表
CREATE TABLE die_molds (
    id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
    mold_no VARCHAR(50) NOT NULL UNIQUE COMMENT '刀模编号',
    product_id BIGINT UNSIGNED COMMENT '适用产品ID',
    mold_size VARCHAR(100) COMMENT '刀模尺寸',
    mold_fee DECIMAL(18,2) DEFAULT 0 COMMENT '刀模费用',
    status ENUM('in_use', 'scrapped', 'lent') DEFAULT 'in_use' COMMENT '状态',
    storage_location VARCHAR(200) COMMENT '存放位置',
    remark TEXT COMMENT '备注',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_no (mold_no),
    INDEX idx_product (product_id),
    FOREIGN KEY (product_id) REFERENCES products(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='刀模表';

-- 刀模适用产品关联表
CREATE TABLE die_mold_products (
    id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
    mold_id BIGINT UNSIGNED NOT NULL COMMENT '刀模ID',
    product_id BIGINT UNSIGNED NOT NULL COMMENT '产品ID',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE KEY uk_mold_product (mold_id, product_id),
    FOREIGN KEY (mold_id) REFERENCES die_molds(id) ON DELETE CASCADE,
    FOREIGN KEY (product_id) REFERENCES products(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='刀模适用产品关联表';

-- 物料库存表
CREATE TABLE material_inventory (
    id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
    material_id BIGINT UNSIGNED NOT NULL COMMENT '物料ID',
    warehouse_id BIGINT UNSIGNED NOT NULL COMMENT '仓库ID',
    location_id BIGINT UNSIGNED COMMENT '库位ID',
    batch_no VARCHAR(50) COMMENT '批次号',
    quantity DECIMAL(18,4) NOT NULL DEFAULT 0 COMMENT '数量',
    unit_id BIGINT UNSIGNED NOT NULL COMMENT '单位ID',
    production_date DATE COMMENT '生产日期',
    expiry_date DATE COMMENT '有效期',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_material (material_id),
    INDEX idx_warehouse (warehouse_id),
    INDEX idx_batch (batch_no),
    FOREIGN KEY (material_id) REFERENCES materials(id),
    FOREIGN KEY (warehouse_id) REFERENCES warehouses(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='物料库存表';
```


## 正确性属性

*正确性属性是系统在所有有效执行中应保持为真的特征或行为——本质上是关于系统应该做什么的形式化陈述。属性作为人类可读规范和机器可验证正确性保证之间的桥梁。*

### Property 1: 供应商编码唯一性
*For any* 两个供应商记录，如果它们的ID不同，则它们的编码必须不同
**Validates: Requirements 1.8**

### Property 2: 供应商删除保护
*For any* 供应商，如果该供应商存在关联的采购订单记录，则删除操作必须失败
**Validates: Requirements 1.9**

### Property 3: 物料编码唯一性
*For any* 两个物料记录，如果它们的ID不同，则它们的编码必须不同
**Validates: Requirements 2.8**

### Property 4: 物料删除保护
*For any* 物料，如果该物料存在库存记录或BOM使用记录，则删除操作必须失败
**Validates: Requirements 2.9**

### Property 5: 纸张每令重量计算
*For any* 纸张物料，给定克重(g/m²)、长度(mm)和宽度(mm)，每令重量 = 克重 × 长度 × 宽度 × 500 / 1000000000 (kg)
**Validates: Requirements 2.1.5**

### Property 6: 单位换算往返一致性
*For any* 物料数量和单位换算，从单位A换算到单位B再换算回单位A，结果应等于原始数量（在精度范围内）
**Validates: Requirements 3.3**

### Property 7: BOM成本计算正确性
*For any* BOM，其材料成本等于所有BOM明细的（物料单价 × 用量 × (1 + 损耗率)）之和
**Validates: Requirements 11.9**

### Property 8: BOM物料需求反算正确性
*For any* BOM和生产数量，每种物料的需求量 = BOM用量 × 生产数量 × (1 + 损耗率)
**Validates: Requirements 11.10**

### Property 9: 报价单成本计算一致性
*For any* 报价单明细，总金额 = 材料成本 + 加工成本 + 版费 + 刀模费 + 其他费用，再乘以(1 + 利润率)
**Validates: Requirements 7.4, 7.5, 7.6**

### Property 10: 订单状态转换规则
*For any* 销售订单，只有当审核状态为"已审核"时，才能生成生产工单
**Validates: Requirements 8.9**

### Property 11: 采购订单到货进度更新
*For any* 采购订单，其到货进度 = 所有入库明细的实际入库数量之和 / 订单数量
**Validates: Requirements 10.1.7**

### Property 12: 工单物料需求计算
*For any* 生产工单，其物料需求 = BOM用量 × 工单数量 × (1 + 损耗率)
**Validates: Requirements 13.4**

### Property 13: 工单状态自动完成
*For any* 生产工单，当所有工序的完成数量都达到计划数量时，工单状态自动更新为"已完成"
**Validates: Requirements 13.12**

### Property 14: 领料库存扣减
*For any* 领料单确认操作，确认后物料库存 = 确认前库存 - 领料数量
**Validates: Requirements 13.2.6**

### Property 15: 领料库存不足阻止
*For any* 领料申请，如果申请数量 > 可用库存，则领料操作必须失败
**Validates: Requirements 13.2.7**

### Property 16: 工序完成状态更新
*For any* 工单工序，当累计报工完成数量 >= 计划数量时，工序状态自动更新为"已完成"
**Validates: Requirements 13.3.7**

### Property 17: 实际损耗率计算
*For any* 工单工序，实际损耗率 = (投入数量 - 合格数量) / 投入数量 × 100%
**Validates: Requirements 13.5.2**

### Property 18: 供应商质量合格率计算
*For any* 供应商，其来料合格率 = 合格批次数 / 总检验批次数 × 100%
**Validates: Requirements 14.10**

### Property 19: 应收账款自动生成
*For any* 销售出库单确认，系统必须自动生成对应的应收账款记录，金额等于出库金额
**Validates: Requirements 15.1**

### Property 20: 信用额度预警
*For any* 客户，当其应收余额 > 信用额度时，系统必须触发预警
**Validates: Requirements 15.5**

### Property 21: 收款核销正确性
*For any* 收款核销操作，核销后应收余额 = 核销前余额 - 核销金额，且核销金额 <= 收款金额
**Validates: Requirements 15.2.6**

### Property 22: 应收账龄分析正确性
*For any* 应收账款，其账龄 = 当前日期 - 应收日期，且正确归入对应账龄区间
**Validates: Requirements 15.3**

### Property 23: 工单材料成本计算
*For any* 工单，其材料成本 = 所有领料明细的（物料单价 × 实际领料数量）之和
**Validates: Requirements 15.5.2**

### Property 24: 工单人工成本计算
*For any* 工单，其人工成本 = 所有报工记录的（实际工时 × 工时单价）之和
**Validates: Requirements 15.5.3**

### Property 25: 产品单位成本计算
*For any* 工单，其单位成本 = 总成本 / 完成数量
**Validates: Requirements 15.5.6**

### Property 26: 库存数据一致性
*For any* 物料，ERP系统中的库存数量必须与WMS系统中的库存数量保持一致
**Validates: Requirements 18.6**

## 错误处理

### 业务错误处理

| 错误场景 | 错误码 | 处理方式 |
|---------|--------|---------|
| 供应商编码重复 | ERR_SUPPLIER_CODE_EXISTS | 返回错误，提示编码已存在 |
| 删除有采购记录的供应商 | ERR_SUPPLIER_HAS_ORDERS | 返回错误，提示存在关联数据 |
| 物料编码重复 | ERR_MATERIAL_CODE_EXISTS | 返回错误，提示编码已存在 |
| 删除有库存的物料 | ERR_MATERIAL_HAS_INVENTORY | 返回错误，提示存在库存 |
| BOM审批状态不允许修改 | ERR_BOM_STATUS_INVALID | 返回错误，提示当前状态不允许操作 |
| 工单状态不允许操作 | ERR_WORK_ORDER_STATUS_INVALID | 返回错误，提示当前状态不允许操作 |
| 库存不足 | ERR_INSUFFICIENT_INVENTORY | 返回错误，提示库存不足 |
| 超领需要审批 | ERR_OVER_PICKING_NEED_APPROVAL | 返回错误，提示需要审批 |
| 信用额度超限 | ERR_CREDIT_LIMIT_EXCEEDED | 返回警告，允许继续但记录预警 |
| 核销金额超过余额 | ERR_WRITEOFF_EXCEEDS_BALANCE | 返回错误，提示核销金额超过余额 |

### 系统错误处理

| 错误场景 | 处理方式 |
|---------|---------|
| 数据库连接失败 | 重试3次，失败后返回服务不可用错误 |
| 事务提交失败 | 回滚事务，返回操作失败错误 |
| WMS系统调用失败 | 记录日志，返回集成错误，支持重试 |
| 并发冲突 | 使用乐观锁，冲突时返回错误提示重试 |

## 测试策略

### 单元测试

- 测试各Service层的业务逻辑
- 测试计算函数（成本计算、损耗率计算、单位换算等）
- 测试状态转换逻辑
- 覆盖边界条件和异常情况

### 属性测试

使用Go的`testing/quick`包或`gopter`库进行属性测试：

- 每个属性测试运行至少100次迭代
- 测试标签格式：`Feature: printing-erp-system, Property N: {property_text}`
- 重点测试：
  - 编码唯一性约束
  - 成本计算正确性
  - 库存操作一致性
  - 状态转换规则
  - 账款核销正确性

### 集成测试

- 测试ERP与WMS系统的数据同步
- 测试完整业务流程（询价→报价→订单→生产→出库→收款）
- 测试并发操作场景

### 测试数据生成

```go
// 生成随机供应商
func GenerateRandomSupplier() *Supplier {
    return &Supplier{
        Code:      generateRandomCode("SUP"),
        Name:      generateRandomString(10),
        Type:      randomChoice([]string{"paper", "ink", "auxiliary", "comprehensive"}),
        Grade:     randomChoice([]string{"A", "B", "C", "D"}),
        Status:    "qualified",
    }
}

// 生成随机物料
func GenerateRandomMaterial() *Material {
    return &Material{
        Code:         generateRandomCode("MAT"),
        Name:         generateRandomString(10),
        MaterialType: randomChoice([]string{"paper", "ink", "auxiliary", "packaging"}),
        BaseUnitID:   randomUint(1, 10),
    }
}

// 生成随机BOM明细
func GenerateRandomBOMItem() *BOMItem {
    return &BOMItem{
        MaterialID: randomUint(1, 100),
        Quantity:   randomFloat(0.1, 100),
        LossRate:   randomFloat(0, 10),
    }
}
```
