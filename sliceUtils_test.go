package sliceutils

import (
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestSliceUtils(t *testing.T) {

	t.Run("pop", func(t *testing.T) {
		x := []int{1, 2, 3, 4, 5, 6, 7}
		expSlice := []int{1, 2, 3, 4, 5, 6}
		expValue := 7

		v, s := Pop(x)
		if expValue != v {
			t.Errorf("got  %v but expected %v", v, expValue)
		}

		if !cmp.Equal(expSlice, s) {
			t.Errorf("got  %v but expected %v", s, expSlice)
		}
	})

}
