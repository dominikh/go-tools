package typeutil

import (
	"go/types"
	"testing"
)

func TestDereferenceR(t *testing.T) {
	pkg := types.NewPackage("pkg", "pkg")
	self := types.NewNamed(types.NewTypeName(0, pkg, "Self", nil), nil, nil)
	self.SetUnderlying(types.NewPointer(self))
	a := types.NewNamed(types.NewTypeName(0, pkg, "A", nil), nil, nil)
	b := types.NewNamed(types.NewTypeName(0, pkg, "B", nil), nil, nil)
	a.SetUnderlying(types.NewPointer(b))
	b.SetUnderlying(types.NewPointer(a))

	elem := types.NewNamed(types.NewTypeName(0, pkg, "Elem", nil), types.Typ[types.Int], nil)
	ptr := types.NewNamed(types.NewTypeName(0, pkg, "Ptr", nil), types.NewPointer(elem), nil)
	for _, tc := range []struct {
		in, want types.Type
	}{
		{elem, elem},
		{types.NewPointer(ptr), elem},
		{self, self},
		{a, a},
		{types.NewPointer(b), b},
	} {
		if got := DereferenceR(tc.in); got != tc.want {
			t.Errorf("DereferenceR(%s) = %s, want %s", tc.in, got, tc.want)
		}
	}
}
