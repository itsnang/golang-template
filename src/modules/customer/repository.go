package customer


type Repository interface {
	FindAll() ([]*Customer, error)
}

type InMemoryRepository struct {
	data map[string]*Customer
}

func NewInMemoryRepository() Repository {
	return &InMemoryRepository{
		data: map[string]*Customer{
			"1": {Message: "Hello world"},
		},
	}
}

func (r *InMemoryRepository) FindAll() ([]*Customer, error) {
	datas := make([]*Customer, 0, len(r.data))
	for _, d := range r.data {
		datas = append(datas, d)
	}
	return datas, nil
}
