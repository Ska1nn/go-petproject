package main

import (
	"database/sql"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
)

type Note struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"created_at"`
}

var db *sql.DB

func main() {
	var err error
	db, err = sql.Open("postgres", "postgres://myuser:mypassword@db:5432/notesdb?sslmode=disable")
	if err != nil {
		log.Fatal(err)
	}

	r := gin.Default()

	r.GET("/notes", getNotes)
	r.POST("/notes", createNote)

	go startLogger() // пример goroutine

	log.Println("Server started on :8080")
	r.Run(":8080")
}

func getNotes(c *gin.Context) {
	rows, err := db.Query("SELECT id, title, body, created_at FROM notes")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	notes := []Note{}
	for rows.Next() {
		var n Note
		if err := rows.Scan(&n.ID, &n.Title, &n.Body, &n.CreatedAt); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		notes = append(notes, n)
	}
	c.JSON(http.StatusOK, notes)
}

func createNote(c *gin.Context) {
	var n Note
	if err := c.ShouldBindJSON(&n); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	// простая валидация
	if n.Title == "" || n.Body == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "title and body required"})
		return
	}

	err := db.QueryRow(
		"INSERT INTO notes(title, body) VALUES($1,$2) RETURNING id, created_at",
		n.Title, n.Body,
	).Scan(&n.ID, &n.CreatedAt)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, n)
}

// Пример конкурентной задачи
func startLogger() {
	for {
		log.Println("Logger is running in a goroutine")
		time.Sleep(30 * time.Second)
	}
}
