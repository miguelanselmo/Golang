package controllers

//Gin API Rest Items Controller
import (
	"net/http" //for env
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jinzhu/gorm"
	"github.com/rs/xid"
	"gopkg.in/go-playground/validator.v9"
)

//ItemsController struct
type ItemsController struct {
	DB        *gorm.DB
	Validator *validator.Validate
}

//NewItemsController func
func NewItemsController(db *gorm.DB) *ItemsController {
	return &ItemsController{
		DB:        db,
		Validator: validator.New(),
	}
}

//GetItems func
func (ic *ItemsController) GetItems(c *gin.Context) {
	var items []Item
	ic.DB.Find(&items)
	c.JSON(http.StatusOK, gin.H{"items": items})
}

//GetItem func
func (ic *ItemsController) GetItem(c *gin.Context) {
	id := c.Param("id")
	var item Item
	ic.DB.First(&item, id)
	c.JSON(http.StatusOK, gin.H{"item": item})
}

//CreateItem func
func (ic *ItemsController) CreateItem(c *gin.Context) {
	var item Item
	err := c.ShouldBindJSON(&item)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	err = ic.Validator.Struct(item)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	item.ID = xid.New().String()
	item.CreatedAt = time.Now()
	item.UpdatedAt = time.Now()
	ic.DB.Create(&item)
	c.JSON(http.StatusOK, gin.H{"item": item})
}

//UpdateItem func
func (ic *ItemsController) UpdateItem(c *gin.Context) {
	id := c.Param("id")
	var item Item
	ic.DB.First(&item, id)
	err := c.ShouldBindJSON(&item)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	err = ic.Validator.Struct(item)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	item.UpdatedAt = time.Now()
	ic.DB.Save(&item)
	c.JSON(http.StatusOK, gin.H{"item": item})
}
