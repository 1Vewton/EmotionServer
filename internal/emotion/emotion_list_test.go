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
	newEmotionList.DefineEmotion(
		Type("test"),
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
}
