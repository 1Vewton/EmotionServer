package emotion

import (
	"testing"

	"github.com/1Vewton/EmotionServer/pkg/mathematics"
)

// TestPredefinedEmotion checks whether the predefined emotion can capture the range
func TestPredefinedEmotion(t *testing.T) {
	t.Parallel()
	predefinedEmotion := DefineEmotion(
		mathematics.DefineRange(
			0.0,
			0.5,
		),
		mathematics.DefineRange(
			0.0,
			0.5,
		),
		mathematics.DefineRange(
			0.0,
			0.5,
		),
		mathematics.DefineRange(
			0.0,
			0.5,
		),
		mathematics.DefineRange(
			0.0,
			0.5,
		),
	)
	newEmotion, err := NewEmotion(
		0.4,
		0.4,
		0.4,
		0.4,
		0.4,
	)
	if err != nil {
		t.Fatal(err)
	}
	isEmotionSuited := predefinedEmotion.IsEmotionSuited(
		newEmotion,
	)
	if !isEmotionSuited {
		t.Fatal(
			"the emotion is not suited to the predefined emotion",
		)
	}
	emotionShouldNotIncluded, err := NewEmotion(
		1.0,
		1.0,
		1.0,
		1.0,
		1.0,
	)
	if err != nil {
		t.Fatal(err)
	}
	isEmotionSuited = predefinedEmotion.IsEmotionSuited(
		emotionShouldNotIncluded,
	)
	if isEmotionSuited {
		t.Fatal(
			"expected the emotion not to get suited",
		)
	}
	emotionShouldFail2, err := NewEmotion(
		0.4,
		0.4,
		0.4,
		0.7,
		1.0,
	)
	if err != nil {
		t.Fatal(err)
	}
	isEmotion2Suited := predefinedEmotion.IsEmotionSuited(
		emotionShouldFail2,
	)
	if isEmotion2Suited {
		t.Fatal(
			"expected the data not to be suited",
		)
	}
}

// TestEmotionList tests functions related to emotion list
func TestEmotionList(t *testing.T) {
	t.Parallel()
	newEmotionList := NewEmotionList()
	type1 := "test1"
	type2 := "test2"
	newEmotionList.DefineEmotion(
		Type(type1),
		mathematics.DefineRange(
			0.0,
			0.5,
		),
		mathematics.DefineRange(
			0.0,
			0.5,
		),
		mathematics.DefineRange(
			0.0,
			0.5,
		),
		mathematics.DefineRange(
			0.0,
			0.5,
		),
		mathematics.DefineRange(
			0.0,
			0.5,
		),
	)
	newEmotionList.DefineEmotion(
		Type(type2),
		mathematics.DefineRange(
			-1.0,
			-0.5,
		),
		mathematics.DefineRange(
			-1.0,
			-0.5,
		),
		mathematics.DefineRange(
			-1.0,
			-0.5,
		),
		mathematics.DefineRange(
			-1.0,
			-0.5,
		),
		mathematics.DefineRange(
			-1.0,
			-0.5,
		),
	)
	emotion1, err := NewEmotion(
		0.4,
		0.4,
		0.4,
		0.4,
		0.4,
	)
	if err != nil {
		t.Fatal(err)
	}
	emotionType1 := newEmotionList.GetEmotionType(
		emotion1,
	)
	if emotionType1 == nil {
		t.Fatal(
			"expected to get a type",
		)
	}
	if *emotionType1 != Type(type1) {
		t.Fatalf(
			"expected to get type %s, got %s",
			Type(type1),
			*emotionType1,
		)
	}
	emotion2, err := NewEmotion(
		-0.6,
		-0.6,
		-0.6,
		-0.6,
		-0.6,
	)
	if err != nil {
		t.Fatal(err)
	}
	emotionType2 := newEmotionList.GetEmotionType(
		emotion2,
	)
	if emotionType2 == nil {
		t.Fatal(
			"expected to get a type",
		)
	}
	if *emotionType2 != Type(type2) {
		t.Fatalf(
			"expected %s, got %s",
			*emotionType2,
			type2,
		)
	}
}
