package main

type strategyPatternForCalculation interface {
	GetSplitAmount(paidBy int32, members map[int32]float32) map[int32]float32
}

type EqualSplit struct {
	amount float32
}

func NewEqualSplit(amount float32) *EqualSplit {
	return &EqualSplit{
		amount:  amount,
	}
}

func (e *EqualSplit) GetSplitAmount(paidBy int32, members map[int32]float32) map[int32]float32 {
	splitAmount := e.amount / float32(len(members))

	split := make(map[int32]float32)
	for member := range members {
		if member == paidBy {
			continue
		}
		split[member] = splitAmount
	}
	return split
}

type PercentageSplit struct {
	amount float32
	percentage map[int32]float32
}

func NewPercentageSplit(amount float32, percentage map[int32]float32) *PercentageSplit {
	return &PercentageSplit{
		amount:     amount,
		percentage: percentage,
	}
}

func (p *PercentageSplit) GetSplitAmount(paidBy int32, members map[int32]float32) map[int32]float32 {
	split := make(map[int32]float32)
	for member, percent := range p.percentage {
		if member == paidBy {
			continue
		}
		split[member] = p.amount * percent / 100
	}
	return split
}

type ExactSplit struct {
	amount float32
	exact map[int32]float32
}

func NewExactSplit(amount float32, exact map[int32]float32) *ExactSplit {
	return &ExactSplit{
		amount:  amount,
		exact:   exact,
	}
}

func (e *ExactSplit) GetSplitAmount(paidBy int32, members map[int32]float32) map[int32]float32 {
	var total float32
	for _, exactAmount := range e.exact {
		total += exactAmount
	}
	if total != e.amount {
		return nil
	}
	split := make(map[int32]float32)
	for member, exactAmount := range e.exact {
		if member == paidBy {
			continue
		}
		split[member] = exactAmount
	}
	return split
}
