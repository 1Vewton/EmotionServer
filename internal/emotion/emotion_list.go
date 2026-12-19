package emotion

import (
	"sync"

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

// List defines a list of emotion
type List struct {
	lock              *sync.RWMutex
	AvailableEmotions map[Type]*PredefinedEmotion
}

// NewEmotionList defines new emotion list
func NewEmotionList() *List {
	return &List{
		lock:              &sync.RWMutex{},
		AvailableEmotions: map[Type]*PredefinedEmotion{},
	}
}

// NewEmotionListFromBinary gets new emotion list from binary data
func NewEmotionListFromBinary(
	data []byte,
) (*List, error) {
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
func (l *List) ToBinary() ([]byte, error) {
	l.lock.RLock()
	defer l.lock.RUnlock()
	result, err := l.MarshalMsg(nil)
	return result, err
}

// DefineEmotion defines the emotion
func (l *List) DefineEmotion(
	emotionType Type,
	pleasure *mathematics.Range,
	arousal *mathematics.Range,
	domiance *mathematics.Range,
	certainty *mathematics.Range,
	novelty *mathematics.Range,
) *List {
	l.lock.Lock()
	defer l.lock.Unlock()
	newEmotion := DefineEmotion(
		pleasure,
		arousal,
		domiance,
		certainty,
		novelty,
	)
	l.AvailableEmotions[emotionType] = newEmotion
	return l
}

// GetEmotionType gets the type of emotion in the range
func (l *List) GetEmotionType(
	emotion *Emotion,
) *Type {
	l.lock.RLock()
	defer l.lock.RUnlock()
	for emotionType, emotionData := range l.AvailableEmotions {
		isEmotionSuited := emotionData.IsEmotionSuited(
			emotion,
		)
		if isEmotionSuited {
			return &emotionType
		}
	}
	result := Unsupported
	return &result
}
