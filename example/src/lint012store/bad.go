package productstore

import "github.com/daiteo/relint/example/src/lint012core/model"

type ProductStore struct{}

func (s *ProductStore) ListProductAssets() []*model.ProductAsset { // want `LINT-012: store function "ListProductAssets" must not return core/model types`
	return nil
}

func (s *ProductStore) listProductAssets() []*model.ProductAsset {
	return nil
}
