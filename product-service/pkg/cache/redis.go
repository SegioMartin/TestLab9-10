package cache

import (
	"context"
	"fmt"
	"github.com/go-redis/redis/v8"
	"os"
	"time"
)

var rdb *redis.Client
var ctx = context.Background()

// Инициализация Redis клиента
func InitRedisClient() {
	redisHost := os.Getenv("REDIS_HOST") // Читаем переменную окружения
	redisPort := os.Getenv("REDIS_PORT")

	rdb = redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%s", redisHost, redisPort), // Подключаемся по адресу контейнера
		Password: "",                                         // Если пароль отсутствует
		DB:       0,                                          // База данных по умолчанию
	})

	_, err := rdb.Ping(ctx).Result()
	if err != nil {
		panic(fmt.Sprintf("Failed to connect to Redis: %v", err))
	}
	fmt.Println("Connected to Redis!")
}

func GetFromCache(key string) (string, error) {
	val, err := rdb.Get(ctx, key).Result()
	if err == redis.Nil {
		fmt.Printf("Cache miss for key: %s\n", key)
		return "", nil
	} else if err != nil {
		return "", err
	}
	return val, nil
}

func SetToCache(key string, value string, expiration time.Duration) error {
	fmt.Printf("Setting cache for key: %s", key)
	err := rdb.Set(ctx, key, value, expiration).Err()
	return err
}
