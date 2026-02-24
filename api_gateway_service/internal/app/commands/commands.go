package commands

import (
	"github.com/kawaiiRichard/5s-test-backend/api_gateway_service/internal/dto"
	uuid "github.com/satori/go.uuid"
)

type Commands struct {
	InvoiceHandlersList InvoiceHandlersListCmdHandler
	UpdateProduct       UpdateProductCmdHandler
	DeleteProduct       DeleteProductCmdHandler
	GetWeather          GetWeatherCmdHandler 
}

func NewCommands(invoiceHandlersList InvoiceHandlersListCmdHandler, updateProduct UpdateProductCmdHandler, deleteProduct DeleteProductCmdHandler, getWeather GetWeatherCmdHandler,) *Commands {
	return &Commands{InvoiceHandlersList: invoiceHandlersList, UpdateProduct: updateProduct, DeleteProduct: deleteProduct, GetWeather: getWeather, }
}

type InvoiceHandlersListCommand struct {
	InvoiceHandlerListReqDto *dto.InvoiceHandlersListReqDto
}

func NewInvoiceHandlersListCommand(invoiceHandlerListReqDto *dto.InvoiceHandlersListReqDto) *InvoiceHandlersListCommand {
	return &InvoiceHandlersListCommand{InvoiceHandlerListReqDto: invoiceHandlerListReqDto}
}

type UpdateProductCommand struct {
	UpdateDto *dto.UpdateProductDto
}

func NewUpdateProductCommand(updateDto *dto.UpdateProductDto) *UpdateProductCommand {
	return &UpdateProductCommand{UpdateDto: updateDto}
}

type DeleteProductCommand struct {
	ProductID uuid.UUID `json:"productId" validate:"required"`
}

func NewDeleteProductCommand(productID uuid.UUID) *DeleteProductCommand {
	return &DeleteProductCommand{ProductID: productID}
}
