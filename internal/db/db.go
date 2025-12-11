package db

import (
	"context"
	"fmt"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
)

var Pool *pgxpool.Pool

// Prepared statement names - pgx caches these automatically
const (
	StmtCustomers              = "customers"
	StmtCustomerByID           = "customer_by_id"
	StmtSearchCustomer         = "search_customer"
	StmtEmployees              = "employees"
	StmtEmployeeWithRecipient  = "employee_with_recipient"
	StmtSuppliers              = "suppliers"
	StmtSupplierByID           = "supplier_by_id"
	StmtProducts               = "products"
	StmtProductWithSupplier    = "product_with_supplier"
	StmtSearchProduct          = "search_product"
	StmtOrdersWithDetails      = "orders_with_details"
	StmtOrderWithDetails       = "order_with_details"
	StmtOrderWithDetailsProducts = "order_with_details_products"
	StmtOrderDetails           = "order_details"
	StmtProductByID            = "product_by_id"
)

// SQL Queries - matching Drizzle benchmark queries
var Queries = map[string]string{
	StmtCustomers: `
		SELECT id, company_name, contact_name, contact_title, address, city, 
		       postal_code, region, country, phone, fax 
		FROM customers 
		ORDER BY id ASC 
		LIMIT $1 OFFSET $2`,
	
	StmtCustomerByID: `
		SELECT id, company_name, contact_name, contact_title, address, city,
		       postal_code, region, country, phone, fax 
		FROM customers 
		WHERE id = $1 
		LIMIT 1`,
	
	StmtSearchCustomer: `
		SELECT id, company_name, contact_name, contact_title, address, city,
		       postal_code, region, country, phone, fax 
		FROM customers 
		WHERE to_tsvector('english', company_name) @@ to_tsquery('english', $1)`,
	
	StmtEmployees: `
		SELECT id, last_name, first_name, title, title_of_courtesy, birth_date,
		       hire_date, address, city, postal_code, country, home_phone,
		       extension, notes, reports_to 
		FROM employees 
		ORDER BY id ASC 
		LIMIT $1 OFFSET $2`,
	
	StmtEmployeeWithRecipient: `
		SELECT e.id, e.last_name, e.first_name, e.title, e.title_of_courtesy, 
		       e.birth_date, e.hire_date, e.address, e.city, e.postal_code,
		       e.country, e.home_phone, e.extension, e.notes, e.reports_to,
		       r.id, r.last_name, r.first_name, r.title, r.title_of_courtesy,
		       r.birth_date, r.hire_date, r.address, r.city, r.postal_code,
		       r.country, r.home_phone, r.extension, r.notes, r.reports_to
		FROM employees e
		LEFT JOIN employees r ON e.reports_to = r.id
		WHERE e.id = $1`,
	
	StmtSuppliers: `
		SELECT id, company_name, contact_name, contact_title, address, city,
		       postal_code, region, country, phone, fax, home_page 
		FROM suppliers 
		ORDER BY id ASC 
		LIMIT $1 OFFSET $2`,
	
	StmtSupplierByID: `
		SELECT id, company_name, contact_name, contact_title, address, city,
		       postal_code, region, country, phone, fax, home_page 
		FROM suppliers 
		WHERE id = $1 
		LIMIT 1`,
	
	StmtProducts: `
		SELECT id, name, supplier_id, category_id, quantity_per_unit, unit_price,
		       units_in_stock, units_on_order, reorder_level, discontinued 
		FROM products 
		ORDER BY id ASC 
		LIMIT $1 OFFSET $2`,
	
	StmtProductWithSupplier: `
		SELECT p.id, p.name, p.supplier_id, p.category_id, p.quantity_per_unit,
		       p.unit_price, p.units_in_stock, p.units_on_order, p.reorder_level,
		       p.discontinued,
		       s.id, s.company_name, s.contact_name, s.contact_title, s.address,
		       s.city, s.postal_code, s.region, s.country, s.phone, s.fax, s.home_page
		FROM products p
		LEFT JOIN suppliers s ON p.supplier_id = s.id
		WHERE p.id = $1`,
	
	StmtSearchProduct: `
		SELECT id, name, supplier_id, category_id, quantity_per_unit, unit_price,
		       units_in_stock, units_on_order, reorder_level, discontinued 
		FROM products 
		WHERE to_tsvector('english', name) @@ to_tsquery('english', $1)`,
	
	StmtOrdersWithDetails: `
		SELECT o.id, o.shipped_date, o.ship_name, o.ship_city, o.ship_country,
		       COUNT(d.product_id)::int as products_count,
		       SUM(d.quantity)::int as quantity_sum,
		       SUM(d.quantity * d.unit_price)::real as total_price
		FROM orders o
		LEFT JOIN order_details d ON d.order_id = o.id
		GROUP BY o.id
		ORDER BY o.id ASC
		LIMIT $1 OFFSET $2`,
	
	StmtOrderWithDetails: `
		SELECT o.id, o.shipped_date, o.ship_name, o.ship_city, o.ship_country,
		       COUNT(d.product_id)::int as products_count,
		       SUM(d.quantity)::int as quantity_sum,
		       SUM(d.quantity * d.unit_price)::real as total_price
		FROM orders o
		LEFT JOIN order_details d ON d.order_id = o.id
		WHERE o.id = $1
		GROUP BY o.id
		ORDER BY o.id ASC`,
	
	StmtOrderWithDetailsProducts: `
		SELECT o.id, o.order_date, o.required_date, o.shipped_date, o.ship_via,
		       o.freight, o.ship_name, o.ship_city, o.ship_region, o.ship_postal_code,
		       o.ship_country, o.customer_id, o.employee_id
		FROM orders o
		WHERE o.id = $1`,
	
	StmtOrderDetails: `
		SELECT d.order_id, d.product_id, d.unit_price, d.quantity, d.discount,
		       p.id, p.name, p.supplier_id, p.category_id, p.quantity_per_unit,
		       p.unit_price, p.units_in_stock, p.units_on_order, p.reorder_level,
		       p.discontinued
		FROM order_details d
		LEFT JOIN products p ON d.product_id = p.id
		WHERE d.order_id = $1`,
	
	StmtProductByID: `
		SELECT id, name, supplier_id, category_id, quantity_per_unit, unit_price,
		       units_in_stock, units_on_order, reorder_level, discontinued 
		FROM products 
		WHERE id = $1`,
}

func Connect(ctx context.Context) error {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		return fmt.Errorf("DATABASE_URL environment variable not set")
	}

	config, err := pgxpool.ParseConfig(dbURL)
	if err != nil {
		return fmt.Errorf("failed to parse database URL: %w", err)
	}

	// Configure pool for high performance
	config.MinConns = 4
	config.MaxConns = 20

	Pool, err = pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return fmt.Errorf("failed to create pool: %w", err)
	}

	// Warm up prepared statements by executing them once
	// pgx automatically caches prepared statements per connection
	if err := warmupStatements(ctx); err != nil {
		return fmt.Errorf("failed to warmup statements: %w", err)
	}

	return nil
}

func warmupStatements(ctx context.Context) error {
	conn, err := Pool.Acquire(ctx)
	if err != nil {
		return err
	}
	defer conn.Release()

	// Prepare all statements - pgx will cache them
	for name, query := range Queries {
		_, err := conn.Conn().Prepare(ctx, name, query)
		if err != nil {
			return fmt.Errorf("failed to prepare %s: %w", name, err)
		}
	}

	return nil
}

func Close() {
	if Pool != nil {
		Pool.Close()
	}
}
