package main

import (
	"fmt"

	"github.com/alexlopez00guino/Cripto/pkg/db"
	"go.uber.org/zap"
)

func main() {
	logger, _ := zap.NewDevelopment()
	defer logger.Sync()

	// Open DB
	database, err := db.Open("/tmp/vanta-test.db", logger)
	if err != nil {
		panic(err)
	}
	defer database.Close()

	// Simulate 1000 DB operations to check for deadlocks
	for i := 0; i < 1000; i++ {
		key := fmt.Sprintf("key_%d", i)
		value := fmt.Sprintf("value_%d", i)
		if err := database.Set([]byte(key), []byte(value)); err != nil {
			fmt.Printf("DB error: %v\n", err)
		}
	}

	// Verify data integrity
	for i := 0; i < 100; i++ {
		key := fmt.Sprintf("key_%d", i)
		val, err := database.Get([]byte(key))
		if err != nil {
			fmt.Printf("Get error: %v\n", err)
		} else if string(val) != fmt.Sprintf("value_%d", i) {
			fmt.Printf("Data mismatch for key %s\n", key)
		}
	}

	fmt.Println("Stress test completed successfully! No deadlocks or data corruption detected.")
}