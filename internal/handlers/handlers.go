package handlers

import (
	"runtime"
	"strconv"
	"time"

	"github.com/drizzle-benchmark/go-server/internal/db"
	"github.com/drizzle-benchmark/go-server/internal/models"
	"github.com/gofiber/fiber/v2"
)

// GetCustomers - GET /customers?limit=X&offset=Y
func GetCustomers(c *fiber.Ctx) error {
	limit, _ := strconv.Atoi(c.Query("limit", "10"))
	offset, _ := strconv.Atoi(c.Query("offset", "0"))

	rows, err := db.Pool.Query(c.Context(), db.Queries[db.StmtCustomers], limit, offset)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	defer rows.Close()

	var customers []models.Customer
	for rows.Next() {
		var cust models.Customer
		err := rows.Scan(
			&cust.ID, &cust.CompanyName, &cust.ContactName, &cust.ContactTitle,
			&cust.Address, &cust.City, &cust.PostalCode, &cust.Region,
			&cust.Country, &cust.Phone, &cust.Fax,
		)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		customers = append(customers, cust)
	}

	return c.JSON(customers)
}

// GetCustomerByID - GET /customer-by-id?id=X
func GetCustomerByID(c *fiber.Ctx) error {
	id := c.Query("id")

	var cust models.Customer
	err := db.Pool.QueryRow(c.Context(), db.Queries[db.StmtCustomerByID], id).Scan(
		&cust.ID, &cust.CompanyName, &cust.ContactName, &cust.ContactTitle,
		&cust.Address, &cust.City, &cust.PostalCode, &cust.Region,
		&cust.Country, &cust.Phone, &cust.Fax,
	)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(cust)
}

// SearchCustomer - GET /search-customer?term=X
func SearchCustomer(c *fiber.Ctx) error {
	term := c.Query("term") + ":*"

	rows, err := db.Pool.Query(c.Context(), db.Queries[db.StmtSearchCustomer], term)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	defer rows.Close()

	var customers []models.Customer
	for rows.Next() {
		var cust models.Customer
		err := rows.Scan(
			&cust.ID, &cust.CompanyName, &cust.ContactName, &cust.ContactTitle,
			&cust.Address, &cust.City, &cust.PostalCode, &cust.Region,
			&cust.Country, &cust.Phone, &cust.Fax,
		)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		customers = append(customers, cust)
	}

	return c.JSON(customers)
}

// GetEmployees - GET /employees?limit=X&offset=Y
func GetEmployees(c *fiber.Ctx) error {
	limit, _ := strconv.Atoi(c.Query("limit", "10"))
	offset, _ := strconv.Atoi(c.Query("offset", "0"))

	rows, err := db.Pool.Query(c.Context(), db.Queries[db.StmtEmployees], limit, offset)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	defer rows.Close()

	var employees []models.Employee
	for rows.Next() {
		var emp models.Employee
		err := rows.Scan(
			&emp.ID, &emp.LastName, &emp.FirstName, &emp.Title, &emp.TitleOfCourtesy,
			&emp.BirthDate, &emp.HireDate, &emp.Address, &emp.City, &emp.PostalCode,
			&emp.Country, &emp.HomePhone, &emp.Extension, &emp.Notes, &emp.ReportsTo,
		)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		employees = append(employees, emp)
	}

	return c.JSON(employees)
}

// GetEmployeeWithRecipient - GET /employee-with-recipient?id=X
func GetEmployeeWithRecipient(c *fiber.Ctx) error {
	id, _ := strconv.Atoi(c.Query("id"))

	var emp models.EmployeeWithRecipient
	var recipient models.Employee
	var recipientLastName, recipientFirstName, recipientTitle, recipientTitleOfCourtesy *string
	var recipientBirthDate, recipientHireDate *time.Time
	var recipientAddress, recipientCity, recipientPostalCode, recipientCountry *string
	var recipientHomePhone, recipientExtension, recipientNotes *string
	var recipientReportsTo, recipientIDVal *int

	err := db.Pool.QueryRow(c.Context(), db.Queries[db.StmtEmployeeWithRecipient], id).Scan(
		&emp.ID, &emp.LastName, &emp.FirstName, &emp.Title, &emp.TitleOfCourtesy,
		&emp.BirthDate, &emp.HireDate, &emp.Address, &emp.City, &emp.PostalCode,
		&emp.Country, &emp.HomePhone, &emp.Extension, &emp.Notes, &emp.ReportsTo,
		&recipientIDVal, &recipientLastName, &recipientFirstName, &recipientTitle, &recipientTitleOfCourtesy,
		&recipientBirthDate, &recipientHireDate, &recipientAddress, &recipientCity, &recipientPostalCode,
		&recipientCountry, &recipientHomePhone, &recipientExtension, &recipientNotes, &recipientReportsTo,
	)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	if recipientIDVal != nil {
		recipient.ID = *recipientIDVal
		recipient.LastName = ""
		if recipientLastName != nil {
			recipient.LastName = *recipientLastName
		}
		recipient.FirstName = ""
		if recipientFirstName != nil {
			recipient.FirstName = *recipientFirstName
		}
		recipient.Title = recipientTitle
		recipient.TitleOfCourtesy = recipientTitleOfCourtesy
		recipient.BirthDate = recipientBirthDate
		recipient.HireDate = recipientHireDate
		recipient.Address = recipientAddress
		recipient.City = recipientCity
		recipient.PostalCode = recipientPostalCode
		recipient.Country = recipientCountry
		recipient.HomePhone = recipientHomePhone
		recipient.Extension = recipientExtension
		recipient.Notes = recipientNotes
		recipient.ReportsTo = recipientReportsTo
		emp.Recipient = &recipient
	}

	return c.JSON([]models.EmployeeWithRecipient{emp})
}

// GetSuppliers - GET /suppliers?limit=X&offset=Y
func GetSuppliers(c *fiber.Ctx) error {
	limit, _ := strconv.Atoi(c.Query("limit", "10"))
	offset, _ := strconv.Atoi(c.Query("offset", "0"))

	rows, err := db.Pool.Query(c.Context(), db.Queries[db.StmtSuppliers], limit, offset)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	defer rows.Close()

	var suppliers []models.Supplier
	for rows.Next() {
		var sup models.Supplier
		err := rows.Scan(
			&sup.ID, &sup.CompanyName, &sup.ContactName, &sup.ContactTitle,
			&sup.Address, &sup.City, &sup.PostalCode, &sup.Region,
			&sup.Country, &sup.Phone, &sup.Fax, &sup.HomePage,
		)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		suppliers = append(suppliers, sup)
	}

	return c.JSON(suppliers)
}

// GetSupplierByID - GET /supplier-by-id?id=X
func GetSupplierByID(c *fiber.Ctx) error {
	id, _ := strconv.Atoi(c.Query("id"))

	var sup models.Supplier
	err := db.Pool.QueryRow(c.Context(), db.Queries[db.StmtSupplierByID], id).Scan(
		&sup.ID, &sup.CompanyName, &sup.ContactName, &sup.ContactTitle,
		&sup.Address, &sup.City, &sup.PostalCode, &sup.Region,
		&sup.Country, &sup.Phone, &sup.Fax, &sup.HomePage,
	)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(sup)
}

// GetProducts - GET /products?limit=X&offset=Y
func GetProducts(c *fiber.Ctx) error {
	limit, _ := strconv.Atoi(c.Query("limit", "10"))
	offset, _ := strconv.Atoi(c.Query("offset", "0"))

	rows, err := db.Pool.Query(c.Context(), db.Queries[db.StmtProducts], limit, offset)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	defer rows.Close()

	var products []models.Product
	for rows.Next() {
		var prod models.Product
		err := rows.Scan(
			&prod.ID, &prod.Name, &prod.SupplierID, &prod.CategoryID, &prod.QuantityPerUnit,
			&prod.UnitPrice, &prod.UnitsInStock, &prod.UnitsOnOrder, &prod.ReorderLevel, &prod.Discontinued,
		)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		products = append(products, prod)
	}

	return c.JSON(products)
}

// GetProductWithSupplier - GET /product-with-supplier?id=X
func GetProductWithSupplier(c *fiber.Ctx) error {
	id, _ := strconv.Atoi(c.Query("id"))

	var prod models.ProductWithSupplier
	var sup models.Supplier
	var supID *int
	var supCompanyName, supContactName, supContactTitle, supAddress, supCity *string
	var supPostalCode, supRegion, supCountry, supPhone, supFax, supHomePage *string

	err := db.Pool.QueryRow(c.Context(), db.Queries[db.StmtProductWithSupplier], id).Scan(
		&prod.ID, &prod.Name, &prod.SupplierID, &prod.CategoryID, &prod.QuantityPerUnit,
		&prod.UnitPrice, &prod.UnitsInStock, &prod.UnitsOnOrder, &prod.ReorderLevel, &prod.Discontinued,
		&supID, &supCompanyName, &supContactName, &supContactTitle, &supAddress,
		&supCity, &supPostalCode, &supRegion, &supCountry, &supPhone, &supFax, &supHomePage,
	)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	if supID != nil {
		sup.ID = *supID
		if supCompanyName != nil {
			sup.CompanyName = *supCompanyName
		}
		sup.ContactName = supContactName
		sup.ContactTitle = supContactTitle
		sup.Address = supAddress
		sup.City = supCity
		sup.PostalCode = supPostalCode
		sup.Region = supRegion
		sup.Country = supCountry
		sup.Phone = supPhone
		sup.Fax = supFax
		sup.HomePage = supHomePage
		prod.Supplier = &sup
	}

	return c.JSON([]models.ProductWithSupplier{prod})
}

// SearchProduct - GET /search-product?term=X
func SearchProduct(c *fiber.Ctx) error {
	term := c.Query("term") + ":*"

	rows, err := db.Pool.Query(c.Context(), db.Queries[db.StmtSearchProduct], term)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	defer rows.Close()

	var products []models.Product
	for rows.Next() {
		var prod models.Product
		err := rows.Scan(
			&prod.ID, &prod.Name, &prod.SupplierID, &prod.CategoryID, &prod.QuantityPerUnit,
			&prod.UnitPrice, &prod.UnitsInStock, &prod.UnitsOnOrder, &prod.ReorderLevel, &prod.Discontinued,
		)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		products = append(products, prod)
	}

	return c.JSON(products)
}

// GetOrdersWithDetails - GET /orders-with-details?limit=X&offset=Y
func GetOrdersWithDetails(c *fiber.Ctx) error {
	limit, _ := strconv.Atoi(c.Query("limit", "10"))
	offset, _ := strconv.Atoi(c.Query("offset", "0"))

	rows, err := db.Pool.Query(c.Context(), db.Queries[db.StmtOrdersWithDetails], limit, offset)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	defer rows.Close()

	var orders []models.OrderWithDetails
	for rows.Next() {
		var order models.OrderWithDetails
		err := rows.Scan(
			&order.ID, &order.ShippedDate, &order.ShipName, &order.ShipCity, &order.ShipCountry,
			&order.ProductsCount, &order.QuantitySum, &order.TotalPrice,
		)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		orders = append(orders, order)
	}

	return c.JSON(orders)
}

// GetOrderWithDetails - GET /order-with-details?id=X
func GetOrderWithDetails(c *fiber.Ctx) error {
	id, _ := strconv.Atoi(c.Query("id"))

	rows, err := db.Pool.Query(c.Context(), db.Queries[db.StmtOrderWithDetails], id)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	defer rows.Close()

	var orders []models.OrderWithDetails
	for rows.Next() {
		var order models.OrderWithDetails
		err := rows.Scan(
			&order.ID, &order.ShippedDate, &order.ShipName, &order.ShipCity, &order.ShipCountry,
			&order.ProductsCount, &order.QuantitySum, &order.TotalPrice,
		)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		orders = append(orders, order)
	}

	return c.JSON(orders)
}

// GetOrderWithDetailsAndProducts - GET /order-with-details-and-products?id=X
func GetOrderWithDetailsAndProducts(c *fiber.Ctx) error {
	id, _ := strconv.Atoi(c.Query("id"))

	// First get the order
	var order models.OrderWithDetailsAndProducts
	err := db.Pool.QueryRow(c.Context(), db.Queries[db.StmtOrderWithDetailsProducts], id).Scan(
		&order.ID, &order.OrderDate, &order.RequiredDate, &order.ShippedDate, &order.ShipVia,
		&order.Freight, &order.ShipName, &order.ShipCity, &order.ShipRegion, &order.ShipPostalCode,
		&order.ShipCountry, &order.CustomerID, &order.EmployeeID,
	)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	// Then get the details with products
	rows, err := db.Pool.Query(c.Context(), db.Queries[db.StmtOrderDetails], id)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	defer rows.Close()

	for rows.Next() {
		var detail models.OrderDetailWithProduct
		var prod models.Product
		err := rows.Scan(
			&detail.OrderID, &detail.ProductID, &detail.UnitPrice, &detail.Quantity, &detail.Discount,
			&prod.ID, &prod.Name, &prod.SupplierID, &prod.CategoryID, &prod.QuantityPerUnit,
			&prod.UnitPrice, &prod.UnitsInStock, &prod.UnitsOnOrder, &prod.ReorderLevel, &prod.Discontinued,
		)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		detail.Product = &prod
		order.Details = append(order.Details, detail)
	}

	return c.JSON([]models.OrderWithDetailsAndProducts{order})
}

// CPUUsage - GET /cpu - matches their cpu-usage endpoint
func CPUUsage(c *fiber.Ctx) error {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	return c.JSON(fiber.Map{
		"numCPU":        runtime.NumCPU(),
		"numGoroutine":  runtime.NumGoroutine(),
		"memAlloc":      m.Alloc,
		"memTotalAlloc": m.TotalAlloc,
		"memSys":        m.Sys,
	})
}
