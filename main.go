package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"


	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

var db *sql.DB

type Bioskop struct {
	ID     int     `json:"id"`
	Nama   string  `json:"nama"`
	Lokasi string  `json:"lokasi"`
	Rating float64 `json:"rating"`
}

func PostBiskop(c *gin.Context) {
	var input Bioskop

	err := c.ShouldBindJSON(&input) //bind

	//
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}

	// validasi nama dan lokasi harus diisi
	if input.Nama == "" || input.Lokasi == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Nama dan Lokasi wajib diisi"})
		return
	}

	query := `INSERT INTO bioskop_db  (nama, lokasi, rating) VALUES ($1, $2, $3) RETURNING id`

	err = db.QueryRow(query, input.Nama, input.Lokasi, input.Rating).Scan(&input.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menambahkan data"})
		return
	}

	c.JSON(http.StatusOK, input)
}

func main() {

	if err := godotenv.Load(); err != nil {
		log.Println(".env file not found")
	}

	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")
	user := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")
	dbname := os.Getenv("DB_NAME")

	connStr := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		host, port, user, password, dbname,
	)

	var err error

	db, err = sql.Open("postgres", connStr)

	if err != nil {
		log.Fatal(err)
	}

	err = db.Ping()
	if err != nil {
		log.Fatal("Gagal koneksi DB:", err)
	}

	fmt.Println("DATABASE CONNECTED!!!")

	router := gin.Default()

	router.POST("/bioskop", PostBiskop)

	fmt.Println("\nServer running di: http://localhost:8080 ...\n")
	router.Run(":8080")

}
