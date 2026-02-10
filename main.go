package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"os"
	"sync"
	"time"
)

type CurrencyConverter struct {
	apiKey    string
	cache     map[string]ConvData
	cacheSync sync.RWMutex
}

type ConvData struct {
	rate    float64
	timeEnd time.Time
}

func NewCurrencyConverter(apiKey string) *CurrencyConverter {
	return &CurrencyConverter{
		apiKey: apiKey,
		cache:  make(map[string]ConvData),
	}
}

func (c *CurrencyConverter) GetCurrency(from, to string) (float64, error) {
	nameMoney := from + "-" + to

	// Блокируем мьютекс для чтения (чтобы никто не мог писать в кэш)
	c.cacheSync.RLock()
	if cached, ok := c.cache[nameMoney]; ok && time.Now().Before(cached.timeEnd) {
		return cached.rate, nil
		// Разблокируем мьютекс
		c.cacheSync.RUnlock()
	}
	c.cacheSync.RUnlock()

	// Формируем url для обращения к сайту
	url := fmt.Sprintf("https://v6.exchangerate-api.com/v6/%s/latest/%s", c.apiKey, from)

	// Отправляем GET запрос и получаем resp
	resp, err := http.Get(url)
	if err != nil {
		return 0, err
	}
	// Отложенное закрытие
	defer resp.Body.Close()
	// Читаем в body все из resp.Body
	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return 0, err
	}
	// Создвем data для хранения пар валют и их курса
	var data map[string]interface{}
	err = json.Unmarshal(body, &data)
	if err != nil {
		return 0, fmt.Errorf("Ошибка преобразования: %v", err)
	}

	if data["result"] != "success" {
		return 0, fmt.Errorf("Ошибка API: %v", err)
	}

	rates := data["conversion_rates"].(map[string]interface{})
	// В rate помещаем то что находится в to то есть закрываем валютную пару
	rate, ok := rates[to].(float64)
	if !ok {
		return 0, fmt.Errorf("currency not found %v", err)
	}

	c.cacheSync.Lock()
	c.cache[nameMoney] = ConvData{
		rate:    rate,
		timeEnd: time.Now().Add(10 * time.Minute),
	}
	c.cacheSync.Unlock()
	return rate, nil
}

func (c *CurrencyConverter) Convert(amount float64, from, to string) (float64, error) {
	rate, err := c.GetCurrency(from, to)
	if err != nil {
		return 0, err
	}
	return amount * rate, nil
}

func main() {
	apiKey := "2a5a7811f6c86e9066a2290b"

	if apiKey == "ваш Api" {
		fmt.Println("Получите API ключ на сайте exchangerate")
		os.Exit(1)
	}

	converter := NewCurrencyConverter(apiKey)

	currencies := []struct {
		rate     float64
		from, to string
	}{
		{100, "USD", "EUR"},
		{200, "CAD", "USD"},
		{2, "CHF", "USD"},
	}

	for _, c := range currencies {
		result, err := converter.Convert(c.rate, c.from, c.to)
		if err != nil {
			fmt.Printf("Ошибка конвертации %s-%s", c.from, c.to)
			continue
		}
		fmt.Printf("%s %.2f -  %.2f %s \n", c.from, c.rate, result, c.to)

		cur, err := converter.GetCurrency(c.from, c.to)
		if err != nil {
			fmt.Printf("Ошибка: %v", err)
		}
		fmt.Println("Курс: 1 %s = %.4f %s \n", c.from, cur, c.to)
	}
}
