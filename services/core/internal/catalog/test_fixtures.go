package catalog

const (
	testTenantID       = "11111111-1111-4111-8111-111111111111"
	testStoreID        = "22222222-2222-4222-8222-222222222222"
	testOutletID       = "33333333-3333-4333-8333-333333333333"
	testOtherTenantID  = "44444444-4444-4444-8444-444444444444"
	testOtherStoreID   = "55555555-5555-4555-8555-555555555555"
	testOtherOutletID  = "66666666-6666-4666-8666-666666666666"
	testCategoryID     = "category-001"
	testProductID      = "product-001"
	testListingID      = "listing-001"
	testStockSnapshot  = "stock-001"
	testSourceImportID = "77777777-7777-4777-8777-777777777777"
	testImageUploadID  = "upload-image-001"
)

func primaryScope() CatalogScope {
	return CatalogScope{
		TenantID: testTenantID,
		StoreID:  testStoreID,
		OutletID: testOutletID,
	}
}

func publishedFixture() CatalogFixture {
	mrp := Paise(12000)
	selling := Paise(9900)
	scope := primaryScope()
	return CatalogFixture{
		Category: CatalogCategory{
			Scope:      scope,
			CategoryID: testCategoryID,
			Status:     CategoryStatusActive,
		},
		Product: CatalogProduct{
			Scope:         scope,
			ProductID:     testProductID,
			CatalogKind:   CatalogKindPackaged,
			ImageUploadID: testImageUploadID,
			Status:        ProductStatusPublished,
		},
		Listing: CatalogListing{
			Scope:             scope,
			ListingID:         testListingID,
			ProductID:         testProductID,
			CategoryID:        testCategoryID,
			MRPpaise:          &mrp,
			SellingPricePaise: &selling,
			IsOrderable:       true,
			PrimaryImageState: PrimaryImageStateReady,
			Status:            ListingStatusPublished,
			SourceImportRunID: testSourceImportID,
			Version:           42,
		},
		Stock: CatalogStockSnapshot{
			Scope:             scope,
			StockSnapshotID:   testStockSnapshot,
			ListingID:         testListingID,
			QuantityAvailable: "4.000",
			StockState:        StockStateInStock,
			SourceImportRunID: testSourceImportID,
			Version:           7,
		},
	}
}
