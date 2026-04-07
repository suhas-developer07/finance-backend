package services

import (
	"context"
	"finance-backend/config"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)


type Summary struct {
	TotalIncome   float64 `json:"total_income"`
	TotalExpenses float64 `json:"total_expenses"`
	NetBalance    float64 `json:"net_balance"`
	TotalRecords  int64   `json:"total_records"`
}

type CategoryTotal struct {
	Category string  `json:"category" bson:"_id"`
	Total    float64 `json:"total"    bson:"total"`
	Count    int     `json:"count"    bson:"count"`
}

type MonthlyTrend struct {
	Year    int     `json:"year"     bson:"year"`
	Month   int     `json:"month"    bson:"month"`
	Income  float64 `json:"income"   bson:"income"`
	Expense float64 `json:"expense"  bson:"expense"`
	Net     float64 `json:"net"      bson:"net"`
}

type RecentTransaction struct {
	ID       interface{} `json:"id"       bson:"_id"`
	Amount   float64     `json:"amount"   bson:"amount"`
	Type     string      `json:"type"     bson:"type"`
	Category string      `json:"category" bson:"category"`
	Date     time.Time   `json:"date"     bson:"date"`
	Notes    string      `json:"notes"    bson:"notes"`
}

type DashboardService struct{}

func (s *DashboardService) GetSummary() (*Summary, error) {
	col := config.GetCollection("transactions")
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	pipeline := mongo.Pipeline{
		{{Key: "$group", Value: bson.D{
			{Key: "_id", Value: nil},
			{Key: "total_income", Value: bson.D{
				{Key: "$sum", Value: bson.D{
					{Key: "$cond", Value: bson.A{
						bson.D{{Key: "$eq", Value: bson.A{"$type", "income"}}},
						"$amount",
						0,
					}},
				}},
			}},
			{Key: "total_expenses", Value: bson.D{
				{Key: "$sum", Value: bson.D{
					{Key: "$cond", Value: bson.A{
						bson.D{{Key: "$eq", Value: bson.A{"$type", "expense"}}},
						"$amount",
						0,
					}},
				}},
			}},
			{Key: "total_records", Value: bson.D{{Key: "$sum", Value: 1}}},
		}}},
	}

	cursor, err := col.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	summary := &Summary{}
	if cursor.Next(ctx) {
		var raw struct {
			TotalIncome   float64 `bson:"total_income"`
			TotalExpenses float64 `bson:"total_expenses"`
			TotalRecords  int64   `bson:"total_records"`
		}
		if err := cursor.Decode(&raw); err != nil {
			return nil, err
		}
		summary.TotalIncome = raw.TotalIncome
		summary.TotalExpenses = raw.TotalExpenses
		summary.NetBalance = raw.TotalIncome - raw.TotalExpenses
		summary.TotalRecords = raw.TotalRecords
	}

	return summary, nil
}

func (s *DashboardService) GetCategoryTotals(txType string) ([]CategoryTotal, error) {
	col := config.GetCollection("transactions")
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	matchFilter := bson.M{}
	if txType == "income" || txType == "expense" {
		matchFilter = bson.M{"type": txType}
	}

	pipeline := mongo.Pipeline{
		{{Key: "$match", Value: matchFilter}},
		{{Key: "$group", Value: bson.D{
			{Key: "_id", Value: "$category"},
			{Key: "total", Value: bson.D{{Key: "$sum", Value: "$amount"}}},
			{Key: "count", Value: bson.D{{Key: "$sum", Value: 1}}},
		}}},
		{{Key: "$sort", Value: bson.D{{Key: "total", Value: -1}}}},
	}

	cursor, err := col.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var results []CategoryTotal
	if err := cursor.All(ctx, &results); err != nil {
		return nil, err
	}

	return results, nil
}

func (s *DashboardService) GetMonthlyTrends(months int) ([]MonthlyTrend, error) {
	col := config.GetCollection("transactions")
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	if months < 1 || months > 24 {
		months = 6
	}

	since := time.Now().UTC().AddDate(0, -months, 0)

	pipeline := mongo.Pipeline{
		{{Key: "$match", Value: bson.M{
			"date": bson.M{"$gte": since},
		}}},
		{{Key: "$group", Value: bson.D{
			{Key: "_id", Value: bson.D{
				{Key: "year", Value: bson.D{{Key: "$year", Value: "$date"}}},
				{Key: "month", Value: bson.D{{Key: "$month", Value: "$date"}}},
			}},
			{Key: "income", Value: bson.D{
				{Key: "$sum", Value: bson.D{
					{Key: "$cond", Value: bson.A{
						bson.D{{Key: "$eq", Value: bson.A{"$type", "income"}}},
						"$amount", 0,
					}},
				}},
			}},
			{Key: "expense", Value: bson.D{
				{Key: "$sum", Value: bson.D{
					{Key: "$cond", Value: bson.A{
						bson.D{{Key: "$eq", Value: bson.A{"$type", "expense"}}},
						"$amount", 0,
					}},
				}},
			}},
		}}},
		{{Key: "$project", Value: bson.D{
			{Key: "_id", Value: 0},
			{Key: "year", Value: "$_id.year"},
			{Key: "month", Value: "$_id.month"},
			{Key: "income", Value: 1},
			{Key: "expense", Value: 1},
			{Key: "net", Value: bson.D{{Key: "$subtract", Value: bson.A{"$income", "$expense"}}}},
		}}},
		{{Key: "$sort", Value: bson.D{
			{Key: "year", Value: 1},
			{Key: "month", Value: 1},
		}}},
	}

	cursor, err := col.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var trends []MonthlyTrend
	if err := cursor.All(ctx, &trends); err != nil {
		return nil, err
	}

	return trends, nil
}

func (s *DashboardService) GetRecentActivity(limit int) ([]RecentTransaction, error) {
	col := config.GetCollection("transactions")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if limit < 1 || limit > 50 {
		limit = 10
	}

	pipeline := mongo.Pipeline{
		{{Key: "$sort", Value: bson.D{{Key: "date", Value: -1}}}},
		{{Key: "$limit", Value: int64(limit)}},
		{{Key: "$project", Value: bson.D{
			{Key: "amount", Value: 1},
			{Key: "type", Value: 1},
			{Key: "category", Value: 1},
			{Key: "date", Value: 1},
			{Key: "notes", Value: 1},
		}}},
	}

	cursor, err := col.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var results []RecentTransaction
	if err := cursor.All(ctx, &results); err != nil {
		return nil, err
	}

	return results, nil
}