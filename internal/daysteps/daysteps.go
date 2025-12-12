package daysteps

import(

	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
	"log"
	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type DaySteps struct {
	Steps int
	Duration time.Duration
	personaldata.Personal

}

func (ds *DaySteps) Parse(datastring string) (err error) {
	separatorString := ","
	dataStrings := strings.Split(datastring, separatorString)
	
	if len(dataStrings) != 2 {
		return errors.New("data exeption: wrong data string")
	}

	ds.Steps, err = strconv.Atoi(dataStrings[0])

	if err != nil {
		return err}

	if ds.Steps <= 0 {
		return errors.New("data exeption: wrong number of steps")
	}

	ds.Duration, err = time.ParseDuration(dataStrings[1])

	if err != nil {
		return err
	}

	if ds.Duration <= 0 {
		return errors.New("data exeption: wrong number of duration")
	}

	return  nil	
}

func (ds DaySteps) ActionInfo() (string, error) {

	distance := spentenergy.Distance(ds.Steps, ds.Height)
	kkal, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)

	if err != nil {
		log.Println(err)

		return "", err 
	}

	result := fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", ds.Steps, distance, kkal)

	return result, nil
}
