package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_sessions_table", Run: createSessionsTable},
	{Name: "0001_01_01_000002_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000003_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_22_000000_create_categories_table", Run: createCategoriesTable},
	{Name: "2026_12_22_000001_create_products_table", Run: createProductsTable},
	{Name: "2026_12_22_000002_create_product_prices_table", Run: createProductPricesTable},
	{Name: "2026_12_22_000003_create_spec_types_table", Run: createSpecTypesTable},
	{Name: "2026_12_22_000004_create_product_specs_table", Run: createProductSpecsTable},
	{Name: "2026_12_22_000005_add_merchant_id_to_products", Run: addMerchantIDToProducts},
}
