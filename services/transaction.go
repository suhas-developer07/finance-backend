package services

import (
	"context"
	"errors"
	"finance-backend/config"
	"finance-backend/models"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var ErrTransactionNotFound = errors.New("transaction not found")

type TransactionService struct{}

func (s *TransactionService) Create(req models.CreateTransactionRequest, createdBy string) (*models.Transaction, error) {
	col := config.GetCollection("transactions")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	date, err := time.Parse("2006-01-02", req.Date)
	if err != nil {
		return nil, errors.New("date must be in YYYY-MM-DD format")
	}

	creatorID, err := primitive.ObjectIDFromHex(createdBy)
	if err != nil {
		return nil, errors.New("invalid creator ID")
	}

	now := time.Now().UTC()
	tx := models.Transaction{
		ID:        primitive.NewObjectID(),
		Amount:    req.Amount,
		Type:      req.Type,
		Category:  req.Category,
		Date:      date.UTC(),
		Notes:     req.Notes,
		CreatedBy: creatorID,
		CreatedAt: now,
		UpdatedAt: now,
	}

	if _, err := col.InsertOne(ctx, tx); err != nil {
		return nil, err
	}

	return &tx, nil
}

func (s *TransactionService) GetAll(filter models.TransactionFilter) ([]models.Transaction, int64, error) {
	col := config.GetCollection("transactions")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	query := bson.M{}

	if filter.Type != "" {
		query["type"] = filter.Type
	}
	if filter.Category != "" {
		query["category"] = filter.Category
	}

	if filter.StartDate != "" || filter.EndDate != "" {
		dateQuery := bson.M{}
		if filter.StartDate != "" {
			start, err := time.Parse("2006-01-02", filter.StartDate)
			if err == nil {
				dateQuery["$gte"] = start.UTC()
			}
		}
		if filter.EndDate != "" {
			end, err := time.Parse("2006-01-02", filter.EndDate)
			if err == nil {
				dateQuery["$lte"] = end.Add(24*time.Hour - time.Second).UTC()
			}
		}
		if len(dateQuery) > 0 {
			query["date"] = dateQuery
		}
	}

	total, err := col.CountDocuments(ctx, query)
	if err != nil {
		return nil, 0, err
	}

	page := filter.Page
	limit := filter.Limit
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}

	skip := int64((page - 1) * limit)
	opts := options.Find().
		SetSkip(skip).
		SetLimit(int64(limit)).
		SetSort(bson.D{{Key: "date", Value: -1}})

	cursor, err := col.Find(ctx, query, opts)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)

	var transactions []models.Transaction
	if err := cursor.All(ctx, &transactions); err != nil {
		return nil, 0, err
	}

	return transactions, total, nil
}

func (s *TransactionService) GetByID(id string) (*models.Transaction, error) {
	col := config.GetCollection("transactions")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, errors.New("invalid transaction ID")
	}

	var tx models.Transaction
	err = col.FindOne(ctx, bson.M{"_id": objID}).Decode(&tx)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, ErrTransactionNotFound
	}
	if err != nil {
		return nil, err
	}

	return &tx, nil
}

func (s *TransactionService) Update(id string, req models.UpdateTransactionRequest) (*models.Transaction, error) {
	col := config.GetCollection("transactions")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, errors.New("invalid transaction ID")
	}

	fields := bson.M{"updated_at": time.Now().UTC()}

	if req.Amount > 0 {
		fields["amount"] = req.Amount
	}
	if req.Type != "" {
		fields["type"] = req.Type
	}
	if req.Category != "" {
		fields["category"] = req.Category
	}
	if req.Notes != "" {
		fields["notes"] = req.Notes
	}
	if req.Date != "" {
		date, err := time.Parse("2006-01-02", req.Date)
		if err != nil {
			return nil, errors.New("date must be in YYYY-MM-DD format")
		}
		fields["date"] = date.UTC()
	}

	after := options.After
	opts := options.FindOneAndUpdate().SetReturnDocument(after)

	var updated models.Transaction
	err = col.FindOneAndUpdate(ctx, bson.M{"_id": objID}, bson.M{"$set": fields}, opts).Decode(&updated)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, ErrTransactionNotFound
	}
	if err != nil {
		return nil, err
	}

	return &updated, nil
}

func (s *TransactionService) Delete(id string) error {
	col := config.GetCollection("transactions")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return errors.New("invalid transaction ID")
	}

	result, err := col.DeleteOne(ctx, bson.M{"_id": objID})
	if err != nil {
		return err
	}
	if result.DeletedCount == 0 {
		return ErrTransactionNotFound
	}

	return nil
}
