package valueobject

import "fmt"

// Capacity gom các rule về số lượng slot của một course.
type Capacity struct {
	max     int16
	current int16
}

func NewCapacity(max, current int16) (Capacity, error) {
	if max <= 0 {
		return Capacity{}, fmt.Errorf("max slot must be positive")
	}
	if current < 0 {
		return Capacity{}, fmt.Errorf("current slot cannot be negative")
	}
	if current > max {
		return Capacity{}, fmt.Errorf("current slot cannot exceed max slot")
	}
	return Capacity{max: max, current: current}, nil
}

func (c Capacity) Max() int16     { return c.max }
func (c Capacity) Current() int16 { return c.current }

func (c Capacity) IsFull() bool {
	return c.current >= c.max
}

// Enroll tăng current nếu còn chỗ.
func (c Capacity) Enroll() (Capacity, error) {
	if c.IsFull() {
		return c, fmt.Errorf("course is full")
	}
	c.current++
	return c, nil
}

// Withdraw giảm current nếu đang có sinh viên.
func (c Capacity) Withdraw() (Capacity, error) {
	if c.current <= 0 {
		return c, fmt.Errorf("no enrolled students to withdraw")
	}
	c.current--
	return c, nil
}
