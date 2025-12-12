package trainings

import (
	"fmt"
	"time"
	"log"
	"strings"
	"errors"
	"strconv"
	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type Training struct {
	Steps int
	TrainingType string
	Duration time.Duration
	personaldata.Personal
}

func (t *Training) Parse(datastring string) (err error) {
	
	separatorString := ","
	dataStrings := strings.Split(datastring, separatorString)
	
	if len(dataStrings) != 3 {
		return errors.New("data exeption: wrong data string")
	}

	t.Steps, err = strconv.Atoi(dataStrings[0])

	if err != nil {
		return err
	}

	if t.Steps <= 0 {
		return errors.New("data exeption: wrong number of steps")
	}

	t.Duration, err = time.ParseDuration(dataStrings[2])

	if err != nil {
		return err
	}

	if t.Duration <= 0 {
		return errors.New("data exeption: wrong number of duration")
	}

	t.TrainingType = dataStrings[1]

	return nil
}

func (t Training) ActionInfo() (string, error) {
	
	var err error 
	
	if err != nil {
		log.Println(err)
		return "", err
	}

	distance := spentenergy.Distance(t.Steps, t.Height)
	speed :=  spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)
     

	var kkal float64
	switch strings.ToUpper(t.TrainingType) {
	case "БЕГ":  kkal, err = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	case "ХОДЬБА": kkal, err = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	default: return "", errors.New("неизвестный тип тренировки") 	
	}

	if err != nil {
		log.Println(err)
		return "", err
	}	



	str := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", t.TrainingType, t.Duration.Hours(), distance, speed, kkal)
	return str, nil 

}
