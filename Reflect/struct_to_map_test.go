package Reflect

import (
	"github.com/stretchr/testify/require"
	"testing"
	"time"
)

func TestStructToMap(t *testing.T) {
	type Queue struct {
		CreatedAt              *time.Time `db:"created_at" json:"jcreated_at"`
		UpdatedAt              time.Time  `db:"updated_at" json:"jupdated_at"`
		ProcessingDate         time.Time  `db:"processing_date" json:"jprocessing_date"`
		UpdatedBy              string     `db:"updated_by" json:"jupdated_by"`
		QueueID                string     `db:"queue_id" json:"jqueue_id"`
		AccountID              string     `db:"account_id" json:"jaccount_id"`
		TransactionType        string     `db:"transaction_type" json:"jtransaction_type"`
		TransactionReferenceID *string    `db:"transaction_reference_id" json:"jtransaction_reference_id"`
		InvoiceCurrency        string     `db:"invoice_currency" json:"jinvoice_currency"`
		Status                 string     `db:"status" json:"jstatus"`
		Amount                 int        `db:"amount" json:"jamount"`
	}

	var now = time.Now()
	var referId = "ref_test"

	type args struct {
		in      any
		tagName string
	}
	tests := []struct {
		name string
		args args
		want map[string]any
	}{
		{
			name: "happy path",
			args: args{
				in: &Queue{
					CreatedAt:              &now,
					UpdatedAt:              now,
					ProcessingDate:         now,
					UpdatedBy:              "test one",
					QueueID:                "abcd",
					AccountID:              "123456",
					TransactionType:        "test",
					TransactionReferenceID: &referId,
					InvoiceCurrency:        "INR",
					Status:                 "active",
					Amount:                 25,
				},
				tagName: "db",
			},
			want: map[string]any{
				"account_id":               "123456",
				"amount":                   25,
				"created_at":               &now,
				"invoice_currency":         "INR",
				"processing_date":          now,
				"queue_id":                 "abcd",
				"status":                   "active",
				"transaction_reference_id": &referId,
				"transaction_type":         "test",
				"updated_at":               now,
				"updated_by":               "test one",
			},
		},
		{
			name: "happy path 2",
			args: args{
				in: &Queue{
					CreatedAt:              &now,
					UpdatedAt:              now,
					ProcessingDate:         now,
					UpdatedBy:              "test one",
					QueueID:                "abcd",
					AccountID:              "123456",
					TransactionType:        "test",
					TransactionReferenceID: &referId,
					InvoiceCurrency:        "INR",
					Status:                 "active",
					Amount:                 25,
				},
				tagName: "json",
			},
			want: map[string]any{
				"jaccount_id":               "123456",
				"jamount":                   25,
				"jcreated_at":               &now,
				"jinvoice_currency":         "INR",
				"jprocessing_date":          now,
				"jqueue_id":                 "abcd",
				"jstatus":                   "active",
				"jtransaction_reference_id": &referId,
				"jtransaction_type":         "test",
				"jupdated_at":               now,
				"jupdated_by":               "test one",
			},
		},
		{
			name: "happy path nil pointer",
			args: args{
				in: &Queue{
					CreatedAt:              nil,
					UpdatedAt:              now,
					ProcessingDate:         now,
					UpdatedBy:              "test one",
					QueueID:                "abcd",
					AccountID:              "123456",
					TransactionType:        "test",
					TransactionReferenceID: nil,
					InvoiceCurrency:        "INR",
					Status:                 "active",
					Amount:                 25,
				},
				tagName: "db",
			},
			want: map[string]any{
				"account_id":               "123456",
				"amount":                   25,
				"created_at":               (*time.Time)(nil),
				"invoice_currency":         "INR",
				"processing_date":          now,
				"queue_id":                 "abcd",
				"status":                   "active",
				"transaction_reference_id": (*string)(nil),
				"transaction_type":         "test",
				"updated_at":               now,
				"updated_by":               "test one",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := StructToMap(tt.args.in, tt.args.tagName)

			for k, v := range tt.want {
				require.Equal(t, v, got[k])
			}
		})
	}
}
