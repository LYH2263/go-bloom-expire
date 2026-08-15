
package cbloom

type Filter struct {
	cnt []int
	m   uint
}

func New(m uint) *Filter {
	return &Filter{cnt: make([]int, m), m: m}
}

func (f *Filter) idx(s string) uint {
	var h uint
	for i := 0; i < len(s); i++ {
		h = h*131 + uint(s[i])
	}
	return h % f.m
}

func (f *Filter) Put(s string) { f.cnt[f.idx(s)]++ }

func (f *Filter) Delete(s string) {
	i := f.idx(s)
	if f.cnt[i] > 0 {
		f.cnt[i]--
	}
}

func (f *Filter) Contains(s string) bool { return f.cnt[f.idx(s)] > 0 }
