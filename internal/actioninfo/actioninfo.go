package actioninfo

import(
	"log"
	"fmt"
)

type DataParser interface {
	Parse(datastring string) (err error)
	ActionInfo() (string, error)
}

func Info(dataset []string, dp DataParser) {
	
for _, dataStr := range dataset {
	
		if err := dp.Parse(dataStr); err != nil {
			log.Println(err)
			continue
		}
		
		info, err := dp.ActionInfo()
		if err != nil {
			log.Println(err)
			continue
		}
		
		fmt.Println(info)
	}

}
