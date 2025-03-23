package middleware

import (
	"context"
	"golang-test/internal/models"
	"golang-test/internal/repository"
	"golang-test/internal/utils/cache"
	"golang-test/pkg/common"
	"golang-test/pkg/jwtutil"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

type AuthRepo interface {
	AuthUser(s jwtutil.TokenRepo) gin.HandlerFunc
}

type auth struct {
	userRepo  repository.UserRepository
	cacheRepo cache.CacheService
}

func NewAuthRepo(userRepo repository.UserRepository, cacheRepo cache.CacheService) AuthRepo {
	return &auth{
		userRepo:  userRepo,
		cacheRepo: cacheRepo,
	}
}

type authHeader struct {
	IDToken string `header:"Authorization"`
}

// used to help extract validation errors
type invalidArgument struct {
	Field string `json:"field"`
	Value string `json:"value"`
	Tag   string `json:"tag"`
	Param string `json:"param"`
}

func (au *auth) AuthUser(s jwtutil.TokenRepo) gin.HandlerFunc {
	return func(c *gin.Context) {
		h := authHeader{}

		if err := c.ShouldBindHeader(&h); err != nil {
			if errs, ok := err.(validator.ValidationErrors); ok {
				var invalidArgs []invalidArgument

				for _, err := range errs {
					invalidArgs = append(invalidArgs, invalidArgument{
						err.Field(),
						err.Value().(string),
						err.Tag(),
						err.Param(),
					})
				}

				c.JSON(http.StatusUnauthorized, gin.H{
					"error":       "Invalid request parameters. See invalidArgs",
					"invalidArgs": invalidArgs,
				})
				c.Abort()
				return
			}

			c.JSON(http.StatusUnauthorized, gin.H{
				"error": err,
			})
			c.Abort()
			return
		}

		idTokenHeader := strings.Split(h.IDToken, "Bearer ")

		if len(idTokenHeader) < 2 {

			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Must provide Authorization header with format `Bearer {token}`",
			})
			c.Abort()
			return
		}

		userInfo, err := s.ValidateAccessToken(idTokenHeader[1])

		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Provided token is invalid",
			})
			c.Abort()
			return
		}

		common.SetUser(c, &models.User{
			UserId: userInfo.UserId,
			RoleId: userInfo.RoleId,
		})

		resourceAccessId := c.GetHeader("X-Resource-Id")
		resId, err := strconv.Atoi(resourceAccessId)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Provided resource id in header is invalid",
			})
			c.Abort()
			return
		}
		// valid := au.userRepo.ValidateAccess(c.Request.Context(), userInfo.RoleId, int64(resId))
		valid, err := au.validateAccess(c.Request.Context(), userInfo.RoleId, resId)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Authorization failed",
			})
			c.Abort()
			return
		}
		if !valid {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Access is denied",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

func (au *auth) validateAccess(ctx context.Context, roleId int32, resId int) (bool, error) {

	mappings, err := au.cacheRepo.GetValues(ctx, strconv.Itoa(int(roleId)))
	if err != nil {
		return false, err
	}

	mappingArr := strings.Split(mappings, ",")
	valid := slices.Contains[[]string, string](mappingArr, strconv.Itoa(resId))
	return valid, nil

}
