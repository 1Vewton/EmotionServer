package emotion

import (
	"errors"

	"github.com/1Vewton/EmotionServer/pkg/mathematics"
)

// PredefinedEmotion defines the range of data for predefined emotion
//
//go:generate go tool msgp
type PredefinedEmotion struct {
	Pleasure  *mathematics.Range
	Arousal   *mathematics.Range
	Dominance *mathematics.Range
	Certainty *mathematics.Range
	Novelty   *mathematics.Range
}

// DefineEmotion defines a predefines emotion
func DefineEmotion(
	pleasure *mathematics.Range,
	arousal *mathematics.Range,
	domiance *mathematics.Range,
	certainty *mathematics.Range,
	novelty *mathematics.Range,
) *PredefinedEmotion {
	return &PredefinedEmotion{
		Pleasure:  pleasure,
		Arousal:   arousal,
		Dominance: domiance,
		Certainty: certainty,
		Novelty:   novelty,
	}
}

// IsEmotionSuited checks if emotion is suited
func (pe *PredefinedEmotion) IsEmotionSuited(
	emotion *Emotion,
) bool {
	return pe.Pleasure.InRange(emotion.Pleasure) &&
		pe.Arousal.InRange(emotion.Arousal) &&
		pe.Dominance.InRange(emotion.Dominance) &&
		pe.Certainty.InRange(emotion.Certainty) &&
		pe.Novelty.InRange(emotion.Novelty)
}

// EmotionList defines a list of emotion
type EmotionList struct {
	AvailableEmotions map[Type]*PredefinedEmotion
}

// NewEmotionList defines new emotion list
func NewEmotionList() *EmotionList {
	return &EmotionList{
		AvailableEmotions: map[Type]*PredefinedEmotion{},
	}
}

// NewEmotionListFromBinary gets new emotion list from binary data
func NewEmotionListFromBinary(
	data []byte,
) (*EmotionList, error) {
	result := NewEmotionList()
	_, err := result.UnmarshalMsg(
		data,
	)
	if err != nil {
		return nil, err
	}
	return result, nil
}

// ToBinary converts the data to binary
func (el *EmotionList) ToBinary() ([]byte, error) {
	return el.MarshalMsg(nil)
}

// DefineEmotion defines the emotion
func (el *EmotionList) DefineEmotion(
	emotionType Type,
	pleasure *mathematics.Range,
	arousal *mathematics.Range,
	domiance *mathematics.Range,
	certainty *mathematics.Range,
	novelty *mathematics.Range,
) {
	newEmotion := DefineEmotion(
		pleasure,
		arousal,
		domiance,
		certainty,
		novelty,
	)
	el.AvailableEmotions[emotionType] = newEmotion
}

// GetEmotionType gets the type of emotion in the range
func (el *EmotionList) GetEmotionType(
	emotion *Emotion,
) (Type, error) {
	for emotionType, emotionData := range el.AvailableEmotions {
		isEmotionSuited := emotionData.IsEmotionSuited(
			emotion,
		)
		if isEmotionSuited {
			return emotionType, nil
		}
	}
	return Unsupported, errors.New(
		"the emotion is not supported",
	)
}
