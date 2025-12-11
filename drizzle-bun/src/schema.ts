import { pgTable, varchar, serial, text, date, integer, decimal, smallint, real, primaryKey } from 'drizzle-orm/pg-core';

// Customers
export const customers = pgTable('customers', {
  id: varchar('id', { length: 5 }).primaryKey(),
  companyName: varchar('company_name', { length: 40 }).notNull(),
  contactName: varchar('contact_name', { length: 30 }),
  contactTitle: varchar('contact_title', { length: 30 }),
  address: varchar('address', { length: 60 }),
  city: varchar('city', { length: 15 }),
  postalCode: varchar('postal_code', { length: 10 }),
  region: varchar('region', { length: 15 }),
  country: varchar('country', { length: 15 }),
  phone: varchar('phone', { length: 24 }),
  fax: varchar('fax', { length: 24 }),
});

// Employees
export const employees = pgTable('employees', {
  id: serial('id').primaryKey(),
  lastName: varchar('last_name', { length: 20 }).notNull(),
  firstName: varchar('first_name', { length: 10 }).notNull(),
  title: varchar('title', { length: 30 }),
  titleOfCourtesy: varchar('title_of_courtesy', { length: 25 }),
  birthDate: date('birth_date'),
  hireDate: date('hire_date'),
  address: varchar('address', { length: 60 }),
  city: varchar('city', { length: 15 }),
  postalCode: varchar('postal_code', { length: 10 }),
  country: varchar('country', { length: 15 }),
  homePhone: varchar('home_phone', { length: 24 }),
  extension: varchar('extension', { length: 4 }),
  notes: text('notes'),
  reportsTo: integer('reports_to'),
});

// Suppliers
export const suppliers = pgTable('suppliers', {
  id: serial('id').primaryKey(),
  companyName: varchar('company_name', { length: 40 }).notNull(),
  contactName: varchar('contact_name', { length: 30 }),
  contactTitle: varchar('contact_title', { length: 30 }),
  address: varchar('address', { length: 60 }),
  city: varchar('city', { length: 15 }),
  postalCode: varchar('postal_code', { length: 10 }),
  region: varchar('region', { length: 15 }),
  country: varchar('country', { length: 15 }),
  phone: varchar('phone', { length: 24 }),
  fax: varchar('fax', { length: 24 }),
  homePage: text('home_page'),
});

// Categories
export const categories = pgTable('categories', {
  id: serial('id').primaryKey(),
  categoryName: varchar('category_name', { length: 15 }).notNull(),
  description: text('description'),
});

// Products
export const products = pgTable('products', {
  id: serial('id').primaryKey(),
  name: varchar('name', { length: 40 }).notNull(),
  supplierId: integer('supplier_id'),
  categoryId: integer('category_id'),
  quantityPerUnit: varchar('quantity_per_unit', { length: 20 }),
  unitPrice: decimal('unit_price', { precision: 10, scale: 2 }),
  unitsInStock: smallint('units_in_stock'),
  unitsOnOrder: smallint('units_on_order'),
  reorderLevel: smallint('reorder_level'),
  discontinued: integer('discontinued').default(0),
});

// Shippers
export const shippers = pgTable('shippers', {
  id: serial('id').primaryKey(),
  companyName: varchar('company_name', { length: 40 }).notNull(),
  phone: varchar('phone', { length: 24 }),
});

// Orders
export const orders = pgTable('orders', {
  id: serial('id').primaryKey(),
  customerId: varchar('customer_id', { length: 5 }),
  employeeId: integer('employee_id'),
  orderDate: date('order_date'),
  requiredDate: date('required_date'),
  shippedDate: date('shipped_date'),
  shipVia: integer('ship_via'),
  freight: decimal('freight', { precision: 10, scale: 2 }),
  shipName: varchar('ship_name', { length: 40 }),
  shipAddress: varchar('ship_address', { length: 60 }),
  shipCity: varchar('ship_city', { length: 15 }),
  shipRegion: varchar('ship_region', { length: 15 }),
  shipPostalCode: varchar('ship_postal_code', { length: 10 }),
  shipCountry: varchar('ship_country', { length: 15 }),
});

// Order Details
export const details = pgTable('order_details', {
  orderId: integer('order_id').notNull(),
  productId: integer('product_id').notNull(),
  unitPrice: decimal('unit_price', { precision: 10, scale: 2 }).notNull(),
  quantity: smallint('quantity').notNull(),
  discount: real('discount').default(0),
}, (table) => ({
  pk: primaryKey({ columns: [table.orderId, table.productId] }),
}));
