package router

import (
	"github.com/Subhadip-Rapido/testGo/go-bootcamp_e1888/e_com/internal/controller"
	"github.com/Subhadip-Rapido/testGo/go-bootcamp_e1888/e_com/internal/middleware"
	"github.com/gin-gonic/gin"
)

func SetUpRouter(authCtr *controller.AuthController, productCtr *controller.ProductController, screct string) *gin.Engine {
	r := gin.Default()

	api := r.Group("/v1")
	{
		auth := api.Group("/auth")
		{
			auth.POST("/login", authCtr.Login)
			auth.POST("/registration", authCtr.RegisterUser)
		}

		product := api.Group("/products")
		{
			product.GET("", productCtr.GetAllProducts)
		}

		admin := api.Group("/admin")
		admin.Use(middleware.AuthMiddleware(screct), middleware.AdminOnly())
		{
			admin.PUT("/users/:id", authCtr.UpdateUserDetails)
			admin.DELETE("/users/:id", authCtr.DeleteUser)
			adminProduct := admin.Group("/products")
			{
				adminProduct.POST("/addNewProduct", productCtr.CreateProduct)
				adminProduct.PUT("/:id", productCtr.UpdateProduct)
				adminProduct.DELETE("/:id", productCtr.RemoveProduct)
			}
		}

	}
	return r
}
