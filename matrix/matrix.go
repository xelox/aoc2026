package matrix

import (
	"fmt"
	"iter"
	"strings"
)

type Matrix struct {
	arr     []int
	columns int
	rows    int
}

func New(columns, rows int) Matrix {
	if columns <= 0 || rows <= 0 {
		panic("matrix must have at least 1 column and 1 row")
	}
	arr := make([]int, columns*rows)
	return Matrix{
		arr:     arr,
		columns: columns,
		rows:    rows,
	}
}

func Vector(x, y int) Matrix {
	m := New(1, 2)
	m.arr[0] = x
	m.arr[1] = y
	return m
}

func (m Matrix) XY() (int, int) {
	if m.columns != 1 || m.rows != 2 {
		panic("can't make a coordinate object from this matrix.")
	}
	return m.arr[0], m.arr[1]
}

func CombineVectors(a, b Matrix) Matrix {
	ax, ay := a.XY()
	bx, by := b.XY()
	m := New(2, 2)
	m.Set(0, 0, ax)
	m.Set(0, 1, ay)
	m.Set(1, 0, bx)
	m.Set(1, 1, by)
	return m
}

func Sub(a, b Matrix) Matrix {
	if a.columns != b.columns || a.rows != b.rows {
		panic("matrix subtraction can only be done on matrices of same size and shape")
	}
	output := New(a.columns, a.rows)
	for i := range output.arr {
		output.arr[i] = a.arr[i] - b.arr[i]
	}
	return output
}

func Add(a, b Matrix) Matrix {
	if a.columns != b.columns || a.rows != b.rows {
		panic("matrix addition can only be done on matrices of same size and shape")
	}
	output := New(a.columns, a.rows)
	for i := range output.arr {
		output.arr[i] = a.arr[i] + b.arr[i]
	}
	return output
}

func (m Matrix) All() iter.Seq[int] {
	return func(yield func(int) bool) {
		for _, v := range m.arr {
			if !yield(v) {
				return
			}
		}
	}
}

func (m Matrix) Adjugate() Matrix {
	if m.columns != 2 || m.rows != 2 {
		panic("can't get the adjugate of a non 2x2 matrix")
	}
	output := New(2, 2)
	output.Set(0, 0, m.Get(1, 1))
	output.Set(1, 1, m.Get(0, 0))
	output.Set(1, 0, -m.Get(1, 0))
	output.Set(0, 1, -m.Get(0, 1))
	return output
}

func (m Matrix) Scale(scalar int) Matrix {
	output := New(m.columns, m.rows)
	for i, v := range m.arr {
		output.arr[i] = v * scalar
	}
	return output
}

func (m Matrix) Divide(scalar int) Matrix {
	if scalar == 0 {
		panic("Division by zero")
	}
	output := New(m.columns, m.rows)
	for i, v := range m.arr {
		if v%scalar != 0 {
			panic("Non-exact integer Division")
		}
		output.arr[i] = v / scalar
	}
	return output
}

func Det(m Matrix) int {
	if m.columns != 2 || m.rows != 2 {
		panic("can't calculate the determinant of a non 2x2 matrix")
	}
	return m.Get(0, 0)*m.Get(1, 1) - m.Get(1, 0)*m.Get(0, 1)
}

func (m Matrix) index(x, y int) int {
	if x < 0 || y < 0 || x >= m.columns || y >= m.rows {
		panic(fmt.Sprintf("matrix %dx%d operation out of bounds [%d, %d]", m.columns, m.rows, x, y))
	}
	return x*m.rows + y
}

func (m *Matrix) Set(x, y, v int) { m.arr[m.index(x, y)] = v }

func (m Matrix) Get(x, y int) int { return m.arr[m.index(x, y)] }

func Mul(a, b Matrix) Matrix {
	if a.columns != b.rows {
		panic("can't perform matrix multiplication: a.columns != b.rows")
	}
	c := New(b.columns, a.rows)
	for y := range c.rows {
		for x := range c.columns {
			var v int = 0
			for k := range a.columns {
				v += a.Get(k, y) * b.Get(x, k)
			}
			c.Set(x, y, v)
		}
	}
	return c
}

func (m Matrix) Print() {
	strs := make([]string, m.columns*m.rows)
	colSizes := make([]int, m.columns)
	for y := range m.rows {
		for x := range m.columns {
			e := m.Get(x, y)
			s := fmt.Sprint(e)
			if len(s) > colSizes[x] {
				colSizes[x] = len(s)
			}
			strs[x*m.rows+y] = s
		}
	}
	for y := range m.rows {
		fmt.Printf("| ")
		for x := range m.columns {
			s := strs[x*m.rows+y]
			postPadding := colSizes[x] - len(s)
			fmt.Printf("%s%s ", s, strings.Repeat(" ", postPadding))
		}
		fmt.Println("|")
	}
}
