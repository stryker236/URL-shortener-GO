package config

import     "gorm.io/driver/postgres"
import    "gorm.io/gorm"
import    "log"


func ConnectDB() *gorm.DB {
    dsn := "host=localhost user=postgres password=postgres dbname=url_shortener port=5432 sslmode=disable"
    db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
    if err != nil {
        log.Fatal("Failed to connect to database:", err)
    }
    return db
}
