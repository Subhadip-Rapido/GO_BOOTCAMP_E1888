package controller

import (
	"context"
	"net/http"
	"time"

	"github.com/Subhadip-Rapido/testGo/go-bootcamp_e1888/e_com/internal/model"
	"github.com/Subhadip-Rapido/testGo/go-bootcamp_e1888/e_com/internal/service"
	"github.com/gin-gonic/gin"
)

type ProductController struct {
	svc service.ProductService
}

func NewProductController(svc service.ProductService) *ProductController {
	return &ProductController{svc: svc}
}

func (p *ProductController) CreateProduct(g *gin.Context) {
	var product model.Product
	err := g.ShouldBindJSON(&product)
	if err != nil {
		g.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	tokenUserId, exists := g.Get("userId")
	if !exists {
		g.JSON(http.StatusBadRequest, gin.H{"error": "User ID is required"})
		return
	}
	tokenUserIdStr := tokenUserId.(string)
	headerUserId := g.GetHeader("UserId")
	if headerUserId == "" {
		g.JSON(http.StatusBadRequest, gin.H{"error": "User ID is required"})
		return
	}
	if headerUserId != tokenUserIdStr {
		g.JSON(http.StatusForbidden, gin.H{"error": "You are not authorized to create a product"})
		return
	}

	product.CreatedBy = headerUserId
	ctx, cancel := context.WithTimeout(g.Request.Context(), 5*time.Second)
	defer cancel()
	res, err := p.svc.Create(ctx, &product)

	if err != nil {
		g.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	g.JSON(http.StatusOK, res)

}

func (p *ProductController) GetAllProducts(g *gin.Context) {

	ctx, cancel := context.WithTimeout(g.Request.Context(), 5*time.Second)
	defer cancel()

	products, err := p.svc.GetAll(ctx)
	if err != nil {
		g.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if len(products) == 0 {
		g.JSON(http.StatusNotFound, gin.H{"message": "No products found"})
		return
	}

	g.JSON(http.StatusOK, products)
}

func (p *ProductController) UpdateProduct(g *gin.Context) {
	ctx, cancel := context.WithTimeout(g.Request.Context(), 5*time.Second)
	defer cancel()

	id := g.Param("id")

	var product model.Product

	err := g.ShouldBindJSON(&product)
	if err != nil {
		g.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	res, err := p.svc.Update(ctx, id, &product)
	if err != nil {
		g.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	g.JSON(http.StatusOK, gin.H{
		"message": "Product updated successfully",
		"data":    res,
	})

}

func (p *ProductController) RemoveProduct(g *gin.Context) {

	id := g.Param("id")
	ctx, cancel := context.WithTimeout(g.Request.Context(), 5*time.Second)
	defer cancel()

	err := p.svc.Remove(ctx, id)
	if err != nil {
		g.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	g.JSON(http.StatusOK, gin.H{"message": "Deleted successfully",
		"id": id})
}
