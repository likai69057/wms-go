# 实施计划：纸制品印刷加工行业ERP系统

## 概述

本实施计划将ERP系统开发分解为可执行的编码任务，按模块逐步实现。技术栈：Go + Gin后端，Vue3 + Element Plus PC端。任务按依赖关系排序，确保增量开发和持续集成。

## 任务列表

- [x] 1. 基础数据模块开发
  - [x] 1.1 创建数据库迁移文件
    - 创建suppliers、material_categories、units、unit_conversions、materials、processes、equipments表
    - 创建相关索引和外键约束
    - _Requirements: 1, 2, 3, 4, 5_

  - [x] 1.2 实现供应商管理后端
    - 创建Supplier模型和Repository
    - 实现SupplierService（CRUD、查询、统计）
    - 实现SupplierHandler（API接口）
    - _Requirements: 1.1-1.10_

  - [x] 1.3 编写供应商管理属性测试
    - **Property 1: 供应商编码唯一性**
    - **Property 2: 供应商删除保护**
    - **Validates: Requirements 1.8, 1.9**

  - [x] 1.4 实现物料管理后端
    - 创建Material、MaterialCategory模型和Repository
    - 实现MaterialService（CRUD、查询、单位换算、纸张重量计算）
    - 实现MaterialHandler（API接口）
    - _Requirements: 2.1-2.9, 2.1.1-2.1.6, 2.2.1-2.2.6, 2.3.1-2.3.5_

  - [x] 1.5 编写物料管理属性测试
    - **Property 3: 物料编码唯一性**
    - **Property 4: 物料删除保护**
    - **Property 5: 纸张每令重量计算**
    - **Validates: Requirements 2.8, 2.9, 2.1.5**

  - [x] 1.6 实现计量单位管理后端
    - 创建Unit、UnitConversion模型和Repository
    - 实现UnitService（CRUD、换算）
    - 实现UnitHandler（API接口）
    - _Requirements: 3.1-3.6_

  - [x] 1.7 编写单位换算属性测试
    - **Property 6: 单位换算往返一致性**
    - **Validates: Requirements 3.3**

  - [x] 1.8 实现工序管理后端
    - 创建Process模型和Repository
    - 实现ProcessService（CRUD、查询）
    - 实现ProcessHandler（API接口）
    - _Requirements: 4.1-4.10_

  - [x] 1.9 实现设备管理后端
    - 创建Equipment模型和Repository
    - 实现EquipmentService（CRUD、查询、维护记录）
    - 实现EquipmentHandler（API接口）
    - _Requirements: 5.1-5.9_

  - [x] 1.10 实现基础数据模块前端
    - 创建供应商管理页面（列表、表单、详情）
    - 创建物料管理页面（列表、表单、详情，支持纸张/油墨/辅料特有字段）
    - 创建计量单位管理页面
    - 创建工序管理页面
    - 创建设备管理页面
    - _Requirements: 1-5_

- [ ] 2. 检查点 - 基础数据模块完成
  - 确保所有测试通过，如有问题请询问用户

- [ ] 3. 销售管理模块开发
  - [ ] 3.1 创建销售管理数据库迁移
    - 创建inquiries、inquiry_items、quotations、quotation_items表
    - 创建sales_order_ext、sales_order_item_process、shipment_plans表
    - _Requirements: 6, 7, 8_

  - [ ] 3.2 实现询价管理后端
    - 创建Inquiry、InquiryItem模型和Repository
    - 实现InquiryService（CRUD、状态管理、转报价）
    - 实现InquiryHandler（API接口）
    - _Requirements: 6.1-6.9_

  - [ ] 3.3 实现报价管理后端
    - 创建Quotation、QuotationItem模型和Repository
    - 实现QuotationService（CRUD、成本计算、转订单、版本管理）
    - 实现QuotationHandler（API接口）
    - _Requirements: 7.1-7.13_

  - [ ] 3.4 编写报价成本计算属性测试
    - **Property 9: 报价单成本计算一致性**
    - **Validates: Requirements 7.4, 7.5, 7.6**

  - [ ] 3.5 扩展销售订单管理后端
    - 创建SalesOrderExt、SalesOrderItemProcess模型
    - 扩展SalesOrderService（工艺要求、审核流程、生产进度）
    - 扩展SalesOrderHandler（新增API接口）
    - _Requirements: 8.1-8.11_

  - [ ] 3.6 编写订单状态转换属性测试
    - **Property 10: 订单状态转换规则**
    - **Validates: Requirements 8.9**

  - [ ] 3.7 实现订单变更管理后端
    - 创建OrderChange模型和Repository
    - 实现OrderChangeService（变更申请、审批、影响分析）
    - 实现OrderChangeHandler（API接口）
    - _Requirements: 8.1.1-8.1.8_

  - [ ] 3.8 实现发货计划管理后端
    - 创建ShipmentPlan模型和Repository
    - 实现ShipmentPlanService（CRUD、生成出库单、提醒）
    - 实现ShipmentPlanHandler（API接口）
    - _Requirements: 8.2.1-8.2.8_

  - [ ] 3.9 实现销售退货管理后端
    - 创建SalesReturn模型和Repository
    - 实现SalesReturnService（退货申请、审批、入库、财务处理）
    - 实现SalesReturnHandler（API接口）
    - _Requirements: 8.3.1-8.3.8_

  - [ ] 3.10 实现销售管理模块前端
    - 创建询价管理页面
    - 创建报价管理页面（含工艺报价计算器）
    - 扩展销售订单页面（工艺要求、审核流程）
    - 创建订单变更页面
    - 创建发货计划页面
    - 创建销售退货页面
    - _Requirements: 6, 7, 8_

- [ ] 4. 检查点 - 销售管理模块完成
  - 确保所有测试通过，如有问题请询问用户

- [ ] 5. 采购管理模块开发
  - [ ] 5.1 创建采购管理数据库迁移
    - 创建purchase_requests、purchase_request_items表
    - 创建purchase_orders、purchase_order_items表
    - 创建purchase_receipts、purchase_receipt_items表
    - _Requirements: 9, 10_

  - [ ] 5.2 实现采购申请管理后端
    - 创建PurchaseRequest、PurchaseRequestItem模型和Repository
    - 实现PurchaseRequestService（CRUD、审批、转采购订单）
    - 实现PurchaseRequestHandler（API接口）
    - _Requirements: 9.1-9.9_

  - [ ] 5.3 实现采购订单管理后端
    - 创建PurchaseOrder、PurchaseOrderItem模型和Repository
    - 实现PurchaseOrderService（CRUD、审批、到货跟踪）
    - 实现PurchaseOrderHandler（API接口）
    - _Requirements: 10.1-10.10_

  - [ ] 5.4 实现采购入库管理后端
    - 创建PurchaseReceipt、PurchaseReceiptItem模型和Repository
    - 实现PurchaseReceiptService（入库、库存更新、订单进度更新）
    - 实现PurchaseReceiptHandler（API接口）
    - 与WMS系统入库功能集成
    - _Requirements: 10.1.1-10.1.10_

  - [ ] 5.5 编写采购入库属性测试
    - **Property 11: 采购订单到货进度更新**
    - **Validates: Requirements 10.1.7**

  - [ ] 5.6 实现采购退货管理后端
    - 创建PurchaseReturn模型和Repository
    - 实现PurchaseReturnService（退货、库存扣减、应付更新）
    - 实现PurchaseReturnHandler（API接口）
    - _Requirements: 10.2.1-10.2.7_

  - [ ] 5.7 实现供应商对账管理后端
    - 实现SupplierReconciliationService（对账单生成、明细对账）
    - 实现SupplierReconciliationHandler（API接口）
    - _Requirements: 10.3.1-10.3.7_

  - [ ] 5.8 实现采购管理模块前端
    - 创建采购申请页面
    - 创建采购订单页面
    - 创建采购入库页面
    - 创建采购退货页面
    - 创建供应商对账页面
    - 创建供应商报价管理页面
    - _Requirements: 9, 10_

  - [ ] 5.9 实现供应商报价管理后端
    - 创建SupplierQuotation模型和Repository
    - 实现SupplierQuotationService（CRUD、过期自动标记、比价查询、历史趋势、纸质价格计算）
    - 实现SupplierQuotationHandler（API接口）
    - _Requirements: 10.4.1-10.4.12_

  - [ ] 5.10 编写供应商报价属性测试
    - **Property 27: 报价过期自动标记**
    - **Property 28: 纸质报价单价计算正确性（吨价公式：长m×宽m×克重×吨价/1000000，平方价公式：长m×宽m×平方价）**
    - **Validates: Requirements 10.4.6, 10.4.12**

- [ ] 6. 检查点 - 采购管理模块完成
  - 确保所有测试通过，如有问题请询问用户

- [ ] 7. 生产管理模块开发 - BOM和工艺路线
  - [ ] 7.1 创建BOM和工艺路线数据库迁移
    - 创建boms、bom_items表
    - 创建routings、routing_steps表
    - _Requirements: 11, 12_

  - [ ] 7.2 实现BOM管理后端
    - 创建BOM、BOMItem模型和Repository
    - 实现BOMService（CRUD、版本管理、复制、成本计算、物料需求反算、审批）
    - 实现BOMHandler（API接口）
    - _Requirements: 11.1-11.10_

  - [ ] 7.3 编写BOM计算属性测试
    - **Property 7: BOM成本计算正确性**
    - **Property 8: BOM物料需求反算正确性**
    - **Validates: Requirements 11.9, 11.10**

  - [ ] 7.4 实现工艺路线管理后端
    - 创建Routing、RoutingStep模型和Repository
    - 实现RoutingService（CRUD、版本管理、复制、工时成本计算）
    - 实现RoutingHandler（API接口）
    - _Requirements: 12.1-12.9_

  - [ ] 7.5 实现BOM和工艺路线前端
    - 创建BOM管理页面（树形结构展示、版本管理）
    - 创建工艺路线管理页面（工序流程图）
    - _Requirements: 11, 12_

- [ ] 8. 生产管理模块开发 - 工单和排程
  - [ ] 8.1 创建工单和排程数据库迁移
    - 创建work_orders、work_order_processes表
    - 创建production_schedules表
    - _Requirements: 13, 13.1_

  - [ ] 8.2 实现生产工单管理后端
    - 创建WorkOrder、WorkOrderProcess模型和Repository
    - 实现WorkOrderService（CRUD、从订单生成、状态管理、进度跟踪）
    - 实现WorkOrderHandler（API接口）
    - _Requirements: 13.1-13.12_

  - [ ] 8.3 编写工单状态属性测试
    - **Property 12: 工单物料需求计算**
    - **Property 13: 工单状态自动完成**
    - **Validates: Requirements 13.4, 13.12**

  - [ ] 8.4 实现生产排程管理后端
    - 创建ProductionSchedule模型和Repository
    - 实现ProductionScheduleService（排程、自动排程、冲突检测、负荷率计算）
    - 实现ProductionScheduleHandler（API接口）
    - _Requirements: 13.1.1-13.1.11_

  - [ ] 8.5 实现工单和排程前端
    - 创建工单管理页面（列表、详情、工序进度）
    - 创建排程管理页面（甘特图、设备日历、拖拽排程）
    - _Requirements: 13, 13.1_

- [ ] 9. 生产管理模块开发 - 领料和报工
  - [ ] 9.1 创建领料和报工数据库迁移
    - 创建material_pickings、material_picking_items表
    - 创建production_reports表
    - _Requirements: 13.2, 13.3_

  - [ ] 9.2 实现生产领料管理后端
    - 创建MaterialPicking、MaterialPickingItem模型和Repository
    - 实现MaterialPickingService（领料单生成、库存扣减、超领审批、退料）
    - 实现MaterialPickingHandler（API接口）
    - 与WMS系统出库功能集成
    - _Requirements: 13.2.1-13.2.11_

  - [ ] 9.3 编写领料库存属性测试
    - **Property 14: 领料库存扣减**
    - **Property 15: 领料库存不足阻止**
    - **Validates: Requirements 13.2.6, 13.2.7**

  - [ ] 9.4 实现生产报工管理后端
    - 创建ProductionReport模型和Repository
    - 实现ProductionReportService（报工、进度计算、损耗率计算）
    - 实现ProductionReportHandler（API接口）
    - _Requirements: 13.3.1-13.3.10_

  - [ ] 9.5 编写报工属性测试
    - **Property 16: 工序完成状态更新**
    - **Property 17: 实际损耗率计算**
    - **Validates: Requirements 13.3.7, 13.5.2**

  - [ ] 9.6 实现领料和报工前端
    - 创建领料单管理页面
    - 创建报工管理页面
    - _Requirements: 13.2, 13.3_

  - [ ] 9.7 实现PDA报工功能
    - 创建PDA报工页面（扫码报工）
    - _Requirements: 13.3.4_

- [ ] 10. 生产管理模块开发 - 损耗和外协
  - [ ] 10.1 创建外协数据库迁移
    - 创建outsource_orders表
    - _Requirements: 13.6_

  - [ ] 10.2 实现生产损耗管理后端
    - 实现LossManagementService（损耗统计、分析、预警）
    - 实现LossManagementHandler（API接口）
    - _Requirements: 13.5.1-13.5.7_

  - [ ] 10.3 实现外协加工管理后端
    - 创建OutsourceOrder模型和Repository
    - 实现OutsourceOrderService（外协订单、发料、收货、质检、对账）
    - 实现OutsourceOrderHandler（API接口）
    - _Requirements: 13.6.1-13.6.10_

  - [ ] 10.4 实现损耗和外协前端
    - 创建损耗分析页面
    - 创建外协订单管理页面
    - _Requirements: 13.5, 13.6_

- [ ] 11. 检查点 - 生产管理模块完成
  - 确保所有测试通过，如有问题请询问用户

- [ ] 12. 质量管理模块开发
  - [ ] 12.1 创建质量管理数据库迁移
    - 创建inspection_standards、inspection_items表
    - 创建iqc_inspections、iqc_inspection_details表
    - 创建ipqc_inspections、ipqc_inspection_details表
    - 创建fqc_inspections、fqc_inspection_details表
    - 创建ncr_records表
    - _Requirements: 14_

  - [ ] 12.2 实现检验标准管理后端
    - 创建InspectionStandard、InspectionItem模型和Repository
    - 实现InspectionStandardService（CRUD）
    - 实现InspectionStandardHandler（API接口）
    - _Requirements: 14_

  - [ ] 12.3 实现来料检验（IQC）后端
    - 创建IQCInspection、IQCInspectionDetail模型和Repository
    - 实现IQCInspectionService（检验单、结果录入、不合格处理）
    - 实现IQCInspectionHandler（API接口）
    - _Requirements: 14.1-14.10_

  - [ ] 12.4 编写供应商质量统计属性测试
    - **Property 18: 供应商质量合格率计算**
    - **Validates: Requirements 14.10**

  - [ ] 12.5 实现过程检验（IPQC）后端
    - 创建IPQCInspection、IPQCInspectionDetail模型和Repository
    - 实现IPQCInspectionService（首检、巡检、末检）
    - 实现IPQCInspectionHandler（API接口）
    - _Requirements: 14.1.1-14.1.8_

  - [ ] 12.6 实现成品检验（FQC）后端
    - 创建FQCInspection、FQCInspectionDetail模型和Repository
    - 实现FQCInspectionService（抽检、全检、结果录入）
    - 实现FQCInspectionHandler（API接口）
    - _Requirements: 14.2.1-14.2.9_

  - [ ] 12.7 实现不良品处理后端
    - 创建NCRRecord模型和Repository
    - 实现NCRService（处理单、审批、返工/报废处理）
    - 实现NCRHandler（API接口）
    - _Requirements: 14.3.1-14.3.8_

  - [ ] 12.8 实现质量追溯后端
    - 实现QualityTraceService（批次追溯、箱码追溯、报告导出）
    - 实现QualityTraceHandler（API接口）
    - 与WMS系统箱码追溯集成
    - _Requirements: 14.4.1-14.4.7_

  - [ ] 12.9 实现质量管理模块前端
    - 创建检验标准管理页面
    - 创建来料检验页面
    - 创建过程检验页面
    - 创建成品检验页面
    - 创建不良品处理页面
    - 创建质量追溯页面
    - _Requirements: 14_

  - [ ] 12.10 实现PDA质检功能
    - 创建PDA过程检验页面（扫码检验）
    - _Requirements: 14.1.7_

- [ ] 13. 检查点 - 质量管理模块完成
  - 确保所有测试通过，如有问题请询问用户

- [ ] 14. 财务管理模块开发
  - [ ] 14.1 创建财务管理数据库迁移
    - 创建account_receivables、account_payables表
    - 创建receipts、receipt_writeoffs表
    - 创建payments、payment_writeoffs表
    - 创建invoices表
    - 创建work_order_costs表
    - _Requirements: 15_

  - [ ] 14.2 实现应收账款管理后端
    - 创建AccountReceivable模型和Repository
    - 实现AccountReceivableService（自动生成、余额查询、账龄分析、对账单）
    - 实现AccountReceivableHandler（API接口）
    - _Requirements: 15.1-15.8_

  - [ ] 14.3 编写应收账款属性测试
    - **Property 19: 应收账款自动生成**
    - **Property 20: 信用额度预警**
    - **Property 22: 应收账龄分析正确性**
    - **Validates: Requirements 15.1, 15.5, 15.3**

  - [ ] 14.4 实现应付账款管理后端
    - 创建AccountPayable模型和Repository
    - 实现AccountPayableService（自动生成、余额查询、账龄分析）
    - 实现AccountPayableHandler（API接口）
    - _Requirements: 15.1.1-15.1.6_

  - [ ] 14.5 实现收款管理后端
    - 创建Receipt、ReceiptWriteoff模型和Repository
    - 实现ReceiptService（收款单、核销、预收款）
    - 实现ReceiptHandler（API接口）
    - _Requirements: 15.2.1-15.2.7_

  - [ ] 14.6 编写收款核销属性测试
    - **Property 21: 收款核销正确性**
    - **Validates: Requirements 15.2.6**

  - [ ] 14.7 实现付款管理后端
    - 创建Payment、PaymentWriteoff模型和Repository
    - 实现PaymentService（付款单、审批、核销、预付款）
    - 实现PaymentHandler（API接口）
    - _Requirements: 15.3.1-15.3.8_

  - [ ] 14.8 实现发票管理后端
    - 创建Invoice模型和Repository
    - 实现InvoiceService（销售发票、采购发票、统计）
    - 实现InvoiceHandler（API接口）
    - _Requirements: 15.4.1-15.4.7_

  - [ ] 14.9 实现成本核算后端
    - 创建WorkOrderCost模型和Repository
    - 实现CostAccountingService（成本归集、材料/人工/制造费用计算、差异分析）
    - 实现CostAccountingHandler（API接口）
    - _Requirements: 15.5.1-15.5.9_

  - [ ] 14.10 编写成本核算属性测试
    - **Property 23: 工单材料成本计算**
    - **Property 24: 工单人工成本计算**
    - **Property 25: 产品单位成本计算**
    - **Validates: Requirements 15.5.2, 15.5.3, 15.5.6**

  - [ ] 14.11 实现财务管理模块前端
    - 创建应收账款管理页面（列表、账龄分析、对账单）
    - 创建应付账款管理页面
    - 创建收款管理页面（收款单、核销）
    - 创建付款管理页面（付款单、审批、核销）
    - 创建发票管理页面
    - 创建成本核算页面（工单成本、差异分析）
    - _Requirements: 15_

- [ ] 15. 检查点 - 财务管理模块完成
  - 确保所有测试通过，如有问题请询问用户

- [ ] 16. 印刷行业特殊功能开发
  - [ ] 16.1 创建打样和版费数据库迁移
    - 创建sample_orders表
    - 创建die_molds、die_mold_products表
    - _Requirements: 16_

  - [ ] 16.2 实现打样管理后端
    - 创建SampleOrder模型和Repository
    - 实现SampleOrderService（打样单、状态管理、转订单）
    - 实现SampleOrderHandler（API接口）
    - _Requirements: 16.1-16.9_

  - [ ] 16.3 实现版费管理后端
    - 实现PlateFeeService（CTP版费、菲林费、分摊）
    - 实现PlateFeeHandler（API接口）
    - _Requirements: 16.1.1-16.1.6_

  - [ ] 16.4 实现刀模费管理后端
    - 创建DieMold、DieMoldProduct模型和Repository
    - 实现DieMoldService（刀模管理、复用、费用分摊）
    - 实现DieMoldHandler（API接口）
    - _Requirements: 16.2.1-16.2.6_

  - [ ] 16.5 实现印刷特殊功能前端
    - 创建打样管理页面
    - 创建版费管理页面
    - 创建刀模管理页面
    - _Requirements: 16_

- [ ] 17. 报表中心开发
  - [ ] 17.1 实现销售报表后端
    - 实现SalesReportService（销售额统计、客户分析、产品分析、业绩报表）
    - 实现SalesReportHandler（API接口）
    - _Requirements: 17.1-17.8_

  - [ ] 17.2 实现采购报表后端
    - 实现PurchaseReportService（采购额统计、供应商分析、价格趋势）
    - 实现PurchaseReportHandler（API接口）
    - _Requirements: 17.1.1-17.1.6_

  - [ ] 17.3 实现生产报表后端
    - 实现ProductionReportService（产量统计、设备利用率、损耗率、工单完成率）
    - 实现ProductionReportHandler（API接口）
    - _Requirements: 17.2.1-17.2.7_

  - [ ] 17.4 实现库存报表后端
    - 实现InventoryReportService（库存汇总、周转率、呆滞分析、预警）
    - 实现InventoryReportHandler（API接口）
    - 与WMS系统库存报表集成
    - _Requirements: 17.3.1-17.3.7_

  - [ ] 17.5 实现财务报表后端
    - 实现FinanceReportService（应收应付汇总、收付款明细、利润分析）
    - 实现FinanceReportHandler（API接口）
    - _Requirements: 17.4.1-17.4.6_

  - [ ] 17.6 实现质量报表后端
    - 实现QualityReportService（合格率统计、不良分析、趋势分析）
    - 实现QualityReportHandler（API接口）
    - _Requirements: 17.5.1-17.5.6_

  - [ ] 17.7 实现报表中心前端
    - 创建销售报表页面（图表展示、数据导出）
    - 创建采购报表页面
    - 创建生产报表页面（生产进度看板）
    - 创建库存报表页面
    - 创建财务报表页面
    - 创建质量报表页面（帕累托图）
    - _Requirements: 17_

- [ ] 18. 系统集成和仪表盘
  - [ ] 18.1 创建物料库存数据库迁移
    - 创建material_inventory表
    - _Requirements: 18.1_

  - [ ] 18.2 实现物料库存管理后端
    - 创建MaterialInventory模型和Repository
    - 实现MaterialInventoryService（入库、出库、查询、盘点、调拨）
    - 实现MaterialInventoryHandler（API接口）
    - _Requirements: 18.1.1-18.1.8_

  - [ ] 18.3 实现WMS系统集成
    - 实现数据同步服务（客户、产品、仓库、库位）
    - 实现库存数据同步
    - 实现单点登录集成
    - _Requirements: 18.1-18.9_

  - [ ] 18.4 编写系统集成属性测试
    - **Property 26: 库存数据一致性**
    - **Validates: Requirements 18.6**

  - [ ] 18.5 实现仪表盘后端
    - 实现DashboardService（关键指标统计）
    - 实现DashboardHandler（API接口）
    - _Requirements: 19.1-19.10_

  - [ ] 18.6 实现仪表盘前端
    - 创建仪表盘页面（销售额、订单、工单、库存预警、应收应付、质量、交期）
    - 实现数据自动刷新
    - 实现角色权限控制
    - _Requirements: 19_

  - [ ] 18.7 实现物料库存管理前端
    - 创建物料库存查询页面
    - 创建物料盘点页面
    - 创建物料调拨页面
    - _Requirements: 18.1_

- [ ] 19. 最终检查点 - 系统集成完成
  - 确保所有测试通过
  - 确保ERP与WMS系统数据同步正常
  - 如有问题请询问用户

## 备注

- 每个属性测试需引用设计文档中的属性编号
- 检查点任务用于验证阶段性成果，确保质量
- 前端开发可与后端开发并行进行
