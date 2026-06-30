package numtowords_test

import (
	"testing"

	"github.com/sindhu2626/numtowords"
)

func TestInvalidNum(t *testing.T) {
	_, err := numtowords.Convert(numtowords.MaxNum + 1)
	if err == nil {
		t.Log("expected error for number out of range, got nil")
		t.Fail()
	}

	_, err = numtowords.Convert(numtowords.MinNum - 1)
	if err == nil {
		t.Log("expected error")
		t.Fail()
	}
}

func TestZero(t *testing.T) {
	result, err := numtowords.Convert(0)
	if err != nil {
		t.Log("expected no error for zero, got error")
		t.FailNow()
	}
	if result != "zero" {
		t.Logf("expected 'zero', got '%s'", result)
		t.Fail()
	}
}

func TestUnits(t *testing.T) {
	units := [20]string{
		"zero",
		"one",
		"two",
		"three",
		"four",
		"five",
		"six",
		"seven",
		"eight",
		"nine",
		"ten",
		"eleven",
		"twelve",
		"thirteen",
		"fourteen",
		"fifteen",
		"sixteen",
		"seventeen",
		"eighteen",
		"nineteen",
	}
	for i, v := range units {
		result, err := numtowords.Convert(i)
		if err != nil {
			t.Logf("expected no error for %d, got error", i)
			t.FailNow()
		}
		if result != v {
			t.Logf("expected '%s' for %d, got '%s'", v, i, result)
			t.FailNow()
		}
	}
}

func TestTens(t *testing.T) {
	testcases := map[int]string{
		34: "thirty four",
		45: "forty five",
		56: "fifty six",
		67: "sixty seven",
		78: "seventy eight",
		89: "eighty nine",
		99: "ninety nine",
	}

	for i, v := range testcases {
		result, err := numtowords.Convert(i)
		if err != nil {
			t.Logf("expected no error for %d, got error", i)
			t.Fail()
		}
		if result != v {
			t.Logf("expected '%s' for %d, got '%s'", v, i, result)
			t.Fail()
		}
		if result != v {
			t.Log("result did not match")
			t.Fail()
		}
	}
}

func TestHundreds(t *testing.T) {
	testcases := map[int]string{
		109: "one hundred and nine",
		330: "three hundred and thirty",
		700: "seven hundred",
		569: "five hundred and sixty nine",
	}
	for i, v := range testcases {
		result, err := numtowords.Convert(i)
		if err != nil {
			t.Logf("expected no error for %d, got error", i)
			t.Fail()
		}
		if result != v {
			t.Logf("expected '%s' for %d, got '%s'", v, i, result)
			t.Fail()
		}
		if result != v {
			t.Log("result did not match")
			t.Fail()
		}
	}
}

func TestNegativeNumbers(t *testing.T) {
	testcases := map[int]string{
		-23:  "minus twenty three",
		-100: "minus one hundred",
		-999: "minus nine hundred and ninety nine",
		-566: "minus five hundred and sixty six",
		489:  "four hundred and eighty nine",
		999:  "nine hundred and ninety nine",
	}

	for i, v := range testcases {
		result, err := numtowords.Convert(i)
		if err != nil {
			t.Logf("expected no error for %d, got error", i)
			t.Fail()
		}
		if result != v {
			t.Logf("expected '%s' for %d, got '%s'", v, i, result)
			t.Fail()
		}
	}
}
