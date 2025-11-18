package services

// HelloService handles business logic for hello operations
type HelloService struct{}

// NewHelloService creates a new instance of HelloService
func NewHelloService() *HelloService {
	return &HelloService{}
}

// GetHelloMessage returns a hello message
func (s *HelloService) GetHelloMessage() string {
	return "hello world"
}

