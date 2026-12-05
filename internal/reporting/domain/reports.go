package domain

type DashboardMetrics struct {
	TotalRooms              int     `json:"total_rooms"`
	AvailableRooms          int     `json:"available_rooms"`
	OccupiedRooms           int     `json:"occupied_rooms"`
	DirtyOrCleaningRooms    int     `json:"dirty_or_cleaning_rooms"`
	MaintenanceRooms        int     `json:"maintenance_rooms"`
	ExpectedArrivalsToday   int     `json:"expected_arrivals_today"`
	TodayCheckIns           int     `json:"today_check_ins"`
	TodayCheckOuts          int     `json:"today_check_outs"`
	TodayCollectionPaise    int64   `json:"today_collection_paise"`
	OutstandingBalancePaise int64   `json:"outstanding_balance_paise"`
	OccupancyPercent        float64 `json:"occupancy_percent"`
	CurrencyCode            string  `json:"currency_code"`
}

type PaymentMethodTotal struct {
	PaymentMethod string `json:"payment_method"`
	AmountPaise   int64  `json:"amount_paise"`
	Count         int    `json:"count"`
}

type RevenueReport struct {
	From                    string               `json:"from"`
	To                      string               `json:"to"`
	BilledSubtotalPaise     int64                `json:"billed_subtotal_paise"`
	BilledDiscountPaise     int64                `json:"billed_discount_paise"`
	BilledTaxPaise          int64                `json:"billed_tax_paise"`
	BilledTotalPaise        int64                `json:"billed_total_paise"`
	GrossCollectionsPaise   int64                `json:"gross_collections_paise"`
	RefundsPaise            int64                `json:"refunds_paise"`
	NetCollectionsPaise     int64                `json:"net_collections_paise"`
	OutstandingBalancePaise int64                `json:"outstanding_balance_paise"`
	ByPaymentMethod         []PaymentMethodTotal `json:"by_payment_method"`
	CurrencyCode            string               `json:"currency_code"`
}

type OccupancyReport struct {
	From                string  `json:"from"`
	To                  string  `json:"to"`
	TotalActiveRooms    int     `json:"total_active_rooms"`
	TotalReservations   int     `json:"total_reservations"`
	RoomNightsBooked    int     `json:"room_nights_booked"`
	RoomNightsAvailable int     `json:"room_nights_available"`
	OccupancyPercent    float64 `json:"occupancy_percent"`
}
