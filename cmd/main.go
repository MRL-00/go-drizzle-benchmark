package main

import (
	"context"
	"log"
	"os"
	"runtime"

	"github.com/drizzle-benchmark/go-server/internal/db"
	"github.com/drizzle-benchmark/go-server/internal/handlers"
	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"
)

func main() {
	// Load .env file
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	// Use all available CPUs
	runtime.GOMAXPROCS(runtime.NumCPU())

	// Connect to database
	ctx := context.Background()
	if err := db.Connect(ctx); err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Create Fiber app with optimized config
	app := fiber.New(fiber.Config{
		// Disable startup banner for cleaner logs
		DisableStartupMessage: false,
		// Prefork enables multiple Go processes (like Bun's cluster mode)
		Prefork: os.Getenv("PREFORK") == "true",
		// Reduce memory allocations
		ReduceMemoryUsage: false,
		// JSON encoder - use default (fast enough)
	})

	// Routes - matching Drizzle benchmark exactly
	app.Get("/cpu", handlers.CPUUsage)
	app.Get("/customers", handlers.GetCustomers)
	app.Get("/customer-by-id", handlers.GetCustomerByID)
	app.Get("/search-customer", handlers.SearchCustomer)
	app.Get("/employees", handlers.GetEmployees)
	app.Get("/employee-with-recipient", handlers.GetEmployeeWithRecipient)
	app.Get("/suppliers", handlers.GetSuppliers)
	app.Get("/supplier-by-id", handlers.GetSupplierByID)
	app.Get("/products", handlers.GetProducts)
	app.Get("/product-with-supplier", handlers.GetProductWithSupplier)
	app.Get("/search-product", handlers.SearchProduct)
	app.Get("/orders-with-details", handlers.GetOrdersWithDetails)
	app.Get("/order-with-details", handlers.GetOrderWithDetails)
	app.Get("/order-with-details-and-products", handlers.GetOrderWithDetailsAndProducts)

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	log.Printf("Starting Go server on port %s (CPUs: %d, Prefork: %s)\n", 
		port, runtime.NumCPU(), os.Getenv("PREFORK"))
	
	if err := app.Listen(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
