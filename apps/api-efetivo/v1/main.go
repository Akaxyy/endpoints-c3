package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"strings"

	_ "efetivo-c3/docs"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

var (
	db     *pgxpool.Pool
	apiKey string
)

type Employee struct {
	Name     string `json:"name" example:"Ana Silva"`
	Function string `json:"function" example:"Analista"`
}

type HealthResponse struct {
	Status string `json:"status" example:"ok"`
}

type ErrorResponse struct {
	Error string `json:"error" example:"api key invalida"`
}

// @title API Efetivo
// @version 1.0
// @description API para listar employees retornando name e function.
// @BasePath /
// @securityDefinitions.apikey ApiKeyAuth
// @in header
// @name X-API-Key
func main() {
	loadEnv()

	databaseURL := os.Getenv("DATABASE_URL")
	apiKey = os.Getenv("API_KEY")
	port := os.Getenv("PORT")

	if databaseURL == "" {
		log.Fatal("DATABASE_URL nao configurada")
	}
	if apiKey == "" {
		log.Fatal("API_KEY nao configurada")
	}
	if port == "" {
		port = "8080"
	}

	var err error
	db, err = pgxpool.New(context.Background(), databaseURL)
	if err != nil {
		log.Fatalf("erro ao conectar no banco: %v", err)
	}
	defer db.Close()

	router := gin.Default()

	router.GET("/health", healthHandler)
	router.GET("/employees", apiKeyMiddleware(apiKey), employeesHandler)
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	log.Printf("API rodando na porta %s", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatal(err)
	}
}

// healthHandler godoc
// @Summary Verifica se a API esta online
// @Tags health
// @Produce json
// @Success 200 {object} HealthResponse
// @Router /health [get]
func healthHandler(c *gin.Context) {
	c.JSON(http.StatusOK, HealthResponse{Status: "ok"})
}

// employeesHandler godoc
// @Summary Lista employees
// @Description Retorna os campos name e function da tabela employees.
// @Tags employees
// @Produce json
// @Security ApiKeyAuth
// @Success 200 {array} Employee
// @Failure 401 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /employees [get]
func employeesHandler(c *gin.Context) {
	rows, err := db.Query(c.Request.Context(), `select name, "function" from employees`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "erro ao buscar employees"})
		return
	}
	defer rows.Close()

	employees := []Employee{}
	for rows.Next() {
		var employee Employee
		if err := rows.Scan(&employee.Name, &employee.Function); err != nil {
			c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "erro ao ler employees"})
			return
		}
		employees = append(employees, employee)
	}

	if err := rows.Err(); err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "erro ao finalizar leitura"})
		return
	}

	c.JSON(http.StatusOK, employees)
}

func apiKeyMiddleware(expectedAPIKey string) gin.HandlerFunc {
	return func(c *gin.Context) {
		apiKey := c.GetHeader("X-API-Key")
		if apiKey == "" {
			auth := c.GetHeader("Authorization")
			if strings.HasPrefix(strings.ToLower(auth), "bearer ") {
				apiKey = strings.TrimSpace(auth[7:])
			}
		}

		if strings.TrimSpace(apiKey) != strings.TrimSpace(expectedAPIKey) {
			c.AbortWithStatusJSON(http.StatusUnauthorized, ErrorResponse{Error: "api key invalida"})
			return
		}

		c.Next()
	}
}

func loadEnv() {
	content, err := os.ReadFile(".env.local")
	if err != nil {
		return
	}

	for _, line := range strings.Split(string(content), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		key, value, found := strings.Cut(line, "=")
		if !found {
			continue
		}

		key = strings.TrimSpace(key)
		value = strings.Trim(strings.TrimSpace(value), `"'`)
		if key != "" {
			_ = os.Setenv(key, value)
		}
	}
}
