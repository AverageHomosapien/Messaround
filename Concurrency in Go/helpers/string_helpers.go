package helpers

func ReverseString(str string) string {
	if len(str) == 0 {
		return str
	}

	// 2 ways of reversing a string below:

	// 1. Create a stringbuilder, pre-allocate memory and then assign as is
	// Would be most efficient to declare array and then fill from reverse iteration of str
	// .. but array sizes need to be known at compile-time
	//var builder = strings.Builder{}
	//builder.Grow(len(str)) // pre-allocate it all the size it could ask for
	//for idx := range str {
	//reverseIndex := len(str) - 1 - idx
	//builder.WriteByte(str[reverseIndex])
	//}
	//return builder.String()

	// 2. Using runes - create a copy of the string in (unicode) int representations in a slice
	// .. and then perform character manipulation on them
	runes := []rune(str)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}

	return string(runes)
}
