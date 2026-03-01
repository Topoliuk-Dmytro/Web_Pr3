package calculator

import "math"

// ConsumptionInput - вхідні дані для розрахунку енергоспоживання
type ConsumptionInput struct {
	PowerW      float64 // потужність приладу, Вт
	HoursPerDay float64 // годин на добу
	DaysPerMonth float64 // днів на місяць (робочих)
	Tariff      float64 // тариф, грн/кВт·год
}

// ConsumptionResult - результат розрахунку
type ConsumptionResult struct {
	KWhPerDay    float64 // кВт·год на добу
	KWhPerMonth  float64 // кВт·год на місяць
	CostPerMonth float64 // вартість на місяць, грн
	CostPerYear  float64 // вартість на рік, грн
}

// Calculate - розрахунок енергоспоживання та вартості
func Calculate(in ConsumptionInput) ConsumptionResult {
	kWhPerDay := (in.PowerW / 1000) * in.HoursPerDay
	kWhPerMonth := kWhPerDay * in.DaysPerMonth
	costPerMonth := kWhPerMonth * in.Tariff
	costPerYear := costPerMonth * 12

	return ConsumptionResult{
		KWhPerDay:    round(kWhPerDay, 4),
		KWhPerMonth:  round(kWhPerMonth, 2),
		CostPerMonth: round(costPerMonth, 2),
		CostPerYear:  round(costPerYear, 2),
	}
}

// CompareInput - дані для порівняння двох варіантів (наприклад, лампа розжарювання vs LED)
type CompareInput struct {
	PowerOld float64 // потужність старого приладу, Вт
	PowerNew float64 // потужність нового приладу, Вт
	HoursPerDay float64
	DaysPerMonth float64
	Tariff float64
}

// CompareResult - результат порівняння
type CompareResult struct {
	OldCostPerMonth float64
	NewCostPerMonth float64
	SavingsPerMonth float64
	SavingsPerYear  float64
	PaybackMonths   float64 // окупність при різниці ціни (якщо задано)
}

// Compare - порівняння енергоспоживання двох приладів
func Compare(in CompareInput, priceDiff float64) CompareResult {
	old := Calculate(ConsumptionInput{
		PowerW: in.PowerOld, HoursPerDay: in.HoursPerDay,
		DaysPerMonth: in.DaysPerMonth, Tariff: in.Tariff,
	})
	new := Calculate(ConsumptionInput{
		PowerW: in.PowerNew, HoursPerDay: in.HoursPerDay,
		DaysPerMonth: in.DaysPerMonth, Tariff: in.Tariff,
	})

	savingsPerMonth := old.CostPerMonth - new.CostPerMonth
	savingsPerYear := old.CostPerYear - new.CostPerYear

	payback := 0.0
	if savingsPerMonth > 0 && priceDiff > 0 {
		payback = priceDiff / savingsPerMonth
	}

	return CompareResult{
		OldCostPerMonth: old.CostPerMonth,
		NewCostPerMonth: new.CostPerMonth,
		SavingsPerMonth: round(savingsPerMonth, 2),
		SavingsPerYear:  round(savingsPerYear, 2),
		PaybackMonths:   round(payback, 1),
	}
}

func round(x float64, decimals int) float64 {
	factor := math.Pow(10, float64(decimals))
	return math.Round(x*factor) / factor
}
