import { Hono } from 'hono';
import { drizzle } from 'drizzle-orm/postgres-js';
import postgres from 'postgres';
import * as relations from './relations';
import * as schema from './schema';
import { eq, sql, asc } from 'drizzle-orm';
import { customers, details, employees, orders, products, suppliers } from './schema';
import os from 'os';

const numCPUs = os.cpus().length;
const port = Number(process.env.PORT || 3000);

const client = postgres(process.env.DATABASE_URL!, { max: 20 });
const db = drizzle(client, { schema: { ...schema, ...relations }, logger: false });

const app = new Hono();

// CPU usage endpoint
app.get('/cpu', (c) => {
  const memUsage = process.memoryUsage();
  return c.json({
    numCPU: numCPUs,
    pid: process.pid,
    memHeapUsed: memUsage.heapUsed,
    memHeapTotal: memUsage.heapTotal,
    memRss: memUsage.rss,
  });
});

app.get('/customers', async (c) => {
  const limit = Number(c.req.query('limit') || 10);
  const offset = Number(c.req.query('offset') || 0);
  const result = await db.query.customers.findMany({
    limit,
    offset,
    orderBy: [asc(customers.id)],
  });
  return c.json(result);
});

app.get('/customer-by-id', async (c) => {
  const id = c.req.query('id');
  const result = await db.query.customers.findFirst({
    where: eq(customers.id, id!),
  });
  return c.json(result);
});

app.get('/search-customer', async (c) => {
  const term = `${c.req.query('term')}:*`;
  const result = await db.query.customers.findMany({
    where: sql`to_tsvector('english', ${customers.companyName}) @@ to_tsquery('english', ${term})`,
  });
  return c.json(result);
});

app.get('/employees', async (c) => {
  const limit = Number(c.req.query('limit') || 10);
  const offset = Number(c.req.query('offset') || 0);
  const result = await db.query.employees.findMany({
    limit,
    offset,
    orderBy: [asc(employees.id)],
  });
  return c.json(result);
});

app.get('/employee-with-recipient', async (c) => {
  const id = Number(c.req.query('id'));
  const result = await db.query.employees.findMany({
    with: {
      recipient: true,
    },
    where: eq(employees.id, id),
  });
  return c.json(result);
});

app.get('/suppliers', async (c) => {
  const limit = Number(c.req.query('limit') || 10);
  const offset = Number(c.req.query('offset') || 0);
  const result = await db.query.suppliers.findMany({
    limit,
    offset,
    orderBy: [asc(suppliers.id)],
  });
  return c.json(result);
});

app.get('/supplier-by-id', async (c) => {
  const id = Number(c.req.query('id'));
  const result = await db.query.suppliers.findFirst({
    where: eq(suppliers.id, id),
  });
  return c.json(result);
});

app.get('/products', async (c) => {
  const limit = Number(c.req.query('limit') || 10);
  const offset = Number(c.req.query('offset') || 0);
  const result = await db.query.products.findMany({
    limit,
    offset,
    orderBy: [asc(products.id)],
  });
  return c.json(result);
});

app.get('/product-with-supplier', async (c) => {
  const id = Number(c.req.query('id'));
  const result = await db.query.products.findMany({
    where: eq(products.id, id),
    with: {
      supplier: true,
    },
  });
  return c.json(result);
});

app.get('/search-product', async (c) => {
  const term = `${c.req.query('term')}:*`;
  const result = await db.query.products.findMany({
    where: sql`to_tsvector('english', ${products.name}) @@ to_tsquery('english', ${term})`,
  });
  return c.json(result);
});

app.get('/orders-with-details', async (c) => {
  const limit = Number(c.req.query('limit') || 10);
  const offset = Number(c.req.query('offset') || 0);
  const result = await db
    .select({
      id: orders.id,
      shippedDate: orders.shippedDate,
      shipName: orders.shipName,
      shipCity: orders.shipCity,
      shipCountry: orders.shipCountry,
      productsCount: sql<number>`count(${details.productId})::int`,
      quantitySum: sql<number>`sum(${details.quantity})::int`,
      totalPrice: sql<number>`sum(${details.quantity} * ${details.unitPrice})::real`,
    })
    .from(orders)
    .leftJoin(details, eq(details.orderId, orders.id))
    .groupBy(orders.id)
    .orderBy(asc(orders.id))
    .limit(limit)
    .offset(offset);
  return c.json(result);
});

app.get('/order-with-details', async (c) => {
  const id = Number(c.req.query('id'));
  const result = await db
    .select({
      id: orders.id,
      shippedDate: orders.shippedDate,
      shipName: orders.shipName,
      shipCity: orders.shipCity,
      shipCountry: orders.shipCountry,
      productsCount: sql<number>`count(${details.productId})::int`,
      quantitySum: sql<number>`sum(${details.quantity})::int`,
      totalPrice: sql<number>`sum(${details.quantity} * ${details.unitPrice})::real`,
    })
    .from(orders)
    .leftJoin(details, eq(details.orderId, orders.id))
    .where(eq(orders.id, id))
    .groupBy(orders.id)
    .orderBy(asc(orders.id));
  return c.json(result);
});

app.get('/order-with-details-and-products', async (c) => {
  const id = Number(c.req.query('id'));
  const result = await db.query.orders.findMany({
    with: {
      details: {
        with: {
          product: true,
        },
      },
    },
    where: eq(orders.id, id),
  });
  return c.json(result);
});

// Single process mode for Bun
Bun.serve({
  fetch: app.fetch,
  port,
  reusePort: true,
});
console.log(`Bun server running on port ${port} (CPUs: ${numCPUs})`);
