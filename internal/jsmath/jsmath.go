// Package jsmath ports the fdlibm functions V8 uses for Math.pow, Math.sin,
// Math.cos and Math.log10 (src/base/ieee754.cc of V8 12.4, the engine of
// Node 22), so that Go computes the same bits as JavaScript.
// Go's math package uses other algorithms whose results differ in the last
// bit for many inputs.
//
// Every product that feeds an addition is wrapped in float64(...): Go may
// otherwise fuse them into FMA instructions on arm64, which changes results.
package jsmath

import "math"

func hi(x float64) int32  { return int32(math.Float64bits(x) >> 32) }
func lo(x float64) uint32 { return uint32(math.Float64bits(x)) }

func fromWords(h int32, l uint32) float64 {
	return math.Float64frombits(uint64(uint32(h))<<32 | uint64(l))
}

func withLo(x float64, l uint32) float64 { return fromWords(hi(x), l) }
func withHi(x float64, h int32) float64  { return fromWords(h, lo(x)) }

func c(bits uint64) float64 { return math.Float64frombits(bits) }

// ---------------------------------------------------------------- pow ----

var (
	bp     = [2]float64{1.0, 1.5}
	dpH    = [2]float64{0.0, c(0x3FE2B80340000000)}
	dpL    = [2]float64{0.0, c(0x3E4CFDEB43CFD006)}
	l1     = c(0x3FE3333333333303)
	l2     = c(0x3FDB6DB6DB6FABFF)
	l3     = c(0x3FD55555518F264D)
	l4     = c(0x3FD17460A91D4101)
	l5     = c(0x3FCD864A93C9DB65)
	l6     = c(0x3FCA7E284A454EEF)
	p1     = c(0x3FC555555555553E)
	p2     = c(0xBF66C16C16BEBD93)
	p3     = c(0x3F11566AAF25DE2C)
	p4     = c(0xBEBBBD41C5D26BF1)
	p5     = c(0x3E66376972BEA4D0)
	lg2    = c(0x3FE62E42FEFA39EF)
	lg2H   = c(0x3FE62E4300000000)
	lg2L   = c(0xBE205C610CA86C39)
	ovt    = 8.0085662595372944372e-17
	cp     = c(0x3FEEC709DC3A03FD)
	cpH    = c(0x3FEEC709E0000000)
	cpL    = c(0xBE3E2FE0145B01F5)
	ivln2  = c(0x3FF71547652B82FE)
	ivln2H = c(0x3FF7154760000000)
	ivln2L = c(0x3E54AE0BF85DDF44)
)

const two53 = 9007199254740992.0

// Variables, not constants: huge*huge must overflow at run time.
var (
	huge = 1.0e300
	tiny = 1.0e-300
)

// Pow is Math.pow / the ** operator of V8 (fdlibm e_pow.c).
func Pow(x, y float64) float64 {
	if math.IsNaN(y) {
		return math.NaN()
	}
	if math.IsInf(y, 0) && (x == 1 || x == -1) {
		return math.NaN() // JavaScript: (±1) ** ±Infinity is NaN
	}

	hx, lx := hi(x), lo(x)
	hy, ly := hi(y), lo(y)
	ix, iy := hx&0x7fffffff, hy&0x7fffffff

	if uint32(iy)|ly == 0 {
		return 1
	}
	if ix > 0x7ff00000 || (ix == 0x7ff00000 && lx != 0) || iy > 0x7ff00000 || (iy == 0x7ff00000 && ly != 0) {
		return x + y
	}

	// yisint: 0 not an integer, 1 odd, 2 even (only for x < 0).
	yisint := int32(0)
	if hx < 0 {
		if iy >= 0x43400000 {
			yisint = 2
		} else if iy >= 0x3ff00000 {
			k := (iy >> 20) - 0x3ff
			if k > 20 {
				j := ly >> uint(52-k)
				if j<<uint(52-k) == ly {
					yisint = 2 - int32(j&1)
				}
			} else if ly == 0 {
				j := iy >> uint(20-k)
				if j<<uint(20-k) == iy {
					yisint = 2 - (j & 1)
				}
			}
		}
	}

	if ly == 0 {
		if iy == 0x7ff00000 { // y is ±inf
			if (ix-0x3ff00000)|int32(lx) == 0 {
				return y - y
			} else if ix >= 0x3ff00000 {
				if hy >= 0 {
					return y
				}
				return 0
			}
			if hy < 0 {
				return -y
			}
			return 0
		}
		if iy == 0x3ff00000 { // y is ±1
			if hy < 0 {
				return 1 / x
			}
			return x
		}
		if hy == 0x40000000 { // y is 2
			return x * x
		}
		if hy == 0x3fe00000 && hx >= 0 { // y is 0.5, x >= +0
			return math.Sqrt(x)
		}
	}

	ax := math.Abs(x)
	if lx == 0 && (ix == 0x7ff00000 || ix == 0 || ix == 0x3ff00000) {
		z := ax
		if hy < 0 {
			z = 1 / z
		}
		if hx < 0 {
			if (ix-0x3ff00000)|yisint == 0 {
				z = (z - z) / (z - z)
			} else if yisint == 1 {
				z = -z
			}
		}
		return z
	}

	n := int32(uint32(hx)>>31) - 1
	if n|yisint == 0 {
		return (x - x) / (x - x) // (x<0)**(non-int)
	}
	s := 1.0
	if n|(yisint-1) == 0 {
		s = -1
	}

	var t1, t2 float64
	if iy > 0x41e00000 { // |y| > 2**31
		if iy > 0x43f00000 {
			if ix <= 0x3fefffff {
				if hy < 0 {
					return huge * huge
				}
				return tiny * tiny
			}
			if ix >= 0x3ff00000 {
				if hy > 0 {
					return huge * huge
				}
				return tiny * tiny
			}
		}
		if ix < 0x3fefffff {
			if hy < 0 {
				return s * huge * huge
			}
			return s * tiny * tiny
		}
		if ix > 0x3ff00000 {
			if hy > 0 {
				return s * huge * huge
			}
			return s * tiny * tiny
		}
		t := ax - 1
		w := float64(t*t) * (0.5 - float64(t*(0.3333333333333333333333-float64(t*0.25))))
		u := float64(ivln2H * t)
		v := float64(t*ivln2L) - float64(w*ivln2)
		t1 = withLo(u+v, 0)
		t2 = v - (t1 - u)
	} else {
		n = 0
		if ix < 0x00100000 {
			ax *= two53
			n -= 53
			ix = hi(ax)
		}
		n += (ix >> 20) - 0x3ff
		j := ix & 0x000fffff
		ix = j | 0x3ff00000
		var k int
		switch {
		case j <= 0x3988E:
			k = 0
		case j < 0xBB67A:
			k = 1
		default:
			k = 0
			n++
			ix -= 0x00100000
		}
		ax = withHi(ax, ix)

		u := ax - bp[k]
		v := 1 / (ax + bp[k])
		ss := float64(u * v)
		sH := withLo(ss, 0)
		tH := fromWords(((ix>>1)|0x20000000)+0x00080000+int32(k<<18), 0)
		tL := ax - (tH - bp[k])
		sL := v * ((u - float64(sH*tH)) - float64(sH*tL))
		s2 := float64(ss * ss)
		r := float64(float64(s2*s2) * (l1 + float64(s2*(l2+float64(s2*(l3+float64(s2*(l4+float64(s2*(l5+float64(s2*l6)))))))))))
		r += float64(sL * (sH + ss))
		s2 = float64(sH * sH)
		tH = withLo(3.0+s2+r, 0)
		tL = r - ((tH - 3.0) - s2)
		u = float64(sH * tH)
		v = float64(sL*tH) + float64(tL*ss)
		pH := withLo(u+v, 0)
		pL := v - (pH - u)
		zH := float64(cpH * pH)
		zL := float64(cpL*pH) + float64(pL*cp) + dpL[k]
		t := float64(n)
		t1 = withLo(((zH+zL)+dpH[k])+t, 0)
		t2 = zL - (((t1 - t) - dpH[k]) - zH)
	}

	y1 := withLo(y, 0)
	pL := float64((y-y1)*t1) + float64(y*t2)
	pH := float64(y1 * t1)
	z := pL + pH
	j := hi(z)
	i := lo(z)
	if j >= 0x40900000 {
		if (j-0x40900000)|int32(i) != 0 {
			return s * huge * huge
		}
		if pL+ovt > z-pH {
			return s * huge * huge
		}
	} else if j&0x7fffffff >= 0x4090cc00 {
		if uint32(j-int32(-0x3f6f3400))|i != 0 { // j - 0xc090cc00
			return s * tiny * tiny
		}
		if pL <= z-pH {
			return s * tiny * tiny
		}
	}

	ii := j & 0x7fffffff
	k := (ii >> 20) - 0x3ff
	n = 0
	if ii > 0x3fe00000 {
		n = j + (0x00100000 >> uint(k+1))
		k = ((n & 0x7fffffff) >> 20) - 0x3ff
		t := fromWords(n&^(0x000fffff>>uint(k)), 0)
		n = ((n & 0x000fffff) | 0x00100000) >> uint(20-k)
		if j < 0 {
			n = -n
		}
		pH -= t
	}
	t := withLo(pL+pH, 0)
	u := float64(t * lg2H)
	v := float64((pL-(t-pH))*lg2) + float64(t*lg2L)
	z = u + v
	w := v - (z - u)
	t = float64(z * z)
	t1 = z - float64(t*(p1+float64(t*(p2+float64(t*(p3+float64(t*(p4+float64(t*p5)))))))))
	// V8 12.4 (Node 22) groups this differently from fdlibm's
	// (z*t1)/(t1-two) - (w+z*w); the V8 form is kept for identical results.
	r := float64(z*t1) / ((t1 - 2) - (w + float64(z*w)))
	z = 1 - (r - z)
	j = hi(z)
	j += n << 20
	if j>>20 <= 0 {
		z = math.Ldexp(z, int(n))
	} else {
		z = withHi(z, hi(z)+(n<<20))
	}
	return s * z
}

// ----------------------------------------------------------- sin, cos ----

var (
	s1 = c(0xBFC5555555555549)
	s2 = c(0x3F8111111110F8A6)
	s3 = c(0xBF2A01A019C161D5)
	s4 = c(0x3EC71DE357B1FE7D)
	s5 = c(0xBE5AE5E68A2B9CEB)
	s6 = c(0x3DE5D93A5ACFD57C)

	c1 = c(0x3FA555555555554C)
	c2 = c(0xBF56C16C16C15177)
	c3 = c(0x3EFA01A019CB1590)
	c4 = c(0xBE927E4F809C52AD)
	c5 = c(0x3E21EE9EBDB4B1C4)
	c6 = c(0xBDA8FAE9BE8838D4)

	invpio2 = c(0x3FE45F306DC9C883)
	pio2_1  = c(0x3FF921FB54400000)
	pio2_1t = c(0x3DD0B4611A626331)
	pio2_2  = c(0x3DD0B4611A600000)
	pio2_2t = c(0x3BA3198A2E037073)
	pio2_3  = c(0x3BA3198A2E000000)
	pio2_3t = c(0x397B839A252049C1)
)

func kernelSin(x, y float64, iy int) float64 {
	ix := hi(x) & 0x7fffffff
	if ix < 0x3e400000 && int(x) == 0 {
		return x
	}
	z := float64(x * x)
	v := float64(z * x)
	r := s2 + float64(z*(s3+float64(z*(s4+float64(z*(s5+float64(z*s6)))))))
	if iy == 0 {
		return x + float64(v*(s1+float64(z*r)))
	}
	return x - ((float64(z*(float64(0.5*y)-float64(v*r))) - y) - float64(v*s1))
}

func kernelCos(x, y float64) float64 {
	ix := hi(x) & 0x7fffffff
	if ix < 0x3e400000 && int(x) == 0 {
		return 1
	}
	z := float64(x * x)
	r := z * (c1 + float64(z*(c2+float64(z*(c3+float64(z*(c4+float64(z*(c5+float64(z*c6))))))))))
	if ix < 0x3FD33333 {
		return 1 - (float64(0.5*z) - (float64(z*r) - float64(x*y)))
	}
	var qx float64
	if ix > 0x3fe90000 {
		qx = 0.28125
	} else {
		qx = fromWords(ix-0x00200000, 0)
	}
	hz := float64(0.5*z) - qx
	a := 1 - qx
	return a - (hz - (float64(z*r) - float64(x*y)))
}

// remPio2 is __ieee754_rem_pio2 for |x| <= 2^19*(pi/2). ok is false for
// larger arguments, which faker never uses.
func remPio2(x float64) (n int32, y0, y1 float64, ok bool) {
	hx := hi(x)
	ix := hx & 0x7fffffff
	if ix <= 0x3fe921fb {
		return 0, x, 0, true
	}
	if ix < 0x4002d97c {
		if hx > 0 {
			z := x - pio2_1
			if ix != 0x3ff921fb {
				y0 = z - pio2_1t
				y1 = (z - y0) - pio2_1t
			} else {
				z -= pio2_2
				y0 = z - pio2_2t
				y1 = (z - y0) - pio2_2t
			}
			return 1, y0, y1, true
		}
		z := x + pio2_1
		if ix != 0x3ff921fb {
			y0 = z + pio2_1t
			y1 = (z - y0) + pio2_1t
		} else {
			z += pio2_2
			y0 = z + pio2_2t
			y1 = (z - y0) + pio2_2t
		}
		return -1, y0, y1, true
	}
	if ix > 0x413921fb {
		return 0, 0, 0, false
	}
	t := math.Abs(x)
	n = int32(float64(t*invpio2) + 0.5)
	fn := float64(n)
	r := t - float64(fn*pio2_1)
	w := float64(fn * pio2_1t)
	j := ix >> 20
	y0 = r - w
	i := j - ((hi(y0) >> 20) & 0x7ff)
	if i > 16 {
		t = r
		w = float64(fn * pio2_2)
		r = t - w
		w = float64(fn*pio2_2t) - ((t - r) - w)
		y0 = r - w
		i = j - ((hi(y0) >> 20) & 0x7ff)
		if i > 49 {
			t = r
			w = float64(fn * pio2_3)
			r = t - w
			w = float64(fn*pio2_3t) - ((t - r) - w)
			y0 = r - w
		}
	}
	y1 = (r - y0) - w
	if hx < 0 {
		return -n, -y0, -y1, true
	}
	return n, y0, y1, true
}

// Sin is Math.sin of V8 (fdlibm s_sin.c).
func Sin(x float64) float64 {
	ix := hi(x) & 0x7fffffff
	if ix <= 0x3fe921fb {
		return kernelSin(x, 0, 0)
	}
	if ix >= 0x7ff00000 {
		return math.NaN()
	}
	n, y0, y1, ok := remPio2(x)
	if !ok {
		return math.Sin(x)
	}
	switch n & 3 {
	case 0:
		return kernelSin(y0, y1, 1)
	case 1:
		return kernelCos(y0, y1)
	case 2:
		return -kernelSin(y0, y1, 1)
	default:
		return -kernelCos(y0, y1)
	}
}

// Cos is Math.cos of V8 (fdlibm s_cos.c).
func Cos(x float64) float64 {
	ix := hi(x) & 0x7fffffff
	if ix <= 0x3fe921fb {
		return kernelCos(x, 0)
	}
	if ix >= 0x7ff00000 {
		return math.NaN()
	}
	n, y0, y1, ok := remPio2(x)
	if !ok {
		return math.Cos(x)
	}
	switch n & 3 {
	case 0:
		return kernelCos(y0, y1)
	case 1:
		return -kernelSin(y0, y1, 1)
	case 2:
		return -kernelCos(y0, y1)
	default:
		return kernelSin(y0, y1, 1)
	}
}

// -------------------------------------------------------------- log10 ----

var (
	ln2Hi = c(0x3FE62E42FEE00000)
	ln2Lo = c(0x3DEA39EF35793C76)
	lg1   = c(0x3FE5555555555593)
	lg2c  = c(0x3FD999999997FA04)
	lg3   = c(0x3FD2492494229359)
	lg4   = c(0x3FCC71C51D8E78AF)
	lg5   = c(0x3FC7466496CB03DE)
	lg6   = c(0x3FC39A09D078C69F)
	lg7   = c(0x3FC2F112DF3E5244)

	ivln10    = c(0x3FDBCB7B1526E50E)
	log10_2hi = c(0x3FD34413509F6000)
	log10_2lo = c(0x3D59FEF311F12B36)
	two54     = c(0x4350000000000000)
)

// log is fdlibm e_log.c.
func log(x float64) float64 {
	hx, lx := hi(x), lo(x)
	k := int32(0)
	if hx < 0x00100000 {
		if (hx&0x7fffffff)|int32(lx) == 0 {
			return math.Inf(-1)
		}
		if hx < 0 {
			return math.NaN()
		}
		k -= 54
		x *= two54
		hx = hi(x)
	}
	if hx >= 0x7ff00000 {
		return x + x
	}
	k += (hx >> 20) - 1023
	hx &= 0x000fffff
	i := (hx + 0x95f64) & 0x100000
	x = withHi(x, hx|(i^0x3ff00000))
	k += i >> 20
	f := x - 1.0
	if 0x000fffff&(2+hx) < 3 {
		if f == 0 {
			if k == 0 {
				return 0
			}
			dk := float64(k)
			return float64(dk*ln2Hi) + float64(dk*ln2Lo)
		}
		r := float64(float64(f*f) * (0.5 - float64(0.33333333333333333*f)))
		if k == 0 {
			return f - r
		}
		dk := float64(k)
		return float64(dk*ln2Hi) - ((r - float64(dk*ln2Lo)) - f)
	}
	s := f / (2.0 + f)
	dk := float64(k)
	z := float64(s * s)
	i = hx - 0x6147a
	w := float64(z * z)
	j := 0x6b851 - hx
	t1 := float64(w * (lg2c + float64(w*(lg4+float64(w*lg6)))))
	t2 := float64(z * (lg1 + float64(w*(lg3+float64(w*(lg5+float64(w*lg7)))))))
	i |= j
	r := t2 + t1
	if i > 0 {
		hfsq := float64(float64(0.5*f) * f)
		if k == 0 {
			return f - (hfsq - float64(s*(hfsq+r)))
		}
		return float64(dk*ln2Hi) - ((hfsq - (float64(s*(hfsq+r)) + float64(dk*ln2Lo))) - f)
	}
	if k == 0 {
		return f - float64(s*(f-r))
	}
	return float64(dk*ln2Hi) - ((float64(s*(f-r)) - float64(dk*ln2Lo)) - f)
}

// Log10 is Math.log10 of V8 (fdlibm e_log10.c).
func Log10(x float64) float64 {
	hx, lx := hi(x), lo(x)
	k := int32(0)
	if hx < 0x00100000 {
		if (hx&0x7fffffff)|int32(lx) == 0 {
			return math.Inf(-1)
		}
		if hx < 0 {
			return math.NaN()
		}
		k -= 54
		x *= two54
		hx = hi(x)
	}
	if hx >= 0x7ff00000 {
		return x + x
	}
	k += (hx >> 20) - 1023
	i := int32(uint32(k) & 0x80000000 >> 31)
	hx = (hx & 0x000fffff) | ((0x3ff - i) << 20)
	y := float64(k + i)
	x = fromWords(hx, lo(x))
	z := float64(y*log10_2lo) + float64(ivln10*log(x))
	return z + float64(y*log10_2hi)
}
