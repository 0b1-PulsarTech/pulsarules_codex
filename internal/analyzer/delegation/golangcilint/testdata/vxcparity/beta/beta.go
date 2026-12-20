package beta

import "errors"

type Shape interface{ Area() int }

type Square struct{ Side int }

func (square Square) Area() int { return square.Side * square.Side }

func AsSquare(shape Shape) Square {
	return shape.(Square)
}

func Load(name string) error {
	err := check(name)
	if err != nil {
		return nil
	}
	return errors.New("loaded")
}

func check(name string) error {
	if name == "" {
		return errors.New("empty")
	}
	return nil
}
