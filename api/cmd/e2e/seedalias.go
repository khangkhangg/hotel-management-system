package main

import "hotelpms/api/internal/demoseed"

// The sample data lives in demoseed so the demo hotel can use it too; these keep the tests' names.
var (
	populateDemo     = demoseed.PopulateDemo
	seedSources      = demoseed.SeedSources
	seedMeals        = demoseed.SeedMeals
	seedLongStay     = demoseed.SeedLongStay
	seedHistory      = demoseed.SeedHistory
	clearHistory     = demoseed.ClearHistory
	populateSchedule = demoseed.PopulateSchedule
	seedDuty         = demoseed.SeedDuty
	hotelNow         = demoseed.HotelNow
)
