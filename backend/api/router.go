package api

import (
	"github.com/gin-gonic/gin"

	"wms/internal/handler"
	"wms/internal/middleware"
	"wms/internal/pkg/logger"
	"wms/internal/pkg/response"
)

// SetupRouter initializes the Gin router with all routes
func SetupRouter() *gin.Engine {
	r := gin.New()

	// Global middleware
	r.Use(middleware.Recovery())
	r.Use(middleware.CORS())
	r.Use(logger.GinLogger()) // Use custom logger

	// Health check endpoint
	r.GET("/health", func(c *gin.Context) {
		response.Success(c, gin.H{
			"status": "ok",
		})
	})

	// Initialize handlers
	authHandler := handler.NewAuthHandler()
	userHandler := handler.NewUserHandler()
	roleHandler := handler.NewRoleHandler()
	operationLogHandler := handler.NewOperationLogHandler()
	productHandler := handler.NewProductHandler()
	productCategoryHandler := handler.NewProductCategoryHandler()
	warehouseHandler := handler.NewWarehouseHandler()
	locationHandler := handler.NewLocationHandler()
	customerHandler := handler.NewCustomerHandler()
	salesOrderHandler := handler.NewSalesOrderHandler()
	inboundOrderHandler := handler.NewInboundOrderHandler()
	outboundOrderHandler := handler.NewOutboundOrderHandler()
	pickWaveHandler := handler.NewPickWaveHandler()
	boxCodeHandler := handler.NewBoxCodeHandler()
	pdaHandler := handler.NewPDAHandler()
	pdaInventoryHandler := handler.NewPDAInventoryHandler()
	labelHandler := handler.NewLabelHandler()
	pendingOutboundPoolHandler := handler.NewPendingOutboundPoolHandler()
	smartMergeHandler := handler.NewSmartMergeHandler()
	scanSessionHandler := handler.NewScanSessionHandler()
	inventoryHandler := handler.NewInventoryHandler()
	supplierHandler := handler.NewSupplierHandler()
	materialHandler := handler.NewMaterialHandler()
	unitHandler := handler.NewUnitHandler()
	processHandler := handler.NewProcessHandler()
	equipmentHandler := handler.NewEquipmentHandler()
	dictionaryHandler := handler.NewDictionaryHandler()
	materialCategoryHandler := handler.NewMaterialCategoryHandler()
	paperTypeHandler := handler.NewPaperTypeHandler()

	// API v1 routes
	v1 := r.Group("/api")
	{
		// Auth routes (public - no authentication required for login)
		// Operation log middleware is applied here to log login attempts
		auth := v1.Group("/auth")
		auth.Use(middleware.OperationLog(nil))
		{
			auth.POST("/login", authHandler.Login)
		}

		// Protected auth routes (require authentication)
		authProtected := v1.Group("/auth")
		authProtected.Use(middleware.JWTAuth())
		authProtected.Use(middleware.AuditContext())
		authProtected.Use(middleware.OperationLog(nil))
		{
			authProtected.POST("/logout", authHandler.Logout)
			authProtected.PUT("/password", authHandler.ChangePassword)
			authProtected.GET("/user", authHandler.GetCurrentUser)
		}

		// Protected routes - require JWT authentication
		protected := v1.Group("")
		protected.Use(middleware.JWTAuth())
		protected.Use(middleware.AuditContext())
		protected.Use(middleware.OperationLog(nil))
		{
			// User management routes (Requirements 13.1-13.6)
			users := protected.Group("/users")
			{
				users.GET("", userHandler.List)
				users.POST("", userHandler.Create)
				users.GET("/:id", userHandler.Get)
				users.PUT("/:id", userHandler.Update)
				users.DELETE("/:id", userHandler.Delete)
				users.PUT("/:id/status", userHandler.UpdateStatus)
				users.PUT("/:id/password", userHandler.ResetPassword)
				users.GET("/:id/roles", roleHandler.GetUserRoles)
				users.PUT("/:id/roles", roleHandler.AssignUserRoles)
				users.GET("/:id/permissions", roleHandler.GetUserPermissions)
			}

			// Role management routes (Requirements 14.1-14.6)
			roles := protected.Group("/roles")
			{
				roles.GET("", roleHandler.List)
				roles.POST("", roleHandler.Create)
				roles.GET("/:id", roleHandler.Get)
				roles.PUT("/:id", roleHandler.Update)
				roles.DELETE("/:id", roleHandler.Delete)
				roles.PUT("/:id/permissions", roleHandler.AssignPermissions)
			}

			// Permission routes (Requirements 14.3)
			permissions := protected.Group("/permissions")
			{
				permissions.GET("", roleHandler.GetAllPermissions)
			}

			// Product routes (Requirements 1.1-1.7)
			products := protected.Group("/products")
			{
				products.GET("", productHandler.List)
				products.GET("/template", productHandler.DownloadTemplate)
				products.GET("/export", productHandler.Export)
				products.POST("/import", productHandler.Import)
				products.POST("/batch-update", productHandler.BatchUpdate)
				products.POST("", productHandler.Create)
				products.GET("/:id", productHandler.Get)
				products.PUT("/:id", productHandler.Update)
				products.DELETE("/:id", productHandler.Delete)
				products.PUT("/:id/status", productHandler.UpdateStatus)
			}

			// Product category routes
			productCategories := protected.Group("/product-categories")
			{
				productCategories.GET("", productCategoryHandler.List)
				productCategories.POST("", productCategoryHandler.Create)
				productCategories.PUT("/:id", productCategoryHandler.Update)
				productCategories.DELETE("/:id", productCategoryHandler.Delete)
			}

			// Warehouse routes (Requirements 2.1-2.5)
			warehouses := protected.Group("/warehouses")
			{
				warehouses.GET("", warehouseHandler.List)
				warehouses.GET("/options", warehouseHandler.GetOptions)
				warehouses.POST("", warehouseHandler.Create)
				warehouses.GET("/:id", warehouseHandler.Get)
				warehouses.PUT("/:id", warehouseHandler.Update)
				warehouses.DELETE("/:id", warehouseHandler.Delete)
				warehouses.PUT("/:id/status", warehouseHandler.UpdateStatus)
			}

			// Location routes (Requirements 3.1-3.9)
			locations := protected.Group("/locations")
			{
				locations.GET("", locationHandler.List)
				locations.GET("/options", locationHandler.GetOptions)
				locations.GET("/zones", locationHandler.GetZones)
				locations.GET("/barcode", locationHandler.GetByBarcode)
				locations.POST("", locationHandler.Create)
				locations.POST("/batch", locationHandler.BatchCreate)
				locations.POST("/barcodes", locationHandler.GetBarcodes)
				locations.GET("/:id", locationHandler.Get)
				locations.PUT("/:id", locationHandler.Update)
				locations.DELETE("/:id", locationHandler.Delete)
				locations.PUT("/:id/status", locationHandler.UpdateStatus)
			}

			// Customer routes (Requirements 4.1-4.5)
			customers := protected.Group("/customers")
			{
				customers.GET("", customerHandler.List)
				customers.POST("", customerHandler.Create)
				customers.GET("/:id", customerHandler.Get)
				customers.PUT("/:id", customerHandler.Update)
				customers.DELETE("/:id", customerHandler.Delete)
			}

			// Supplier routes (ERP Requirements 1.1-1.10)
			suppliers := protected.Group("/suppliers")
			{
				suppliers.GET("", supplierHandler.List)
				suppliers.GET("/options", supplierHandler.GetOptions)
				suppliers.POST("", supplierHandler.Create)
				suppliers.GET("/:id", supplierHandler.Get)
				suppliers.PUT("/:id", supplierHandler.Update)
				suppliers.DELETE("/:id", supplierHandler.Delete)
				suppliers.GET("/:id/stats", supplierHandler.GetStats)
			}

			// Material routes (ERP Requirements 2.1-2.9)
			materials := protected.Group("/materials")
			{
				materials.GET("", materialHandler.List)
				materials.GET("/options", materialHandler.GetOptions)
				materials.GET("/categories", materialHandler.GetCategories)
				materials.POST("/calculate-ream-weight", materialHandler.CalculatePaperReamWeight)
				materials.POST("", materialHandler.Create)
				materials.GET("/:id", materialHandler.Get)
				materials.PUT("/:id", materialHandler.Update)
				materials.DELETE("/:id", materialHandler.Delete)
			}

			// Unit routes (ERP Requirements 3.1-3.6)
			units := protected.Group("/units")
			{
				units.GET("", unitHandler.List)
				units.GET("/options", unitHandler.GetOptions)
				units.POST("", unitHandler.Create)
				units.GET("/conversions", unitHandler.ListConversions)
				units.POST("/conversions", unitHandler.CreateConversion)
				units.POST("/convert", unitHandler.Convert)
				units.GET("/:id", unitHandler.Get)
				units.PUT("/:id", unitHandler.Update)
				units.DELETE("/:id", unitHandler.Delete)
			}

			// Process routes (ERP Requirements 4.1-4.10)
			processes := protected.Group("/processes")
			{
				processes.GET("", processHandler.List)
				processes.GET("/options", processHandler.GetOptions)
				processes.POST("", processHandler.Create)
				processes.GET("/:id", processHandler.Get)
				processes.PUT("/:id", processHandler.Update)
				processes.DELETE("/:id", processHandler.Delete)
			}

			// Equipment routes (ERP Requirements 5.1-5.9)
			equipments := protected.Group("/equipments")
			{
				equipments.GET("", equipmentHandler.List)
				equipments.GET("/options", equipmentHandler.GetOptions)
				equipments.POST("", equipmentHandler.Create)
				equipments.GET("/:id", equipmentHandler.Get)
				equipments.PUT("/:id", equipmentHandler.Update)
				equipments.DELETE("/:id", equipmentHandler.Delete)
				equipments.GET("/:id/maintenance", equipmentHandler.GetMaintenanceRecords)
				equipments.POST("/:id/maintenance", equipmentHandler.CreateMaintenanceRecord)
			}

			// Sales order routes (Requirements 5.1-5.9)
			salesOrders := protected.Group("/sales-orders")
			{
				salesOrders.GET("", salesOrderHandler.List)
				salesOrders.GET("/template", salesOrderHandler.DownloadTemplate)
				salesOrders.GET("/export", salesOrderHandler.Export)
				salesOrders.GET("/items/search", salesOrderHandler.SearchItems)
				salesOrders.POST("/import", salesOrderHandler.Import)
				salesOrders.POST("", salesOrderHandler.Create)
				salesOrders.GET("/:id", salesOrderHandler.Get)
				salesOrders.PUT("/:id", salesOrderHandler.Update)
				salesOrders.DELETE("/:id", salesOrderHandler.Delete)
				salesOrders.POST("/:id/cancel", salesOrderHandler.Cancel)
			}

			// Inbound order routes (Requirements 6.1-6.4, 6.9-6.11, 6.2.1-6.2.6)
			inboundOrders := protected.Group("/inbound-orders")
			{
				inboundOrders.GET("", inboundOrderHandler.List)
				inboundOrders.POST("", inboundOrderHandler.Create)
				// Return inbound routes (Requirements 6.2.1-6.2.6)
				inboundOrders.GET("/return", inboundOrderHandler.ListReturnInbound)
				inboundOrders.POST("/return", inboundOrderHandler.CreateReturnInbound)
				inboundOrders.GET("/return/box-code/:code", inboundOrderHandler.GetOriginalBoxCodeInfo)
				inboundOrders.GET("/:id", inboundOrderHandler.Get)
				inboundOrders.PUT("/:id", inboundOrderHandler.Update)
				inboundOrders.DELETE("/:id", inboundOrderHandler.Delete)
				inboundOrders.POST("/:id/confirm", inboundOrderHandler.Confirm)
				inboundOrders.GET("/:id/box-codes", inboundOrderHandler.GetBoxCodes)
			}

			// Outbound order routes (Requirements 7.1-7.6)
			outboundOrders := protected.Group("/outbound-orders")
			{
				outboundOrders.GET("", outboundOrderHandler.List)
				outboundOrders.POST("", outboundOrderHandler.Create)
				outboundOrders.GET("/pending", outboundOrderHandler.GetPendingOrders)
				outboundOrders.POST("/batch-ship", outboundOrderHandler.BatchShip)
				outboundOrders.POST("/from-sales-order/:salesOrderId", outboundOrderHandler.CreateFromSalesOrder)
				// Smart merge routes
				outboundOrders.POST("/smart-merge", smartMergeHandler.Generate)
				outboundOrders.POST("/smart-merge/validate", smartMergeHandler.Validate)
				outboundOrders.GET("/:id", outboundOrderHandler.Get)
				outboundOrders.PUT("/:id", outboundOrderHandler.Update)
				outboundOrders.DELETE("/:id", outboundOrderHandler.Delete)
				outboundOrders.POST("/:id/confirm", outboundOrderHandler.Confirm)
				outboundOrders.POST("/:id/ship", outboundOrderHandler.Ship)
				outboundOrders.POST("/:id/partial-ship", outboundOrderHandler.PartialShip)
				outboundOrders.POST("/:id/cancel", outboundOrderHandler.Cancel)
				outboundOrders.GET("/:id/pick-tasks", outboundOrderHandler.GetPickTasks)
				outboundOrders.POST("/:id/start-picking", outboundOrderHandler.StartPicking)
				outboundOrders.POST("/:id/complete-picking", outboundOrderHandler.CompletePicking)
			}

			// Pending outbound pool routes
			pendingPool := protected.Group("/pending-outbound-pool")
			{
				pendingPool.GET("", pendingOutboundPoolHandler.List)
				pendingPool.GET("/summary", pendingOutboundPoolHandler.Summary)
			}

			// Pick record routes
			protected.GET("/pick-records", outboundOrderHandler.ListPickRecords)

			// Pick wave routes
			pickWaves := protected.Group("/pick-waves")
			{
				pickWaves.GET("", pickWaveHandler.List)
				pickWaves.POST("", pickWaveHandler.Create)
				pickWaves.GET("/pending", pickWaveHandler.GetPendingWaves)
				pickWaves.GET("/:id", pickWaveHandler.Get)
				pickWaves.DELETE("/:id", pickWaveHandler.Delete)
				pickWaves.GET("/:id/pick-tasks", pickWaveHandler.GetPickTasks)
				pickWaves.POST("/:id/start", pickWaveHandler.Start)
				pickWaves.POST("/:id/complete", pickWaveHandler.Complete)
			}

			// PDA routes (Requirements 6.1.1-6.1.10)
			pda := protected.Group("/pda")
			{
				pda.POST("/scan-location", pdaHandler.ScanLocation)
				pda.POST("/scan-box-code", pdaHandler.ScanBoxCode)
				pda.POST("/putaway", pdaHandler.Putaway)
				pda.POST("/putaway/batch", pdaHandler.BatchPutaway)
				pda.GET("/putaway/stats", pdaHandler.GetLocationPutawayStats)
				pda.POST("/direct-ship", pdaHandler.DirectShip)
				// Outbound picking routes
				pda.POST("/outbound/pick", pdaHandler.Pick)
				pda.POST("/outbound/pick/cancel", pdaHandler.CancelPick)
				// Wave picking routes
				pda.GET("/pick-waves/pending", pickWaveHandler.GetPendingWaves)
				pda.GET("/pick-waves/:id/pick-tasks", pickWaveHandler.GetPickTasks)
				pda.POST("/pick-waves/:id/start", pickWaveHandler.Start)
				pda.POST("/pick-waves/:id/complete", pickWaveHandler.Complete)
				pda.POST("/wave/pick", pdaHandler.WavePick)
				// Scan session routes (scan-driven outbound)
				pda.POST("/scan-sessions", scanSessionHandler.Create)
				pda.GET("/scan-sessions/:id", scanSessionHandler.Get)
				pda.DELETE("/scan-sessions/:id", scanSessionHandler.Close)
				pda.POST("/scan-sessions/:id/scan", scanSessionHandler.Scan)
				pda.DELETE("/scan-sessions/:id/boxes/:code", scanSessionHandler.RemoveBox)
				pda.POST("/scan-sessions/:id/generate", scanSessionHandler.Generate)
				// PDA Inventory routes (Requirements 10.1-10.8)
				pda.GET("/inventory/box/:code", pdaInventoryHandler.GetBoxCodeDetail)
				pda.POST("/inventory/split", pdaInventoryHandler.SplitBoxCode)
				pda.POST("/inventory/quality-status", pdaInventoryHandler.UpdateQualityStatus)
				pda.POST("/inventory/freeze", pdaInventoryHandler.FreezeBoxCodes)
				pda.POST("/inventory/unfreeze", pdaInventoryHandler.UnfreezeBoxCodes)
				pda.POST("/inventory/scrap", pdaInventoryHandler.ScrapBoxCode)
				pda.POST("/inventory/transfer", pdaInventoryHandler.TransferBoxCode)
				pda.GET("/inventory/trace/:code", pdaInventoryHandler.GetTraceByCode)
				// Legacy placeholder routes (to be removed)
				pda.POST("/inventory", placeholder)
				pda.POST("/transfer", placeholder)
				pda.POST("/split", pdaHandler.Split)
				pda.POST("/sync", placeholder)
			}

			// Box code routes (Requirements 6.5-6.8, 11.1)
			boxCodes := protected.Group("/box-codes")
			{
				boxCodes.GET("/batch-labels", boxCodeHandler.GetBatchLabelData)
				boxCodes.GET("/pre-allocated", boxCodeHandler.ListPreAllocated)
				boxCodes.GET("/latest-pre-allocated-batch", boxCodeHandler.GetLatestPreAllocatedBatch)
				boxCodes.GET("/available-batches", boxCodeHandler.GetAvailableBatchNumbers)
				boxCodes.GET("/available-stock", boxCodeHandler.GetAvailableStock)
				boxCodes.GET("/pre-allocation-stock-info", boxCodeHandler.GetPreAllocationStockInfo)
				boxCodes.GET("/on-shelf", boxCodeHandler.ListOnShelfBoxCodes)
				boxCodes.POST("/batch-label-data", boxCodeHandler.GetBatchLabelDataByCodes)
				boxCodes.GET("/:code", boxCodeHandler.GetByCode)
				boxCodes.GET("/:code/label", boxCodeHandler.GetLabelData)
				boxCodes.GET("/:code/trace", placeholder)
				boxCodes.PUT("/:code/quality", placeholder)
				boxCodes.PUT("/:code/freeze", placeholder)
				boxCodes.PUT("/:code/cancel-pre-allocate", boxCodeHandler.CancelPreAllocation)
			}

			// Label routes (Quick print labels)
			labels := protected.Group("/labels")
			{
				labels.POST("/quick-print", labelHandler.QuickPrintLabel)
				labels.POST("/pre-allocate", labelHandler.PreAllocateLabel)
				labels.POST("/batch-inbound-session", labelHandler.CreateBatchInboundSession)
				labels.POST("/batch-inbound", labelHandler.ProcessBatchInbound)
				labels.GET("/templates", labelHandler.ListTemplates)
				labels.POST("/templates", labelHandler.CreateTemplate)
				labels.GET("/templates/:id", labelHandler.GetTemplate)
				labels.PUT("/templates/:id", labelHandler.UpdateTemplate)
				labels.DELETE("/templates/:id", labelHandler.DeleteTemplate)
			}

			// Operation log routes (Requirements 15.1-15.4)
			operationLogs := protected.Group("/operation-logs")
			{
				operationLogs.GET("", operationLogHandler.List)
				operationLogs.GET("/types", operationLogHandler.GetOperationTypes)
				operationLogs.GET("/:id", operationLogHandler.Get)
			}

			// Inventory management routes (Requirements 1.1-10.8)
			inventory := protected.Group("/inventory")
			{
				// Stock query routes (Requirements 1.1-1.8)
				inventory.GET("/stock", inventoryHandler.QueryStock)
				inventory.GET("/stock/export", inventoryHandler.ExportStock)
				inventory.GET("/box/:code", inventoryHandler.GetBoxCodeDetail)
				inventory.GET("/location/box-codes", inventoryHandler.GetLocationBoxCodes)
				inventory.GET("/product/box-codes", inventoryHandler.GetProductBoxCodes)

				// Expiry management routes (Requirements 3.1, 3.2, 3.6, 3.7)
				inventory.GET("/expiry/warning", inventoryHandler.GetExpiryWarning)
				inventory.GET("/expiry/expired", inventoryHandler.GetExpiredList)
				inventory.GET("/expiry/export", inventoryHandler.ExportExpiryReport)

				// Freeze/Unfreeze routes (Requirements 2.1-2.8)
				inventory.POST("/freeze", inventoryHandler.FreezeBoxCodes)
				inventory.POST("/unfreeze", inventoryHandler.UnfreezeBoxCodes)
				inventory.GET("/freeze/history/:code", inventoryHandler.GetFreezeHistory)

				// Quality status routes (Requirements 4.1-4.7)
				inventory.POST("/quality-status", inventoryHandler.UpdateQualityStatus)
				inventory.GET("/quality-status/history/:code", inventoryHandler.GetQualityChangeHistory)

				// Split routes (Requirements 5.1-5.9)
				inventory.POST("/split", inventoryHandler.SplitBoxCode)

				// Scrap order routes (Requirements 6.1-6.9)
				inventory.GET("/scrap", inventoryHandler.ListScrapOrders)
				inventory.POST("/scrap", inventoryHandler.CreateScrapOrder)
				inventory.GET("/scrap/:id", inventoryHandler.GetScrapOrderDetail)
				inventory.POST("/scrap/:id/item", inventoryHandler.AddScrapItem)
				inventory.POST("/scrap/:id/confirm", inventoryHandler.ConfirmScrap)

				// Transfer order routes (Requirements 9.1-9.7)
				inventory.GET("/transfer", inventoryHandler.ListTransferOrders)
				inventory.POST("/transfer", inventoryHandler.CreateTransferOrder)
				inventory.GET("/transfer/:id", inventoryHandler.GetTransferOrderDetail)
				inventory.POST("/transfer/:id/item", inventoryHandler.AddTransferItem)
				inventory.POST("/transfer/:id/confirm", inventoryHandler.ConfirmTransfer)

				// Trace routes (Requirements 7.1-7.6)
				inventory.GET("/trace/:code", inventoryHandler.GetTraceByCode)
				inventory.GET("/trace/:code/export", inventoryHandler.ExportTraceReport)
				inventory.GET("/trace/batch/:batchNo", inventoryHandler.GetTraceByBatch)

				// Warning routes (Requirements 8.1-8.6)
				inventory.GET("/warning", inventoryHandler.GetStockWarning)
				inventory.GET("/warning/stats", inventoryHandler.GetWarningStats)
				inventory.POST("/warning/safety", inventoryHandler.SetSafetyStock)
				inventory.GET("/warning/export", inventoryHandler.ExportWarningReport)
			}

			// Dictionary management routes (Requirements 4.1-4.4)
			dictionaries := protected.Group("/dictionaries")
			{
				// Dictionary Type APIs
				types := dictionaries.Group("/types")
				{
					types.GET("", dictionaryHandler.ListTypes)
					types.POST("", dictionaryHandler.CreateType)
					types.PUT("/:id", dictionaryHandler.UpdateType)
					types.DELETE("/:id", dictionaryHandler.DeleteType)
				}

				// Dictionary Item APIs
				items := dictionaries.Group("/items")
				{
					items.GET("", dictionaryHandler.ListItems)
					items.POST("", dictionaryHandler.CreateItem)
					items.PUT("/:id", dictionaryHandler.UpdateItem)
					items.DELETE("/:id", dictionaryHandler.DeleteItem)
					items.PUT("/:id/toggle-status", dictionaryHandler.ToggleItemStatus)
				}

				// Options API (for dropdowns)
				dictionaries.GET("/options/:typeCode", dictionaryHandler.GetOptions)
			}

			// Material category routes (Requirements 9.1-9.7)
			materialCategories := protected.Group("/material-categories")
			{
				materialCategories.GET("/tree", materialCategoryHandler.GetTree)
				materialCategories.GET("/options", materialCategoryHandler.GetOptions)
				materialCategories.POST("", materialCategoryHandler.CreateCategory)
				materialCategories.GET("/:id", materialCategoryHandler.GetCategory)
				materialCategories.GET("/:id/children", materialCategoryHandler.GetChildren)
				materialCategories.PUT("/:id", materialCategoryHandler.UpdateCategory)
				materialCategories.DELETE("/:id", materialCategoryHandler.DeleteCategory)
				materialCategories.PUT("/:id/move", materialCategoryHandler.MoveCategory)
				materialCategories.PUT("/:id/status", materialCategoryHandler.ToggleStatus)
			}

			// Paper type routes
			paperTypes := protected.Group("/paper-types")
			{
				paperTypes.GET("", paperTypeHandler.ListPaperTypes)
				paperTypes.GET("/options", paperTypeHandler.GetOptions)
				paperTypes.POST("", paperTypeHandler.CreatePaperType)
				paperTypes.GET("/:id", paperTypeHandler.GetPaperType)
				paperTypes.PUT("/:id", paperTypeHandler.UpdatePaperType)
				paperTypes.DELETE("/:id", paperTypeHandler.DeletePaperType)
			}
		}
	}

	return r
}

// placeholder is a temporary handler for routes not yet implemented
func placeholder(c *gin.Context) {
	response.Success(c, gin.H{
		"message": "This endpoint is not yet implemented",
	})
}
