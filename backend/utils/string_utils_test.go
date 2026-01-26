package utils

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// Basic number parsing tests
func TestParseFloat_SimpleInteger(t *testing.T) {
	result := ParseFloat("123")
	assert.Equal(t, 123.0, result)
}

func TestParseFloat_SimpleFloat(t *testing.T) {
	result := ParseFloat("123.45")
	assert.Equal(t, 123.45, result)
}

func TestParseFloat_NegativeNumber(t *testing.T) {
	result := ParseFloat("-123.45")
	assert.Equal(t, -123.45, result)
}

// Currency symbol handling tests
func TestParseFloat_DollarSignPrefix(t *testing.T) {
	result := ParseFloat("$123.45")
	assert.Equal(t, 123.45, result)
}

// Comma handling tests
func TestParseFloat_ThousandsSeparator(t *testing.T) {
	result := ParseFloat("1,234.56")
	assert.Equal(t, 1234.56, result)
}

func TestParseFloat_MultipleCommas(t *testing.T) {
	result := ParseFloat("1,234,567.89")
	assert.Equal(t, 1234567.89, result)
}

// Whitespace handling tests
func TestParseFloat_LeadingWhitespace(t *testing.T) {
	result := ParseFloat("  123.45")
	assert.Equal(t, 123.45, result)
}

func TestParseFloat_TrailingWhitespace(t *testing.T) {
	result := ParseFloat("123.45  ")
	assert.Equal(t, 123.45, result)
}

// Edge cases - empty and invalid inputs
func TestParseFloat_EmptyString(t *testing.T) {
	result := ParseFloat("")
	assert.Equal(t, 0.0, result)
}

func TestParseFloat_OnlyWhitespace(t *testing.T) {
	result := ParseFloat("   ")
	assert.Equal(t, 0.0, result)
}

func TestParseFloat_OnlyDollarSign(t *testing.T) {
	result := ParseFloat("$")
	assert.Equal(t, 0.0, result)
}

func TestParseFloat_InvalidText(t *testing.T) {
	result := ParseFloat("abc")
	assert.Equal(t, 0.0, result)
}

func TestParseFloat_MixedInvalidCharacters(t *testing.T) {
	result := ParseFloat("12abc34")
	assert.Equal(t, 0.0, result)
}

// Scientific notation tests
func TestParseFloat_ScientificNotation(t *testing.T) {
	result := ParseFloat("1.23e2")
	assert.Equal(t, 123.0, result)
}

func TestParseFloat_ScientificNotationNegativeExponent(t *testing.T) {
	result := ParseFloat("1.23e-2")
	assert.InDelta(t, 0.0123, result, 0.0001)
}

// Large and small numbers
func TestParseFloat_VeryLargeNumber(t *testing.T) {
	result := ParseFloat("999999999.99")
	assert.Equal(t, 999999999.99, result)
}

func TestParseFloat_VerySmallNumber(t *testing.T) {
	result := ParseFloat("0.00001")
	assert.Equal(t, 0.00001, result)
}
