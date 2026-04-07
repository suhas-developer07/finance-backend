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

var ErrUserNotFound = errors.New("user not found")

type UserService struct{}

func (s *UserService) GetAll(page, limit int) ([]models.UserResponse, int64, error) {
	col := config.GetCollection("users")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}

	total, err := col.CountDocuments(ctx, bson.M{})
	if err != nil {
		return nil, 0, err
	}

	skip := int64((page - 1) * limit)
	opts := options.Find().
		SetSkip(skip).
		SetLimit(int64(limit)).
		SetSort(bson.D{{Key: "created_at", Value: -1}})

	cursor, err := col.Find(ctx, bson.M{}, opts)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)

	var users []models.User
	if err := cursor.All(ctx, &users); err != nil {
		return nil, 0, err
	}

	responses := make([]models.UserResponse, len(users))
	for i, u := range users {
		responses[i] = u.ToResponse()
	}

	return responses, total, nil
}


func (s *UserService) UpdateRole(targetID, requesterID string, req models.UpdateRoleRequest) (*models.UserResponse, error) {
	if targetID == requesterID {
		return nil, errors.New("admins cannot change their own role")
	}

	col := config.GetCollection("users")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	objID, err := primitive.ObjectIDFromHex(targetID)
	if err != nil {
		return nil, errors.New("invalid user ID")
	}

	after := options.After
	opts := options.FindOneAndUpdate().SetReturnDocument(after)

	update := bson.M{
		"$set": bson.M{
			"role":       req.Role,
			"updated_at": time.Now().UTC(),
		},
	}

	var updated models.User
	err = col.FindOneAndUpdate(ctx, bson.M{"_id": objID}, update, opts).Decode(&updated)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, ErrUserNotFound
	}
	if err != nil {
		return nil, err
	}

	resp := updated.ToResponse()
	return &resp, nil
}

func (s *UserService) UpdateStatus(targetID, requesterID string, req models.UpdateStatusRequest) (*models.UserResponse, error) {
	if targetID == requesterID {
		return nil, errors.New("admins cannot change their own status")
	}

	col := config.GetCollection("users")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	objID, err := primitive.ObjectIDFromHex(targetID)
	if err != nil {
		return nil, errors.New("invalid user ID")
	}

	after := options.After
	opts := options.FindOneAndUpdate().SetReturnDocument(after)

	update := bson.M{
		"$set": bson.M{
			"status":     req.Status,
			"updated_at": time.Now().UTC(),
		},
	}

	var updated models.User
	err = col.FindOneAndUpdate(ctx, bson.M{"_id": objID}, update, opts).Decode(&updated)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, ErrUserNotFound
	}
	if err != nil {
		return nil, err
	}

	resp := updated.ToResponse()
	return &resp, nil
}
