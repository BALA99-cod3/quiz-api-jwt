// @title Quiz API
// @version 1.0
// @description API de juego de cultura general con autenticación JWT
// @host localhost:8080
// @BasePath /
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
package main

import (
	"database/sql"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	_ "github.com/go-sql-driver/mysql"
	"github.com/golang-jwt/jwt/v5"

	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "quiz-api/docs" // CAMBIA quiz-api por el nombre de tu módulo si es diferente
)

var db *sql.DB
var jwtKey = []byte("mi_clave_secreta")

type Claims struct {
	Username string `json:"username"`
	jwt.RegisteredClaims
}

type User struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type Respuesta struct {
	PreguntaID int    `json:"pregunta_id"`
	Respuesta  string `json:"respuesta"`
}

func main() {

	dsn := "root:@tcp(127.0.0.1:3306)/quiz_game"
	var err error
	db, err = sql.Open("mysql", dsn)
	if err != nil {
		panic(err)
	}

	err = db.Ping()
	if err != nil {
		panic(err)
	}

	r := gin.Default()

	// Swagger
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	r.POST("/register", Register)
	r.POST("/login", Login)

	auth := r.Group("/")
	auth.Use(AuthMiddleware())
	{
		auth.GET("/preguntas", GetPreguntas)
		auth.POST("/responder", Responder)
		auth.GET("/ranking", Ranking)
	}

	r.Run(":8080")
}

// ========================
// REGISTER
// ========================

// Register godoc
// @Summary Registrar usuario
// @Description Crea un nuevo usuario
// @Tags Auth
// @Accept json
// @Produce json
// @Param user body User true "Datos del usuario"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Router /register [post]
func Register(c *gin.Context) {
	var user User
	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Datos inválidos"})
		return
	}

	_, err := db.Exec("INSERT INTO usuarios (username, password) VALUES (?, ?)", user.Username, user.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "No se pudo registrar"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"mensaje": "Usuario registrado"})
}

// ========================
// LOGIN
// ========================

// Login godoc
// @Summary Iniciar sesión
// @Description Devuelve un token JWT
// @Tags Auth
// @Accept json
// @Produce json
// @Param user body User true "Credenciales"
// @Success 200 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Router /login [post]
func Login(c *gin.Context) {
	var user User
	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Datos inválidos"})
		return
	}

	var storedPassword string
	err := db.QueryRow("SELECT password FROM usuarios WHERE username = ?", user.Username).Scan(&storedPassword)
	if err != nil || storedPassword != user.Password {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Credenciales incorrectas"})
		return
	}

	expirationTime := time.Now().Add(1 * time.Hour)

	claims := &Claims{
		Username: user.Username,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expirationTime),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, _ := token.SignedString(jwtKey)

	c.JSON(http.StatusOK, gin.H{"token": tokenString})
}

// ========================
// PREGUNTAS
// ========================

// GetPreguntas godoc
// @Summary Obtener preguntas
// @Description Devuelve todas las preguntas
// @Tags Juego
// @Security BearerAuth
// @Produce json
// @Success 200 {array} map[string]interface{}
// @Failure 401 {object} map[string]string
// @Router /preguntas [get]
func GetPreguntas(c *gin.Context) {
	rows, err := db.Query("SELECT id, pregunta, opcion1, opcion2, opcion3, opcion4 FROM preguntas")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al obtener preguntas"})
		return
	}
	defer rows.Close()

	var preguntas []gin.H

	for rows.Next() {
		var id int
		var pregunta, op1, op2, op3, op4 string
		rows.Scan(&id, &pregunta, &op1, &op2, &op3, &op4)

		preguntas = append(preguntas, gin.H{
			"id":       id,
			"pregunta": pregunta,
			"opciones": []string{op1, op2, op3, op4},
		})
	}

	c.JSON(http.StatusOK, preguntas)
}

// ========================
// RESPONDER
// ========================

// Responder godoc
// @Summary Responder pregunta
// @Description Envía una respuesta y suma puntos
// @Tags Juego
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param respuesta body Respuesta true "Respuesta del usuario"
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} map[string]string
// @Router /responder [post]
func Responder(c *gin.Context) {
	var datos Respuesta
	c.ShouldBindJSON(&datos)

	username := c.GetString("username")

	var correcta string
	err := db.QueryRow("SELECT respuesta_correcta FROM preguntas WHERE id = ?", datos.PreguntaID).Scan(&correcta)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Pregunta no encontrada"})
		return
	}

	if datos.Respuesta == correcta {
		db.Exec("UPDATE usuarios SET puntaje_total = puntaje_total + 10 WHERE username = ?", username)
		c.JSON(http.StatusOK, gin.H{"resultado": "Correcto", "puntos": 10})
	} else {
		c.JSON(http.StatusOK, gin.H{"resultado": "Incorrecto", "puntos": 0})
	}
}

// ========================
// RANKING
// ========================

// Ranking godoc
// @Summary Ver ranking
// @Description Devuelve ranking global
// @Tags Juego
// @Security BearerAuth
// @Produce json
// @Success 200 {array} map[string]interface{}
// @Failure 401 {object} map[string]string
// @Router /ranking [get]
func Ranking(c *gin.Context) {
	rows, _ := db.Query("SELECT username, puntaje_total FROM usuarios ORDER BY puntaje_total DESC")
	defer rows.Close()

	var ranking []gin.H
	for rows.Next() {
		var username string
		var puntos int
		rows.Scan(&username, &puntos)

		ranking = append(ranking, gin.H{
			"usuario": username,
			"puntaje": puntos,
		})
	}

	c.JSON(http.StatusOK, ranking)
}

// ========================
// MIDDLEWARE JWT
// ========================

func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {

		tokenString := c.GetHeader("Authorization")

		if tokenString == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Token requerido"})
			c.Abort()
			return
		}

		tokenString = strings.TrimPrefix(tokenString, "Bearer ")

		claims := &Claims{}

		token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
			return jwtKey, nil
		})

		if err != nil || !token.Valid {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Token inválido"})
			c.Abort()
			return
		}

		c.Set("username", claims.Username)
		c.Next()
	}
}
