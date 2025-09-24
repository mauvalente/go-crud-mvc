package handlers

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/mauvalente/go-crud-mvc/internal/users/models"
	"github.com/mauvalente/go-crud-mvc/internal/users/services"
)

type UserHandler struct {
	userService services.UserService
}

func NewUserHandler(userService services.UserService) *UserHandler {
	return &UserHandler{
		userService: userService,
	}
}

func (uh *UserHandler) RegisterRouter(r *gin.RouterGroup) {
	users := r.Group("/users")

	users.POST("", uh.CreateUser)
	users.GET("", uh.GetUsers)
	users.GET("/:id", uh.GetUser)
	users.PUT("/:id", uh.UpdateUser)
	users.DELETE("/:id", uh.DeleteUser)
}

func (uh *UserHandler) CreateUser(ctx *gin.Context) {
	slog.Info("Entering CreateUser")
	var user models.UserTransfer

	if err := ctx.ShouldBindBodyWithJSON(&user); err != nil {
		slog.Error("Invalid request body", "error", err)
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	userdb, err := uh.userService.CreateUser(user)
	if err != nil {
		slog.Error("could not create user", "error", err)
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Could not create user"})
		return
	}
	ctx.JSON(http.StatusOK, userdb)

}
func (uh *UserHandler) GetUsers(ctx *gin.Context) {
	slog.Info("Entering U")

	usersdb, err := uh.userService.GetUsers()
	if err != nil {
		slog.Error("could not create user", "error", err)
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Could not find any user"})
		return
	}
	ctx.JSON(http.StatusOK, usersdb)
}
func (uh *UserHandler) GetUser(ctx *gin.Context) {
	slog.Info("Entering GetUser")
	idRaw := ctx.Param("id")
	idUuid, _ := uuid.Parse(idRaw)

	userdb, err := uh.userService.GetUser(idUuid)
	if err != nil {
		slog.Error("could not create user", "error", err)
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Could not get user"})
		return
	}
	ctx.JSON(http.StatusOK, userdb)
}

func (uh *UserHandler) UpdateUser(ctx *gin.Context) {
	slog.Info("Entering UpdateUser")
	var user models.UserTransfer

	if err := ctx.ShouldBindBodyWithJSON(&user); err != nil {
		slog.Error("Invalid request body", "error", err)
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	userdb, err := uh.userService.UpdateUser(user)
	if err != nil {
		slog.Error("could not create user", "error", err)
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Could not update user"})
		return
	}
	ctx.JSON(http.StatusOK, userdb)
}
func (uh *UserHandler) DeleteUser(ctx *gin.Context) {
	slog.Info("Entering DeleteUser")
	idRaw := ctx.Param("id")
	idUuid, _ := uuid.Parse(idRaw)

	userdb, err := uh.userService.DeleteUser(idUuid)
	if err != nil {
		slog.Error("could not create user", "error", err)
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Could not delete user"})
		return
	}
	ctx.JSON(http.StatusOK, userdb)
}
