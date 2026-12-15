package matrix

import "testing"

func TestInverseTransform(t *testing.T) {
	m := CombineVectors(Vector(2, 1), Vector(4, 3))
	if d := Det(m); d != 2 {
		t.Fatalf("determinant = %d, want 2", d)
	}
	offset := Vector(7, -3)
	point := Add(Mul(m, Vector(3, -1)), offset)
	if x, y := point.XY(); x != 9 || y != -3 {
		t.Fatalf("transformed point = (%d, %d), want (9, -3)", x, y)
	}
	original := Mul(m.Adjugate(), Sub(point, offset)).Divide(Det(m))
	if x, y := original.XY(); x != 3 || y != -1 {
		t.Fatalf("original point = (%d, %d), want (3, -1)", x, y)
	}
}

func TestInvalidShapes(t *testing.T) {
	for name, run := range map[string]func(){
		"negative dimensions": func() { New(-2, -2) },
		"negative rows":       func() { New(1, -2) },
		"zero columns":        func() { New(0, 2) },
		"row vector":          func() { New(2, 1).XY() },
		"extra column":        func() { CombineVectors(Vector(1, 2), New(2, 2)) },
		"extra row":           func() { CombineVectors(New(1, 3), Vector(1, 2)) },
	} {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Error("expected panic")
				}
			}()
			run()
		})
	}
}
