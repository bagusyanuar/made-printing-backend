package domain

import "errors"

var (
	ErrExpenseCategoryNotFound = errors.New("expense category not found")
	ErrInvalidGroup            = errors.New("invalid expense category group")
	ErrProductCategoryNotFound = errors.New("product category not found")
	ErrInvalidSequence         = errors.New("invalid expense category sequence")
)
