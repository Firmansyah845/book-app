package helper

import (
	"math"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// PaginationParams holds parsed pagination, filter, and sort parameters.
type PaginationParams struct {
	Page    int
	PerPage int
	Sort    string
	Order   string
	Search  string
}

// DefaultPageSize is the default number of items per page.
const DefaultPageSize = 10

// MaxPageSize is the maximum allowed items per page.
const MaxPageSize = 100

// ParsePagination extracts pagination params from the query string.
func ParsePagination(c *gin.Context) PaginationParams {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	if page < 1 {
		page = 1
	}

	perPage, _ := strconv.Atoi(c.DefaultQuery("per_page", strconv.Itoa(DefaultPageSize)))
	if perPage < 1 {
		perPage = DefaultPageSize
	}
	if perPage > MaxPageSize {
		perPage = MaxPageSize
	}

	sort := c.DefaultQuery("sort", "created_at")
	order := c.DefaultQuery("order", "desc")
	if order != "asc" && order != "desc" {
		order = "desc"
	}

	search := c.Query("search")

	return PaginationParams{
		Page:    page,
		PerPage: perPage,
		Sort:    sort,
		Order:   order,
		Search:  search,
	}
}

// Paginate applies pagination to a GORM query and returns the meta.
// It uses Session to create a clean count query (without Preloads),
// then applies sorting, offset, and limit on the original query for data retrieval.
func Paginate(db *gorm.DB, p PaginationParams, dest interface{}, allowedSorts map[string]string) (*Meta, error) {
	var total int64

	// Use a new session for Count to avoid interference from Preload/Order clauses.
	// GORM's Count with Preload can cause unexpected SQL; Session isolates the count query.
	countQuery := db.Session(&gorm.Session{})
	if err := countQuery.Count(&total).Error; err != nil {
		return nil, err
	}

	// Map sort field to actual column name (whitelist approach prevents SQL injection)
	sortColumn, ok := allowedSorts[p.Sort]
	if !ok {
		sortColumn = "created_at"
	}

	offset := (p.Page - 1) * p.PerPage

	if err := db.Order(sortColumn + " " + p.Order).
		Offset(offset).
		Limit(p.PerPage).
		Find(dest).Error; err != nil {
		return nil, err
	}

	totalPages := int64(math.Ceil(float64(total) / float64(p.PerPage)))

	return &Meta{
		Page:       p.Page,
		PerPage:    p.PerPage,
		Total:      total,
		TotalPages: totalPages,
	}, nil
}
