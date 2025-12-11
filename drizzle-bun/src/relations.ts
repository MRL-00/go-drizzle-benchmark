import { relations } from 'drizzle-orm';
import { customers, employees, suppliers, products, orders, details } from './schema';

export const customersRelations = relations(customers, ({ many }) => ({
  orders: many(orders),
}));

export const employeesRelations = relations(employees, ({ one, many }) => ({
  recipient: one(employees, {
    fields: [employees.reportsTo],
    references: [employees.id],
  }),
  orders: many(orders),
}));

export const suppliersRelations = relations(suppliers, ({ many }) => ({
  products: many(products),
}));

export const productsRelations = relations(products, ({ one, many }) => ({
  supplier: one(suppliers, {
    fields: [products.supplierId],
    references: [suppliers.id],
  }),
  details: many(details),
}));

export const ordersRelations = relations(orders, ({ one, many }) => ({
  customer: one(customers, {
    fields: [orders.customerId],
    references: [customers.id],
  }),
  employee: one(employees, {
    fields: [orders.employeeId],
    references: [employees.id],
  }),
  details: many(details),
}));

export const detailsRelations = relations(details, ({ one }) => ({
  order: one(orders, {
    fields: [details.orderId],
    references: [orders.id],
  }),
  product: one(products, {
    fields: [details.productId],
    references: [products.id],
  }),
}));
