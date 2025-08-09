package main

import (
	"encoding/csv"
	"github.com/gin-gonic/gin"
	"os"
	"strings"
)

type DictionaryEntry struct {
	Word        string `json:"word"`
	Description string `json:"description"`
}

func main() {
	file, err := os.Open("resources/dict.csv")
	if err != nil {
		panic(err)
	}
	defer file.Close()

	csvReader := csv.NewReader(file)
	data, err := csvReader.ReadAll()
	if err != nil {
		panic(err)
	}
	wordList := make(map[string]bool)
	dictionary := make(map[string]string)
	keys := make([]string, len(data))

	for i, row := range data {
		key := strings.ToLower(row[0])
		if row[1] != "" {
			keys[i] = strings.ToLower(key)
		}
		wordList[key] = true
		dictionary[key] = row[1]
	}

	router := gin.Default()
	router.GET("/", func(c *gin.Context) {

		c.JSON(200, keys)
	})
	router.GET("/:word", func(c *gin.Context) {
		word := strings.ToLower(c.Param("word"))

		response := DictionaryEntry{word, dictionary[word]}

		if wordList[word] {
			c.JSON(200, response)
		} else {
			c.JSON(404, "Word not found")
		}

	})

	router.Run(":8080")
}
