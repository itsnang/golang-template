package customer

type Service interface {
	GetAll() ([]*Customer, error)
}

type repository struct {
	repo Repository
}

func InitializedService(r Repository) Service {
	return &repository{repo: r}
}

func (s *repository) GetAll() ([]*Customer, error) {
	return s.repo.FindAll()
}
