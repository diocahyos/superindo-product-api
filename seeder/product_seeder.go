package seeder

import (
	"log/slog"
	"superindo-product-api/internal/product/entity"

	"gorm.io/gorm"
)

// SeedProducts insert sample product data if the table is empty.
func SeedProducts(db *gorm.DB, log *slog.Logger) error {
	var count int64
	db.Model(&entity.Product{}).Count(&count)
	if count > 0 {
		log.Info("products already seeded, skipping")
		return nil
	}

	products := []entity.Product{
		{Name: "Bayam", Type: entity.ProductTypeSayuran, Price: 5000, Stock: 100},
		{Name: "Kangkung", Type: entity.ProductTypeSayuran, Price: 4000, Stock: 80},
		{Name: "Wortel", Type: entity.ProductTypeSayuran, Price: 8000, Stock: 60},
		{Name: "Dada Ayam", Type: entity.ProductTypeProtein, Price: 35000, Stock: 50},
		{Name: "Ikan Salmon", Type: entity.ProductTypeProtein, Price: 95000, Stock: 20},
		{Name: "Telur Ayam", Type: entity.ProductTypeProtein, Price: 28000, Stock: 200},
		{Name: "Apel Fuji", Type: entity.ProductTypeBuah, Price: 25000, Stock: 40},
		{Name: "Pisang Cavendish", Type: entity.ProductTypeBuah, Price: 15000, Stock: 70},
		{Name: "Jeruk Mandarin", Type: entity.ProductTypeBuah, Price: 30000, Stock: 35},
		{Name: "Chitato", Type: entity.ProductTypeSnack, Price: 12000, Stock: 150},
		{Name: "Oreo", Type: entity.ProductTypeSnack, Price: 10000, Stock: 120},
		{Name: "Tango", Type: entity.ProductTypeSnack, Price: 8000, Stock: 90},
	}

	if err := db.Create(&products).Error; err != nil {
		return err
	}

	log.Info("products seeded", slog.Int("count", len(products)))
	return nil
}
