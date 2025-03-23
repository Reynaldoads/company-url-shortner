package utils

import "github.com/stretchr/testify/mock"

type MockIDGenerator struct {
	mock.Mock
}

type MockEncryptor struct {
	mock.Mock
}

func (m *MockIDGenerator) GenerateID() int64 {
	args := m.Called()
	return args.Get(0).(int64)
}

func (m *MockEncryptor) EncryptID(id int64) string {
	args := m.Called(id)
	return args.String(0)
}
