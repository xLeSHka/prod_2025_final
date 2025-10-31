package validator

//import (
//	"errors"
//	"fmt"
//	"github.com/gin-gonic/gin"
//	"github.com/gin-gonic/gin/binding"
//	"github.com/go-playground/validator/v10"
//)
//
//type Validator struct {
//	validator *validator.Validate
//}
//var ErrFailedBinding = errors.New("failed binding request")
//func NewValidator() *Validator {
//	v := &Validator{validator: validator.New()}
//	if err := v.validator.RegisterValidation()
//}
//func (v *Validator) Validate(i any) error {
//	return v.validator.Struct(i)
//}
//func (v *Validator) ShouldBindJSON(c *gin.Context,i interface{}) error {
//	if err := c.ShouldBindJSON(i); err != nil {
//		return fmt.Errorf("validator.ShouldBindJSON, error: %w",ErrFailedBinding)
//	}
//	return v.Validate(i)
//}
//func (v *Validator) ShouldBindQuery(c *gin.Context,i interface{}) error {
//	if err := c.ShouldBindQuery(i); err != nil {
//		return fmt.Errorf("validator.ShouldBindQuery, error: %w",ErrFailedBinding)
//	}
//	return v.Validate(i)
//}
//func (v *Validator) ShouldBindUri(c *gin.Context,i interface{}) error {
//	if err := c.ShouldBindUri(i); err != nil {
//		return fmt.Errorf("validator.ShouldBindUri, error: %w",ErrFailedBinding)
//	}
//	return v.Validate(i)
//}
