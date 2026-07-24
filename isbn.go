package checkdigit

type (
	isbn10 struct{}
	isbn13 struct{}
)

// Verify implements checkdigit.Verifier interface.
func (i10 isbn10) Verify(code string) bool {
	if len(code) != 10 {
		return false
	}

	sum, multiply := 0, 10
	for i, n := range code {
		var digit int
		switch {
		// 'X' (value 10) is valid only as the check digit (final position).
		case n == 'X':
			if i != len(code)-1 {
				return false
			}
			digit = 10
		case isNotNumber(n):
			return false
		default:
			digit = int(n - '0')
		}

		sum += multiply * digit
		multiply--
	}

	return sum%11 == 0
}

// Generate implements checkdigit.Generator interface.
// This will return a "10" instead of an "X", since the interface expects an int.
func (i10 *isbn10) Generate(seed string) (int, error) {
	if len(seed) != 9 {
		return 0, ErrInvalidArgument
	}

	sum, multiply := 0, 10

	for _, n := range seed {
		if isNotNumber(n) {
			return 0, ErrInvalidArgument
		}

		sum += multiply * int(n-'0')
		multiply--
	}

	// ISBN-10 check digit (ISO 2108): (11 - (sum mod 11)) mod 11, range 0-10.
	// The outer mod 11 maps the sum%11==0 case to 0 instead of an out-of-range 11.
	return (11 - sum%11) % 11, nil
}

// Verify implements checkdigit.Verifier interface.
func (i13 isbn13) Verify(code string) bool {
	if len(code) != 13 {
		return false
	}
	i, err := i13.Generate(code[:len(code)-1])

	return err == nil && i == int(code[len(code)-1]-'0')
}

// Generate implements checkdigit.Generator interface.
func (i13 *isbn13) Generate(seed string) (int, error) {
	if len(seed) != 12 {
		return 0, ErrInvalidArgument
	}

	sum, weight := 0, 1
	for _, n := range seed {
		if isNotNumber(n) {
			return 0, ErrInvalidArgument
		}
		sum += int(n-'0') * weight
		if weight == 1 {
			weight = 3
		} else {
			weight = 1
		}
	}

	d := 10 - sum%10
	if d == 10 {
		d = 0
	}

	return d, nil
}
