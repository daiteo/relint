package productsviewservice

type ProductsViewService struct{}

func New(a, b, c, d, e int) *ProductsViewService { // want `LINT-005: function "New" has 5 parameters, consider using a Params struct`
	return &ProductsViewService{}
}
