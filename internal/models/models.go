package models

import "time"

type Customer struct {
	ID           string  `json:"id"`
	CompanyName  string  `json:"companyName"`
	ContactName  *string `json:"contactName"`
	ContactTitle *string `json:"contactTitle"`
	Address      *string `json:"address"`
	City         *string `json:"city"`
	PostalCode   *string `json:"postalCode"`
	Region       *string `json:"region"`
	Country      *string `json:"country"`
	Phone        *string `json:"phone"`
	Fax          *string `json:"fax"`
}

type Employee struct {
	ID              int        `json:"id"`
	LastName        string     `json:"lastName"`
	FirstName       string     `json:"firstName"`
	Title           *string    `json:"title"`
	TitleOfCourtesy *string    `json:"titleOfCourtesy"`
	BirthDate       *time.Time `json:"birthDate"`
	HireDate        *time.Time `json:"hireDate"`
	Address         *string    `json:"address"`
	City            *string    `json:"city"`
	PostalCode      *string    `json:"postalCode"`
	Country         *string    `json:"country"`
	HomePhone       *string    `json:"homePhone"`
	Extension       *string    `json:"extension"`
	Notes           *string    `json:"notes"`
	ReportsTo       *int       `json:"reportsTo"`
}

type EmployeeWithRecipient struct {
	Employee
	Recipient *Employee `json:"recipient"`
}

type Supplier struct {
	ID           int     `json:"id"`
	CompanyName  string  `json:"companyName"`
	ContactName  *string `json:"contactName"`
	ContactTitle *string `json:"contactTitle"`
	Address      *string `json:"address"`
	City         *string `json:"city"`
	PostalCode   *string `json:"postalCode"`
	Region       *string `json:"region"`
	Country      *string `json:"country"`
	Phone        *string `json:"phone"`
	Fax          *string `json:"fax"`
	HomePage     *string `json:"homePage"`
}

type Product struct {
	ID              int      `json:"id"`
	Name            string   `json:"name"`
	SupplierID      *int     `json:"supplierId"`
	CategoryID      *int     `json:"categoryId"`
	QuantityPerUnit *string  `json:"quantityPerUnit"`
	UnitPrice       *float64 `json:"unitPrice"`
	UnitsInStock    *int     `json:"unitsInStock"`
	UnitsOnOrder    *int     `json:"unitsOnOrder"`
	ReorderLevel    *int     `json:"reorderLevel"`
	Discontinued    *int     `json:"discontinued"`
}

type ProductWithSupplier struct {
	Product
	Supplier *Supplier `json:"supplier"`
}

type Order struct {
	ID             int        `json:"id"`
	OrderDate      *time.Time `json:"orderDate"`
	RequiredDate   *time.Time `json:"requiredDate"`
	ShippedDate    *time.Time `json:"shippedDate"`
	ShipVia        *int       `json:"shipVia"`
	Freight        *float64   `json:"freight"`
	ShipName       *string    `json:"shipName"`
	ShipCity       *string    `json:"shipCity"`
	ShipRegion     *string    `json:"shipRegion"`
	ShipPostalCode *string    `json:"shipPostalCode"`
	ShipCountry    *string    `json:"shipCountry"`
	CustomerID     *string    `json:"customerId"`
	EmployeeID     *int       `json:"employeeId"`
}

type OrderDetail struct {
	OrderID   int     `json:"orderId"`
	ProductID int     `json:"productId"`
	UnitPrice float64 `json:"unitPrice"`
	Quantity  int     `json:"quantity"`
	Discount  float64 `json:"discount"`
}

type OrderWithDetails struct {
	ID            int        `json:"id"`
	ShippedDate   *time.Time `json:"shippedDate"`
	ShipName      *string    `json:"shipName"`
	ShipCity      *string    `json:"shipCity"`
	ShipCountry   *string    `json:"shipCountry"`
	ProductsCount *int       `json:"productsCount"`
	QuantitySum   *int       `json:"quantitySum"`
	TotalPrice    *float64   `json:"totalPrice"`
}

type OrderDetailWithProduct struct {
	OrderDetail
	Product *Product `json:"product"`
}

type OrderWithDetailsAndProducts struct {
	Order
	Details []OrderDetailWithProduct `json:"details"`
}
