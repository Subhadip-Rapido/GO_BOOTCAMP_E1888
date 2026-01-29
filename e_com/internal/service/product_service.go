package service

import (
	"context"

	"github.com/Subhadip-Rapido/testGo/go-bootcamp_e1888/e_com/internal/model"
	"github.com/Subhadip-Rapido/testGo/go-bootcamp_e1888/e_com/internal/repository"
)

type ProductService interface {
	Create(ctx context.Context, p *model.Product) (*model.Product, error)
	GetAll(ctx context.Context) ([]*model.Product, error)
	Update(ctx context.Context, pid string, p *model.Product) (*model.Product, error)
	Remove(ctx context.Context, pid string) error
}

type productService struct {
	repo repository.ProductRepository
}

// Create implements [ProductService].
func (p *productService) Create(ctx context.Context, pm *model.Product) (*model.Product, error) {
	res, err := p.repo.AddNewProduct(ctx, pm)
	if err != nil {
		return nil, err
	}

	return res, nil
}

// GetAll implements [ProductService].
func (p *productService) GetAll(ctx context.Context) ([]*model.Product, error) {
	products, err := p.repo.GetAllProducts(ctx)
	if err != nil {

		return nil, err
	}

	return products, nil

}

func (p *productService) Update(ctx context.Context, pid string, pm *model.Product) (*model.Product, error) {
	return p.repo.UpdateProduct(ctx, pid, pm)
}

func (p *productService) Remove(ctx context.Context, pid string) error {
	err := p.repo.DeleteProduct(ctx, pid)
	if err != nil {
		return err
	}
	return nil
}

func NewProductService(repo repository.ProductRepository) ProductService {
	return &productService{repo: repo}
}
